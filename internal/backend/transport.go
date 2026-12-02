package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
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
}

// Transport owns connection pooling, pre-header retry and response-size limits.
// It never retries after a successful response has been returned to the caller.
type Transport struct {
	client           *http.Client
	retries          int
	retryBackoff     time.Duration
	maxResponseBytes int64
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
	}
}

func (t *Transport) Client() *http.Client    { return t.client }
func (t *Transport) MaxResponseBytes() int64 { return t.maxResponseBytes }
func (t *Transport) Retries() int            { return t.retries }
func (t *Transport) Backoff() time.Duration  { return t.retryBackoff }

// Post performs a JSON POST with bounded retries before response headers are
// observed. body must remain valid until Post returns; callers that pooled it
// may release it only after this call returns.
func (t *Transport) Post(ctx context.Context, rawURL string, header http.Header, body []byte) (*http.Response, error) {
	attempts := t.retries + 1
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		resp, err := t.postOnce(ctx, rawURL, header, body)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if attempt == attempts-1 || !retryablePreHeader(err) {
			return nil, err
		}
		if ctx.Err() != nil {
			return nil, err
		}
		delay := t.retryBackoff << attempt
		if be, ok := err.(*Error); ok && be.RetryAfter > 0 {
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
	return nil, lastErr
}

func (t *Transport) postOnce(ctx context.Context, rawURL string, header http.Header, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, rawURL, bytes.NewReader(body))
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
			return nil, &Error{Code: "canceled", Message: ctx.Err().Error(), Cause: ctx.Err()}
		}
		return nil, &Error{Code: "backend_unreachable", Message: err.Error(), Cause: err, Retryable: true}
	}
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
			if env.Error.Code != "" {
				code = env.Error.Code
			}
		}
		return nil, &Error{
			Status: resp.StatusCode, Code: code, Message: msg,
			Retryable:  resp.StatusCode == 429 || resp.StatusCode >= 500,
			RetryAfter: protocol.ParseRetryAfter(resp.Header, 0),
		}
	}
	return resp, nil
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
