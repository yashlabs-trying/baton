package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// TransportOptions configures the one HTTP transport shared by every Baton
// backend. Universal providers, the direct OpenAI-compatible backend and any
// future backend must not create a second connection pool.
type TransportOptions struct {
	Timeout               time.Duration
	Retries               int
	RetryBackoff          time.Duration
	MaxResponseBytes      int64
	MaxIdleConns          int
	MaxIdleConnsPerHost   int
	IdleConnTimeout       time.Duration
	ResponseHeaderTimeout time.Duration
	// StaleReplays bounds replays of a request lost to the keep-alive close
	// race (see Error.Stale). 0 (the default) disables replay: a backend can
	// receive the complete request, start inference and close the connection
	// without headers inside the window, which a client cannot distinguish
	// from the race (research lab finding, lab_replay_safety_test.go). Enable
	// only for upstreams that never start work before the connection is
	// otherwise idle-closed; prefer IdleConnTimeout below the upstream
	// keep-alive. When enabled, physical attempts never exceed
	// 1 + max(Retries, StaleReplays).
	StaleReplays int
	// StaleWindow is the longest delay between writing the request and the
	// connection closing for the failure to count as the keep-alive race. A
	// later close may mean the upstream was already generating. Default 1s.
	StaleWindow time.Duration
	// RetryUnknownDispatch lets the generic retry budget replay a request
	// whose dispatch status is unknown (written, no response byte, not a
	// stale race), e.g. a response-header timeout. Off by default: such a
	// request may still be running, or have been billed, upstream.
	RetryUnknownDispatch bool
	// OnAttempt, when set, receives one record per physical attempt. It is the
	// optional transport trace; nil (the default) keeps the hot path minimal.
	OnAttempt func(AttemptRecord)
	// OnReplay is called once per stale-connection replay (metrics hook).
	OnReplay func()
}

// Dispatch status of a failed physical attempt, from the client's view.
const (
	// DispatchNotSent: no complete request reached the connection (dial
	// failure, nothing or only part of the request written). Safe to retry.
	DispatchNotSent = "not_dispatched"
	// DispatchUnknown: the full request was written and no response byte
	// arrived. The upstream may or may not have started inference.
	DispatchUnknown = "dispatched_unknown"
	// DispatchStarted: at least one response byte arrived. Never retried.
	DispatchStarted = "response_started"
)

// AttemptRecord is one physical attempt as seen by the optional trace. It
// carries no request or response content and no credentials.
type AttemptRecord struct {
	Attempt     int     `json:"attempt"`
	Replay      bool    `json:"replay"`
	Reused      bool    `json:"reused"`
	IdleMs      float64 `json:"idle_ms"`
	ConnWaitMs  float64 `json:"conn_ms"`
	WroteMs     float64 `json:"wrote_ms"`
	FirstByteMs float64 `json:"first_byte_ms"`
	Status      int     `json:"status"`
	Dispatch    string  `json:"dispatch,omitempty"`
	Stale       bool    `json:"stale,omitempty"`
	Error       string  `json:"error,omitempty"`
}

// Transport owns connection pooling, pre-header retry and response-size limits.
// It never retries after a successful response has been returned to the caller.
type Transport struct {
	client           *http.Client
	retries          int
	retryBackoff     time.Duration
	maxResponseBytes int64
	staleReplays     int
	staleWindow      time.Duration
	retryUnknown     bool
	onAttempt        func(AttemptRecord)
	onReplay         func()
	// idle bounds each wait for upstream body bytes once headers arrived.
	idle time.Duration
}

func NewTransport(opt TransportOptions) *Transport {
	if opt.Timeout <= 0 {
		opt.Timeout = 10 * time.Minute
	}
	if opt.Retries < 0 {
		opt.Retries = 0
	}
	if opt.Retries > 5 {
		opt.Retries = 5
	}
	if opt.RetryBackoff <= 0 {
		opt.RetryBackoff = 200 * time.Millisecond
	}
	if opt.MaxResponseBytes <= 0 {
		opt.MaxResponseBytes = 32 << 20
	}
	if opt.MaxIdleConns <= 0 {
		opt.MaxIdleConns = 64
	}
	if opt.MaxIdleConnsPerHost <= 0 {
		opt.MaxIdleConnsPerHost = 32
	}
	if opt.IdleConnTimeout <= 0 {
		opt.IdleConnTimeout = 90 * time.Second
	}
	if opt.ResponseHeaderTimeout <= 0 {
		opt.ResponseHeaderTimeout = opt.Timeout
	}
	switch {
	case opt.StaleReplays < 0:
		opt.StaleReplays = 0
	case opt.StaleReplays > 3:
		opt.StaleReplays = 3
	}
	if opt.StaleWindow <= 0 {
		opt.StaleWindow = time.Second
	}
	tr := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 3 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		Proxy:                 http.ProxyFromEnvironment,
		MaxIdleConns:          opt.MaxIdleConns,
		MaxIdleConnsPerHost:   opt.MaxIdleConnsPerHost,
		IdleConnTimeout:       opt.IdleConnTimeout,
		ResponseHeaderTimeout: opt.ResponseHeaderTimeout,
		ExpectContinueTimeout: time.Second,
		ForceAttemptHTTP2:     true,
	}
	return &Transport{
		client:           &http.Client{Transport: tr},
		retries:          opt.Retries,
		retryBackoff:     opt.RetryBackoff,
		maxResponseBytes: opt.MaxResponseBytes,
		staleReplays:     opt.StaleReplays,
		staleWindow:      opt.StaleWindow,
		retryUnknown:     opt.RetryUnknownDispatch,
		onAttempt:        opt.OnAttempt,
		onReplay:         opt.OnReplay,
		idle:             opt.Timeout,
	}
}

func (t *Transport) Client() *http.Client    { return t.client }
func (t *Transport) MaxResponseBytes() int64 { return t.maxResponseBytes }
func (t *Transport) Retries() int            { return t.retries }
func (t *Transport) Backoff() time.Duration  { return t.retryBackoff }

// Post performs a JSON POST with bounded retries before response headers are
// observed. body must remain valid until Post returns; callers that pooled it
// may release it only after this call returns.
//
// Two kinds of retry share one budget. A stale-connection replay (the
// upstream closed a reused keep-alive connection as the request was written,
// before any response byte) is sent at once on another connection. Generic
// retries (Retries > 0) apply only to failures that are safe to repeat: the
// request was never fully dispatched, or the upstream answered with a
// retryable status. A request whose dispatch status is unknown is not
// repeated unless RetryUnknownDispatch is set.
func (t *Transport) Post(ctx context.Context, rawURL string, header http.Header, body []byte) (*http.Response, error) {
	// extra counts attempts beyond the first. Stale replays may use up to
	// max(retries, staleReplays) of them; generic retries up to retries.
	staleBudget := 0
	if t.staleReplays > 0 {
		staleBudget = t.staleReplays
		if t.retries > staleBudget {
			staleBudget = t.retries
		}
	}
	extra, generic := 0, 0
	replay := false
	for attempt := 0; ; attempt++ {
		resp, err := t.postOnce(ctx, rawURL, header, body, attempt, replay)
		if err == nil {
			return resp, nil
		}
		if ctx.Err() != nil {
			return nil, err
		}
		var be *Error
		if errors.As(err, &be) && be.Stale && extra < staleBudget {
			extra++
			replay = true
			if t.onReplay != nil {
				t.onReplay()
			}
			continue
		}
		replay = false
		if extra >= t.retries || !retryablePreHeader(err) {
			return nil, err
		}
		delay := t.retryBackoff << generic
		extra++
		generic++
		if be != nil && be.RetryAfter > 0 {
			delay = be.RetryAfter
		}
		if delay > 2*time.Second {
			delay = 2 * time.Second
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, &Error{Code: "canceled", Message: ctx.Err().Error(), Cause: ctx.Err()}
		case <-timer.C:
		}
	}
}

// attemptTrace observes one physical attempt through net/http's httptrace
// hooks. Only three hooks are installed unless tracing is enabled.
type attemptTrace struct {
	start     time.Time
	got       bool
	reused    bool
	idle      time.Duration
	gotAt     time.Time
	wrote     bool
	wroteErr  bool
	wroteAt   time.Time
	firstByte bool
	firstAt   time.Time
}

func (a *attemptTrace) gotConn(i httptrace.GotConnInfo) {
	a.got, a.reused, a.idle, a.gotAt = true, i.Reused, i.IdleTime, time.Now()
}

func (a *attemptTrace) wroteRequest(i httptrace.WroteRequestInfo) {
	a.wrote, a.wroteErr, a.wroteAt = true, i.Err != nil, time.Now()
}

func (a *attemptTrace) gotFirstByte() { a.firstByte, a.firstAt = true, time.Now() }

// dispatch classifies a failed attempt. A request is dispatched only when it
// was written completely; a partial write cannot have been processed.
func (a *attemptTrace) dispatch() string {
	switch {
	case a.firstByte:
		return DispatchStarted
	case a.wrote && !a.wroteErr:
		return DispatchUnknown
	default:
		return DispatchNotSent
	}
}

func msSince(from, to time.Time) float64 {
	if from.IsZero() || to.IsZero() {
		return 0
	}
	return float64(to.Sub(from).Microseconds()) / 1000
}

// connClosed reports whether err means the peer closed or reset the
// connection (as opposed to a timeout or a malformed response).
func connClosed(err error) bool {
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.EPIPE) {
		return true
	}
	return strings.Contains(err.Error(), "server closed idle connection")
}

func (t *Transport) postOnce(ctx context.Context, rawURL string, header http.Header, body []byte, attempt int, replay bool) (*http.Response, error) {
	at := &attemptTrace{start: time.Now()}
	ct := &httptrace.ClientTrace{GotConn: at.gotConn, WroteRequest: at.wroteRequest, GotFirstResponseByte: at.gotFirstByte}
	req, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, ct), http.MethodPost, rawURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if a := attemptsFrom(ctx); a != nil {
		a.n.Add(1)
	}
	req.Header = header.Clone()
	if req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := t.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			t.record(at, attempt, replay, 0, "", false, "canceled")
			return nil, &Error{Code: "canceled", Message: ctx.Err().Error(), Cause: ctx.Err()}
		}
		d := at.dispatch()
		stale := d == DispatchUnknown && at.reused && connClosed(err) && time.Since(at.wroteAt) <= t.staleWindow
		retryable := d == DispatchNotSent || (d == DispatchUnknown && t.retryUnknown)
		t.record(at, attempt, replay, 0, d, stale, errClass(err))
		return nil, &Error{Code: "backend_unreachable", Message: err.Error(), Cause: err, Retryable: retryable, Dispatch: d, Stale: stale}
	}
	t.record(at, attempt, replay, resp.StatusCode, "", false, "")
	resp.Body = newIdleBody(resp.Body, t.idle)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		msg := strings.TrimSpace(string(raw))
		code := "backend_error"
		var env struct {
			Error struct {
				Message string `json:"message"`
				Code    string `json:"code"`
			} `json:"error"`
		}
		if json.Unmarshal(raw, &env) == nil && env.Error.Message != "" {
			msg = env.Error.Message
			if env.Error.Code != "" && safeUpstreamCode(env.Error.Code) {
				code = env.Error.Code
			}
		}
		return nil, &Error{
			Status: resp.StatusCode, Code: code, Message: scrub(msg, credentialValues(header)),
			Retryable:  resp.StatusCode == 429 || resp.StatusCode >= 500,
			RetryAfter: protocol.ParseRetryAfter(resp.Header, 0),
		}
	}
	return resp, nil
}

// safeUpstreamCode accepts an upstream error.code only when it is a short
// identifier. A code is forwarded to clients and logs verbatim, unlike the
// message (which is scrubbed), so free text there could carry an echoed
// credential or upstream detail.
func safeUpstreamCode(code string) bool {
	if len(code) > 64 {
		return false
	}
	for i := 0; i < len(code); i++ {
		c := code[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.') {
			return false
		}
	}
	return true
}

// ErrorClass names a transport error without its text (which may contain
// the upstream URL): eof, unexpected_eof, reset, broken_pipe, refused,
// timeout, upstream_idle or other. Empty for nil.
func ErrorClass(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, ErrUpstreamIdle) {
		return "upstream_idle"
	}
	return errClass(err)
}

// errClass names an error without its text, which may contain the upstream
// URL; the trace never records request content or addresses.
func errClass(err error) string {
	switch {
	case errors.Is(err, io.EOF):
		return "eof"
	case errors.Is(err, io.ErrUnexpectedEOF):
		return "unexpected_eof"
	case errors.Is(err, syscall.ECONNRESET):
		return "reset"
	case errors.Is(err, syscall.EPIPE):
		return "broken_pipe"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "refused"
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return "timeout"
	}
	return "other"
}

func (t *Transport) record(at *attemptTrace, attempt int, replay bool, status int, dispatch string, stale bool, errc string) {
	if t.onAttempt == nil {
		return
	}
	t.onAttempt(AttemptRecord{
		Attempt: attempt, Replay: replay, Reused: at.reused,
		IdleMs:      float64(at.idle.Microseconds()) / 1000,
		ConnWaitMs:  msSince(at.start, at.gotAt),
		WroteMs:     msSince(at.start, at.wroteAt),
		FirstByteMs: msSince(at.start, at.firstAt),
		Status:      status, Dispatch: dispatch, Stale: stale, Error: errc,
	})
}

func retryablePreHeader(err error) bool {
	var be *Error
	if !errors.As(err, &be) {
		return false
	}
	if be.Cause != nil && errors.Is(be.Cause, context.Canceled) {
		return false
	}
	return be.Retryable
}

// ErrUpstreamIdle reports that the upstream sent response headers and then
// no body bytes for longer than the backend timeout.
var ErrUpstreamIdle error = upstreamIdle{}

type upstreamIdle struct{}

func (upstreamIdle) Error() string {
	return "upstream sent no response data for longer than the backend timeout"
}
func (upstreamIdle) Timeout() bool   { return true }
func (upstreamIdle) Temporary() bool { return false }

// idleBody bounds the time each Read waits for upstream bytes. The clock runs
// only inside Read, so a slow downstream consumer (backpressure from a slow
// client) never counts against the upstream. When the bound expires the body
// is closed, which aborts the pending Read and the upstream connection (the
// documented way to abandon a net/http response); no per-attempt context is
// needed, which keeps the hot path to one timer per response.
type idleBody struct {
	rc    io.ReadCloser
	d     time.Duration
	timer *time.Timer
	fired atomic.Bool
}

func newIdleBody(rc io.ReadCloser, d time.Duration) io.ReadCloser {
	if d <= 0 {
		return rc
	}
	b := &idleBody{rc: rc, d: d}
	b.timer = time.AfterFunc(time.Hour, b.expire)
	b.timer.Stop()
	return b
}

func (b *idleBody) expire() {
	b.fired.Store(true)
	_ = b.rc.Close()
}

func (b *idleBody) Read(p []byte) (int, error) {
	b.timer.Reset(b.d)
	n, err := b.rc.Read(p)
	b.timer.Stop()
	if err != nil && err != io.EOF && b.fired.Load() {
		err = ErrUpstreamIdle
	}
	return n, err
}

func (b *idleBody) Close() error {
	b.timer.Stop()
	return b.rc.Close()
}
