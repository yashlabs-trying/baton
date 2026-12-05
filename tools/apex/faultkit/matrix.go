package faultkit

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Profile is one gateway configuration the matrix needs.
type Profile struct {
	Name           string
	BackendURL     string
	BackendTimeout time.Duration // header wait (and, after the fix, body idle) bound
	RequestTimeout time.Duration // server.request_timeout; 0 = none
	MaxConcurrent  int           // security.max_concurrent (= per tenant)
	// IdleConnTimeout is backend.idle_conn_timeout. The matrix uses the
	// documented setting (below the upstream keep-alive), so the keep-alive
	// close race, which no client can resolve, does not make cases flaky.
	IdleConnTimeout time.Duration
}

// Target runs Baton gateways for profiles. Implementations must configure
// auth with ClientToken, the backend api_key with Secret, model "m",
// execution native, backend max_retries 0, regeneration off, sessions off.
type Target interface {
	Start(p Profile) (baseURL string, err error)
	// Restart stops the named gateway gracefully (in-flight requests finish)
	// and starts it again with p on the same address.
	Restart(name string, p Profile) (baseURL string, err error)
	// Resources reports process resources (fds, threads, goroutines, rss_kb).
	Resources() map[string]float64
	Close()
}

// Expect is the preregistered expectation for one case. Empty fields are not
// checked. "" in Code or Dispatch means "absent".
type Expect struct {
	Status           []int    `json:"status,omitempty"`
	Code             []string `json:"code,omitempty"`
	Dispatch         []string `json:"dispatch,omitempty"`
	RetryAfter       bool     `json:"retry_after,omitempty"`
	Physical         []int    `json:"physical,omitempty"`
	MaxSeconds       float64  `json:"max_seconds,omitempty"`
	Complete         bool     `json:"complete,omitempty"`
	NotComplete      bool     `json:"not_complete,omitempty"`
	UpstreamCanceled bool     `json:"upstream_canceled,omitempty"`
	Note             string   `json:"note,omitempty"`
}

// Observed is what one client request produced.
type Observed struct {
	Status           int            `json:"status"`
	Code             string         `json:"code"`
	Dispatch         string         `json:"dispatch"`
	RetryAfter       string         `json:"retry_after,omitempty"`
	Physical         int            `json:"physical"`
	Seconds          float64        `json:"seconds"`
	Complete         bool           `json:"complete"`
	TransportErr     string         `json:"transport_error,omitempty"`
	UpstreamCanceled int            `json:"upstream_canceled"`
	Leak             string         `json:"leak,omitempty"`
	Extra            map[string]any `json:"extra,omitempty"`
}

type Result struct {
	Case     string   `json:"case"`
	Expect   Expect   `json:"expect"`
	Got      Observed `json:"got"`
	Pass     bool     `json:"pass"`
	Failures []string `json:"failures,omitempty"`
}

// Case is one matrix row.
type Case struct {
	Name    string
	Profile string
	Expect  Expect
	run     func(r *Runner, c Case) Observed
}

// Runner owns the fault endpoints and the gateways.
type Runner struct {
	T        Target
	Up       *Upstream
	Up2      *Upstream
	EOF      *EOFListener
	TLS      *httptest.Server
	refused  string
	base     map[string]string
	profiles map[string]Profile
	client   *http.Client
	seq      atomic.Int64
	secrets  []string
}

const (
	backendTimeout  = 2 * time.Second
	upstreamIdle    = time.Second
	gatewayIdleConn = 700 * time.Millisecond
)

// NewRunner starts the fault endpoints and one gateway per profile.
func NewRunner(t Target) (*Runner, error) {
	r := &Runner{T: t, base: map[string]string{}, profiles: map[string]Profile{},
		client: &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{MaxIdleConnsPerHost: 64}}}
	var err error
	if r.Up, err = StartUpstream("127.0.0.1:0"); err != nil {
		return nil, err
	}
	if r.Up2, err = StartUpstream("127.0.0.1:0"); err != nil {
		return nil, err
	}
	if r.EOF, err = StartEOFListener(); err != nil {
		return nil, err
	}
	r.TLS = httptest.NewTLSServer(http.HandlerFunc(r.Up.serve)) // self-signed: verification must fail
	if r.refused, err = RefusedURL(); err != nil {
		return nil, err
	}
	main := Profile{Name: "main", BackendURL: r.Up.URL(), BackendTimeout: backendTimeout, MaxConcurrent: 256}
	ps := []Profile{
		main,
		{Name: "refused", BackendURL: r.refused, BackendTimeout: backendTimeout, MaxConcurrent: 256},
		{Name: "dns", BackendURL: DNSFailURL, BackendTimeout: backendTimeout, MaxConcurrent: 256},
		{Name: "tls", BackendURL: r.TLS.URL, BackendTimeout: backendTimeout, MaxConcurrent: 256},
		{Name: "eofaccept", BackendURL: r.EOF.URL(), BackendTimeout: backendTimeout, MaxConcurrent: 256},
		{Name: "deadline", BackendURL: r.Up.URL(), BackendTimeout: 30 * time.Second, RequestTimeout: time.Second, MaxConcurrent: 256},
		{Name: "saturation", BackendURL: r.Up.URL(), BackendTimeout: backendTimeout, MaxConcurrent: 4},
	}
	for i := range ps {
		ps[i].IdleConnTimeout = gatewayIdleConn
	}
	main.IdleConnTimeout = gatewayIdleConn
	for _, p := range ps {
		u, err := t.Start(p)
		if err != nil {
			return nil, fmt.Errorf("start %s: %w", p.Name, err)
		}
		r.base[p.Name], r.profiles[p.Name] = u, p
	}
	r.secrets = []string{Secret, ClientToken, r.Up.Addr, r.Up2.Addr, strings.TrimPrefix(r.TLS.URL, "https://"),
		strings.TrimPrefix(r.EOF.URL(), "http://"), strings.TrimPrefix(r.refused, "http://"), "baton-faultkit.invalid"}
	return r, nil
}

func (r *Runner) Close() {
	r.T.Close()
	r.Up.Stop()
	r.Up2.Stop()
	r.EOF.Close()
	r.TLS.Close()
}

// restart restarts a gateway and drops the client's pooled connections to
// the old process: a keep-alive connection the old server closed during
// shutdown would otherwise fail the next request with EOF on the client
// side (the standard client keep-alive race, not gateway behavior).
func (r *Runner) restart(name string, p Profile) (string, error) {
	u, err := r.T.Restart(name, p)
	r.client.CloseIdleConnections()
	return u, err
}

func (r *Runner) newID() string { return fmt.Sprintf("c%d", r.seq.Add(1)) }

// Model is the client-facing model id requests use.
var Model = "m"

func body(mode, id string, stream bool) []byte {
	return []byte(fmt.Sprintf(`{"model":%q,"stream":%v,"messages":[{"role":"user","content":"FAULT:%s:%s"}]}`, Model, stream, mode, id))
}

// do sends one request and classifies the response.
func (r *Runner) do(ctx context.Context, profile string, b []byte, stream bool, readDelay time.Duration) Observed {
	t0 := time.Now()
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, r.base[profile]+"/v1/chat/completions", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+ClientToken)
	resp, err := r.client.Do(req)
	if err != nil {
		return Observed{TransportErr: errClassOf(err), Seconds: time.Since(t0).Seconds()}
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	var rerr error
	if readDelay > 0 {
		p := make([]byte, 4096)
		for {
			n, e := resp.Body.Read(p)
			buf.Write(p[:n])
			if e != nil {
				if e != io.EOF {
					rerr = e
				}
				break
			}
			time.Sleep(readDelay)
		}
	} else {
		_, rerr = io.Copy(&buf, resp.Body)
	}
	o := Observed{Status: resp.StatusCode, Dispatch: resp.Header.Get("X-Baton-Dispatch"),
		RetryAfter: resp.Header.Get("Retry-After"), Seconds: time.Since(t0).Seconds()}
	if rerr != nil {
		o.TransportErr = "body:" + errClassOf(rerr)
	}
	o.Code = errorCode(buf.Bytes())
	o.Complete = rerr == nil && resp.StatusCode == 200 && complete(buf.Bytes(), stream)
	var hdr strings.Builder
	for k, vs := range resp.Header {
		hdr.WriteString(k + ": " + strings.Join(vs, ",") + "\n")
	}
	all := hdr.String() + buf.String()
	for _, s := range r.secrets {
		if s != "" && strings.Contains(all, s) {
			o.Leak = s
			break
		}
	}
	return o
}

func errClassOf(err error) string {
	s := err.Error()
	switch {
	case strings.Contains(s, "refused"):
		return "refused"
	case strings.Contains(s, "EOF"):
		return "eof"
	case strings.Contains(s, "reset"):
		return "reset"
	case strings.Contains(s, "canceled"):
		return "canceled"
	case strings.Contains(s, "deadline") || strings.Contains(s, "Timeout"):
		return "timeout"
	}
	return "other"
}

// errorCode extracts error.code from a JSON error body or the first SSE error event.
func errorCode(b []byte) string {
	var env struct {
		Error *struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if json.Unmarshal(b, &env) == nil && env.Error != nil {
		return env.Error.Code
	}
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		d, ok := strings.CutPrefix(sc.Text(), "data:")
		if !ok {
			continue
		}
		if json.Unmarshal([]byte(strings.TrimSpace(d)), &env) == nil && env.Error != nil {
			return env.Error.Code
		}
	}
	return ""
}

// complete applies the load generator's success rules.
func complete(b []byte, stream bool) bool {
	type choice struct {
		FinishReason *string `json:"finish_reason"`
	}
	type comp struct {
		Choices []choice        `json:"choices"`
		Error   json.RawMessage `json:"error"`
	}
	if !stream {
		var c comp
		return json.Unmarshal(b, &c) == nil && len(c.Error) == 0 && len(c.Choices) > 0 &&
			c.Choices[0].FinishReason != nil && *c.Choices[0].FinishReason != ""
	}
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	finished, done := false, false
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		d, ok := strings.CutPrefix(line, "data:")
		if !ok || done {
			return false
		}
		d = strings.TrimSpace(d)
		if d == "[DONE]" {
			done = true
			continue
		}
		var c comp
		if json.Unmarshal([]byte(d), &c) != nil || len(c.Error) > 0 {
			return false
		}
		for _, ch := range c.Choices {
			if ch.FinishReason != nil && *ch.FinishReason != "" {
				finished = true
			}
		}
	}
	return finished && done
}

// simple: one request with a fault mode against a profile.
func simple(mode string, stream bool) func(*Runner, Case) Observed {
	return func(r *Runner, c Case) Observed {
		id := r.newID()
		o := r.do(context.Background(), c.Profile, body(mode, id, stream), stream, 0)
		time.Sleep(50 * time.Millisecond)
		o.Physical = r.Up.Hits(id)
		o.UpstreamCanceled = r.Up.Canceled(id)
		return o
	}
}

// Cases is the preregistered matrix. Expectations were written from the
// source (internal/backend/transport.go, openai.go, internal/gateway
// stream.go/nonstream.go/protocol_http.go) before the matrix was first run.
func Cases() []Case {
	ok := Expect{Status: []int{200}, Code: []string{""}, Complete: true, Physical: []int{1}}
	unreachable := func(dispatch ...string) Expect {
		return Expect{Status: []int{502}, Code: []string{"backend_unreachable"}, Dispatch: dispatch, NotComplete: true, MaxSeconds: 5}
	}
	return []Case{
		{"baseline_ok", "main", ok, simple("ok", false)},
		{"baseline_ok_stream", "main", ok, simple("ok", true)},
		{"connection_refused", "refused", withNote(withPhysical(unreachable("not_dispatched"), 0), "dial fails; retryable for the caller"), aux("refused")},
		{"dns_failure", "dns", withNote(withPhysical(unreachable("not_dispatched"), 0), "lookup fails; no name or address in the message"), aux("dns")},
		{"tls_failure", "tls", withNote(withPhysical(unreachable("not_dispatched"), 0), "self-signed certificate is rejected; no request reaches the upstream"), aux("tls")},
		{"eof_before_dispatch", "eofaccept", withNote(unreachable("not_dispatched", "dispatched_unknown"), "upstream resets at accept; dispatch depends on whether the write completed"), aux("eofaccept")},
		{"eof_after_receipt", "main", withPhysical(unreachable("dispatched_unknown"), 1), simple("eof_after_receipt", false)},
		{"exec_then_disconnect", "main", withPhysical(unreachable("dispatched_unknown"), 1), simple("exec_disconnect", false)},
		// Corrected after the first run (see reports/apex-closure): Go's
		// net/http header-timeout error matches context.DeadlineExceeded, so
		// mapBackendError reports code "timeout"; the preregistered
		// "backend_unreachable" misread the standard library, not Baton.
		{"response_header_timeout", "main", Expect{Status: []int{504}, Code: []string{"timeout"}, Dispatch: []string{"dispatched_unknown"},
			Physical: []int{1}, MaxSeconds: backendTimeout.Seconds() + 1.5, NotComplete: true, UpstreamCanceled: true,
			Note: "backend.timeout bounds the header wait; not retried (dispatch unknown). Expectation corrected after run 1; status 504 since the release candidate (was 502)."}, simple("hang", false)},
		{"idle_stall_after_headers", "main", Expect{Status: []int{502}, Code: []string{"backend_read_error"}, Physical: []int{1},
			MaxSeconds: backendTimeout.Seconds() + 2, NotComplete: true, UpstreamCanceled: true,
			Note: "an upstream that stops sending after headers must not pin the request forever"}, simple("stall", false)},
		{"idle_stall_mid_stream", "main", Expect{Code: []string{"backend_stream_error", "backend_read_error"}, Physical: []int{1},
			MaxSeconds: backendTimeout.Seconds() + 2, NotComplete: true, UpstreamCanceled: true,
			Note: "stream stalls after one chunk; must end with a typed error"}, simple("stall_stream", true)},
		{"upstream_429", "main", Expect{Status: []int{429}, Code: []string{"rate_limit_exceeded"}, RetryAfter: true, Physical: []int{1}, NotComplete: true,
			Note: "upstream status, code and Retry-After pass through; max_retries 0 means one attempt"}, simple("s429", false)},
		{"upstream_503_echoing_credentials", "main", Expect{Status: []int{503}, Code: []string{"backend_error"}, Physical: []int{1}, NotComplete: true,
			Note: "upstream echoes the bearer header, the bare key and its host; none may reach the client"}, simple("s503", false)},
		{"malformed_json", "main", Expect{Status: []int{502}, Code: []string{"backend_bad_json"}, Physical: []int{1}, NotComplete: true}, simple("malformed", false)},
		{"truncated_body", "main", Expect{Status: []int{502}, Code: []string{"backend_read_error"}, Physical: []int{1}, NotComplete: true}, simple("truncated", false)},
		{"partial_stream", "main", Expect{Code: []string{"backend_stream_error", "backend_stream_incomplete"}, Physical: []int{1}, NotComplete: true,
			Note: "stream cut after one chunk: typed error, never a fabricated finish or [DONE]"}, simple("partial_stream", true)},
		{"malformed_stream_chunk", "main", Expect{Code: []string{"backend_bad_chunk"}, Physical: []int{1}, NotComplete: true}, simple("bad_chunk", true)},
		{"slow_upstream", "main", withNote(ok, "400 ms before headers, inside backend.timeout"), simple("slow", false)},
		{"slow_client", "main", withNote(ok, "256 KiB stream read at 4 KiB per 2 ms; must complete intact"), slowClient},
		{"client_cancel", "main", Expect{Physical: []int{1}, UpstreamCanceled: true, MaxSeconds: 3,
			Note: "client cancels mid-generation; upstream request must be closed and not retried"}, clientCancel},
		{"request_deadline", "deadline", Expect{Status: []int{504}, Code: []string{"timeout"}, Physical: []int{1}, MaxSeconds: 2.5, NotComplete: true, UpstreamCanceled: true,
			Note: "server.request_timeout 1s; mapBackendError maps DeadlineExceeded to code timeout, status 504 since the release candidate (was 502)"}, simple("hang", false)},
		{"upstream_idle_close", "main", Expect{Status: []int{200}, Complete: true, Physical: []int{1},
			Note: "upstream closes idle keep-alive after 1 s, gateway idle_conn_timeout 700 ms (documented setting); a request after 1.5 s must succeed. Harness change after run 2: upstream idle was 150 ms with the 90 s default pool timeout, which exposed the documented keep-alive race in unrelated cases."}, idleClose},
		{"backend_restart", "main", Expect{Status: []int{200}, Complete: true,
			Note: "during the outage: 502 backend_unreachable, dispatch not_dispatched or dispatched_unknown (pooled connection closed under it; corrected after the first genuine-deps run); after restart: success, no stale-pool failure"}, backendRestart},
		{"backend_replacement", "main", Expect{Status: []int{200}, Complete: true, Physical: []int{1},
			Note: "gateway restarted with a new backend URL; old upstream gets no traffic"}, backendReplacement},
		{"gateway_restart_as_reload", "main", Expect{Status: []int{200}, Complete: true,
			Note: "no hot reload exists; graceful restart must finish the in-flight request and serve after restart"}, gatewayRestart},
		{"saturation", "saturation", Expect{Code: []string{"", "overloaded"},
			Note: "12 concurrent 1 s requests vs max_concurrent 4: <=4 succeed, the rest 503 overloaded with Retry-After, upstream peak <=4"}, saturation},
	}
}

func withNote(e Expect, n string) Expect     { e.Note = n; return e }
func withPhysical(e Expect, n ...int) Expect { e.Physical = n; return e }

func aux(kind string) func(*Runner, Case) Observed {
	return func(r *Runner, c Case) Observed {
		before := r.EOF.Accepts()
		id := r.newID()
		o := r.do(context.Background(), c.Profile, body("ok", id, false), false, 0)
		o.Physical = r.Up.Hits(id) // the TLS endpoint shares the upstream's counters
		if kind == "eofaccept" {
			o.Extra = map[string]any{"accepts": r.EOF.Accepts() - before}
		}
		return o
	}
}

func slowClient(r *Runner, c Case) Observed {
	id := r.newID()
	o := r.do(context.Background(), c.Profile, body("big_stream", id, true), true, 2*time.Millisecond)
	o.Physical = r.Up.Hits(id)
	return o
}

func clientCancel(r *Runner, c Case) Observed {
	id := r.newID()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan Observed, 1)
	go func() { done <- r.do(ctx, c.Profile, body("hang", id, true), true, 0) }()
	if !r.Up.WaitSeen(id, 5*time.Second) {
		cancel()
		return Observed{TransportErr: "request never reached upstream"}
	}
	t0 := time.Now()
	cancel()
	o := <-done
	for time.Since(t0) < 3*time.Second && r.Up.Canceled(id) == 0 {
		time.Sleep(5 * time.Millisecond)
	}
	o.Seconds = time.Since(t0).Seconds()
	time.Sleep(300 * time.Millisecond) // a retry, if any, would arrive here
	o.Physical = r.Up.Hits(id)
	o.UpstreamCanceled = r.Up.Canceled(id)
	return o
}

func idleClose(r *Runner, c Case) Observed {
	first := simple("ok", false)(r, c)
	time.Sleep(1500 * time.Millisecond)
	o := simple("ok", false)(r, c)
	o.Extra = map[string]any{"first_status": first.Status}
	if first.Status != 200 {
		o.Status = first.Status
	}
	return o
}

func backendRestart(r *Runner, c Case) Observed {
	simple("ok", false)(r, c) // leave a pooled connection to the old process
	r.Up.Stop()
	down := r.do(context.Background(), c.Profile, body("ok", r.newID(), false), false, 0)
	if err := r.Up.Restart(); err != nil {
		return Observed{TransportErr: "restart: " + err.Error()}
	}
	o := simple("ok", false)(r, c)
	o.Extra = map[string]any{"outage_status": down.Status, "outage_code": down.Code, "outage_dispatch": down.Dispatch}
	// The outage request may land on a pooled connection the stopped
	// upstream closed before the gateway noticed: the full request is then
	// written and EOF follows, which the transport correctly reports as
	// dispatched_unknown (it cannot know the request was not processed).
	if down.Status != 502 || down.Code != "backend_unreachable" ||
		(down.Dispatch != "not_dispatched" && down.Dispatch != "dispatched_unknown") || down.Leak != "" {
		o.Extra["outage_unexpected"] = true
		o.Status = -1
	}
	return o
}

func backendReplacement(r *Runner, c Case) Observed {
	p := r.profiles["main"]
	p.BackendURL = r.Up2.URL()
	u, err := r.restart("main", p)
	if err != nil {
		return Observed{TransportErr: "restart: " + err.Error()}
	}
	r.base["main"] = u
	id := r.newID()
	o := r.do(context.Background(), "main", body("ok", id, false), false, 0)
	time.Sleep(50 * time.Millisecond)
	o.Physical = r.Up2.Hits(id)
	o.Extra = map[string]any{"old_upstream_hits": r.Up.Hits(id)}
	if r.Up.Hits(id) != 0 {
		o.Status = -1
	}
	// Restore the original backend for the remaining cases.
	if u, err = r.restart("main", r.profiles["main"]); err != nil {
		o.TransportErr = "restore: " + err.Error()
	}
	r.base["main"] = u
	return o
}

func gatewayRestart(r *Runner, c Case) Observed {
	id := r.newID()
	done := make(chan Observed, 1)
	go func() { done <- r.do(context.Background(), "main", body("slow1s", id, false), false, 0) }()
	if !r.Up.WaitSeen(id, 5*time.Second) {
		return Observed{TransportErr: "in-flight request never reached upstream"}
	}
	u, err := r.restart("main", r.profiles["main"])
	if err != nil {
		return Observed{TransportErr: "restart: " + err.Error()}
	}
	r.base["main"] = u
	inflight := <-done
	o := simple("ok", false)(r, c)
	o.Extra = map[string]any{"inflight_status": inflight.Status, "inflight_complete": inflight.Complete, "inflight_physical": r.Up.Hits(id)}
	if !inflight.Complete {
		o.Status = -1
	}
	return o
}

func saturation(r *Runner, c Case) Observed {
	const n = 12
	r.Up.Peak()
	var wg sync.WaitGroup
	res := make([]Observed, n)
	ids := make([]string, n)
	for i := range res {
		ids[i] = r.newID()
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			res[i] = r.do(context.Background(), c.Profile, body("slow1s", ids[i], false), false, 0)
		}(i)
	}
	wg.Wait()
	peak := r.Up.Peak()
	okN, over, other, hits := 0, 0, 0, 0
	retryAfter := true
	codes := map[string]int{}
	for i, o := range res {
		hits += r.Up.Hits(ids[i])
		codes[fmt.Sprintf("%d/%s", o.Status, o.Code)]++
		switch {
		case o.Complete:
			okN++
		case o.Status == 503 && o.Code == "overloaded":
			over++
			retryAfter = retryAfter && o.RetryAfter != ""
		default:
			other++
		}
	}
	o := Observed{Status: 200, Physical: hits, Extra: map[string]any{"ok": okN, "overloaded": over, "other": other,
		"upstream_peak": peak, "retry_after_on_all_rejections": retryAfter, "outcomes": codes}}
	if okN < 1 || okN > 4 || over+okN != n || peak > 4 || hits != okN || !retryAfter {
		o.Status = -1
	}
	for _, x := range res {
		if x.Leak != "" {
			o.Leak = x.Leak
		}
	}
	return o
}

// Check compares an observation with its expectation.
func Check(e Expect, o Observed) []string {
	var f []string
	in := func(v int, xs []int) bool {
		for _, x := range xs {
			if v == x {
				return true
			}
		}
		return false
	}
	ins := func(v string, xs []string) bool {
		for _, x := range xs {
			if v == x {
				return true
			}
		}
		return false
	}
	if o.Status == -1 {
		f = append(f, "composite check failed (see extra)")
	}
	if len(e.Status) > 0 && !in(o.Status, e.Status) {
		f = append(f, fmt.Sprintf("status %d not in %v", o.Status, e.Status))
	}
	if len(e.Code) > 0 && !ins(o.Code, e.Code) {
		f = append(f, fmt.Sprintf("code %q not in %q", o.Code, e.Code))
	}
	if len(e.Dispatch) > 0 && !ins(o.Dispatch, e.Dispatch) {
		f = append(f, fmt.Sprintf("dispatch %q not in %q", o.Dispatch, e.Dispatch))
	}
	if e.RetryAfter && o.RetryAfter == "" {
		f = append(f, "Retry-After missing")
	}
	if len(e.Physical) > 0 && !in(o.Physical, e.Physical) {
		f = append(f, fmt.Sprintf("physical upstream requests %d not in %v", o.Physical, e.Physical))
	}
	if e.MaxSeconds > 0 && o.Seconds > e.MaxSeconds {
		f = append(f, fmt.Sprintf("took %.2fs > %.2fs", o.Seconds, e.MaxSeconds))
	}
	if e.Complete && !o.Complete {
		f = append(f, "response not a complete success")
	}
	if e.NotComplete && o.Complete {
		f = append(f, "fault produced a response that looks like a complete success")
	}
	if e.UpstreamCanceled && o.UpstreamCanceled == 0 {
		f = append(f, "upstream request was not closed")
	}
	if o.Leak != "" {
		f = append(f, "client-visible response contains a secret or upstream address")
	}
	if o.TransportErr != "" && (e.Complete || len(e.Status) > 0) {
		f = append(f, "client transport error: "+o.TransportErr)
	}
	return f
}

// Run executes every case (or those named in only) and then checks that
// resources returned to baseline.
func (r *Runner) Run(only map[string]bool, emit func(Result)) (pass bool) {
	pass = true
	time.Sleep(200 * time.Millisecond)
	before := r.T.Resources()
	for _, c := range Cases() {
		if len(only) > 0 && !only[c.Name] {
			continue
		}
		o := c.run(r, c)
		f := Check(c.Expect, o)
		res := Result{Case: c.Name, Expect: c.Expect, Got: o, Pass: len(f) == 0, Failures: f}
		pass = pass && res.Pass
		emit(res)
	}
	// Resource release: the upstream must see no lingering requests and the
	// gateway must return near its pre-matrix footprint.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) && r.Up.Active() > 0 {
		time.Sleep(20 * time.Millisecond)
	}
	r.client.CloseIdleConnections()
	time.Sleep(time.Second)
	after := r.T.Resources()
	res := Result{Case: "resource_release", Expect: Expect{Note: "upstream active 0; fds and goroutines within baseline+16 after idle"},
		Got: Observed{Extra: map[string]any{"before": before, "after": after, "upstream_active": r.Up.Active()}}}
	if r.Up.Active() != 0 {
		res.Failures = append(res.Failures, fmt.Sprintf("upstream still serving %d requests", r.Up.Active()))
	}
	keys := make([]string, 0, len(after))
	for k := range after {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if k == "rss_kb" {
			continue
		}
		if b, ok := before[k]; ok && after[k] > b+16 {
			res.Failures = append(res.Failures, fmt.Sprintf("%s grew %v -> %v", k, b, after[k]))
		}
	}
	res.Pass = len(res.Failures) == 0
	pass = pass && res.Pass
	emit(res)
	return pass
}

// Preregistration returns the expectation table as JSON lines.
func Preregistration() []byte {
	var b bytes.Buffer
	for _, c := range Cases() {
		line, _ := json.Marshal(map[string]any{"case": c.Name, "profile": c.Profile, "expect": c.Expect})
		b.Write(line)
		b.WriteByte('\n')
	}
	return b.Bytes()
}
