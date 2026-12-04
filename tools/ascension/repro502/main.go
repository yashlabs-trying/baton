// Command repro502 is a controlled reproducer for gateway-returned HTTP 502s
// on a degraded upstream path (Operation Ascension P0).
//
// It runs, in one process, a vLLM-like upstream (non-streaming chat
// completions, configurable latency and keep-alive idle timeout) behind a TCP
// "tunnel" that can add one-way delay and inject the failure modes of an SSH
// -L forward: dropping newly opened channels, or resetting every live
// channel at once. A Baton binary is started as a subprocess pointing at the
// tunnel. The same driver then sends identical traffic to the tunnel
// (Direct) and to Baton, and records every request outcome with timestamps,
// HTTP status, transport error class and X-Baton-Dispatch.
//
// Output is JSONL, one line per request, plus a summary line per arm.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type upstream struct {
	latency time.Duration
	jitter  time.Duration
	started atomic.Int64 // requests whose body was fully read (would run inference)
	done    atomic.Int64
}

func (u *upstream) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/v1/models" {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"object":"list","data":[{"id":"mock","object":"model"}]}`)
		return
	}
	io.Copy(io.Discard, r.Body)
	u.started.Add(1)
	d := u.latency
	if u.jitter > 0 {
		d += time.Duration(rand.Int63n(int64(u.jitter)))
	}
	select {
	case <-time.After(d):
	case <-r.Context().Done():
		return
	}
	u.done.Add(1)
	w.Header().Set("Content-Type", "application/json")
	io.WriteString(w, `{"id":"chatcmpl-1","object":"chat.completion","created":1,"model":"mock","choices":[{"index":0,"message":{"role":"assistant","content":"OK."},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":2,"total_tokens":12}}`)
}

// tunnel is a TCP forwarder with optional one-way delay and fault injection.
type tunnel struct {
	ln       net.Listener
	target   string
	delay    time.Duration
	mu       sync.Mutex
	conns    map[net.Conn]net.Conn
	dropNew  atomic.Bool
	accepted atomic.Int64
	dropped  atomic.Int64
}

func (t *tunnel) serve() {
	for {
		c, err := t.ln.Accept()
		if err != nil {
			return
		}
		t.accepted.Add(1)
		if t.dropNew.Load() {
			// SSH -L behaviour when the channel open fails: the local socket
			// was accepted, the client writes its request, then the socket
			// is closed without a response.
			t.dropped.Add(1)
			go func() {
				c.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
				buf := make([]byte, 4096)
				c.Read(buf)
				time.Sleep(t.delay)
				c.Close()
			}()
			continue
		}
		go t.pipe(c)
	}
}

func (t *tunnel) pipe(c net.Conn) {
	u, err := net.Dial("tcp", t.target)
	if err != nil {
		c.Close()
		return
	}
	t.mu.Lock()
	t.conns[c] = u
	t.mu.Unlock()
	defer func() {
		t.mu.Lock()
		delete(t.conns, c)
		t.mu.Unlock()
	}()
	var wg sync.WaitGroup
	cp := func(dst, src net.Conn) {
		defer wg.Done()
		buf := make([]byte, 32<<10)
		for {
			n, err := src.Read(buf)
			if n > 0 {
				if t.delay > 0 {
					time.Sleep(t.delay)
				}
				if _, werr := dst.Write(buf[:n]); werr != nil {
					break
				}
			}
			if err != nil {
				break
			}
		}
		// Propagate the close after the one-way delay, as a remote close
		// would arrive over a real path.
		if t.delay > 0 {
			time.Sleep(t.delay)
		}
		dst.Close()
		src.Close()
	}
	wg.Add(2)
	go cp(u, c)
	go cp(c, u)
	wg.Wait()
}

// resetAll closes every live tunnelled connection (channel reset).
func (t *tunnel) resetAll() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	n := 0
	for c, u := range t.conns {
		if tc, ok := c.(*net.TCPConn); ok {
			tc.SetLinger(0)
		}
		c.Close()
		u.Close()
		n++
	}
	return n
}

type rec struct {
	Arm      string  `json:"arm"`
	Scenario string  `json:"scenario"`
	TStartMs float64 `json:"t_start_ms"`
	LatMs    float64 `json:"latency_ms"`
	Status   int     `json:"status"`
	Err      string  `json:"error,omitempty"`
	Dispatch string  `json:"dispatch,omitempty"`
	Code     string  `json:"code,omitempty"`
	Attempts string  `json:"physical_attempts,omitempty"`
}

var body = []byte(`{"model":"mock","messages":[{"role":"user","content":"hello"}],"max_tokens":4,"temperature":0}`)

func errClass(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, io.EOF), strings.Contains(err.Error(), "EOF"):
		return "transport_eof"
	case errors.Is(err, syscall.ECONNRESET), strings.Contains(err.Error(), "reset"):
		return "transport_reset"
	case errors.Is(err, context.DeadlineExceeded), strings.Contains(err.Error(), "Timeout"):
		return "transport_timeout"
	}
	return "transport_other"
}

func doReq(client *http.Client, url, arm, scen string, t0 time.Time) rec {
	req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer local")
	s := time.Now()
	r := rec{Arm: arm, Scenario: scen, TStartMs: float64(s.Sub(t0).Microseconds()) / 1000}
	resp, err := client.Do(req)
	if err != nil {
		r.Err = errClass(err)
	} else {
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		r.Status = resp.StatusCode
		r.Dispatch = resp.Header.Get("X-Baton-Dispatch")
		r.Attempts = resp.Header.Get("X-Baton-Physical-Attempts")
		if resp.StatusCode != 200 {
			var e struct {
				Error struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			json.Unmarshal(b, &e)
			r.Code = e.Error.Code
		}
	}
	r.LatMs = float64(time.Since(s).Microseconds()) / 1000
	return r
}

func newClient(conc int) *http.Client {
	tr := &http.Transport{MaxIdleConns: conc * 2, MaxIdleConnsPerHost: conc * 2, IdleConnTimeout: 90 * time.Second}
	return &http.Client{Transport: tr, Timeout: 60 * time.Second}
}

// closedLoop runs conc workers for dur; fault (if any) fires at faultAt.
func closedLoop(url, arm, scen string, conc int, dur time.Duration, fault func()) []rec {
	client := newClient(conc)
	defer client.CloseIdleConnections()
	t0 := time.Now()
	var mu sync.Mutex
	var out []rec
	var wg sync.WaitGroup
	stop := time.Now().Add(dur)
	for i := 0; i < conc; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for time.Now().Before(stop) {
				r := doReq(client, url, arm, scen, t0)
				mu.Lock()
				out = append(out, r)
				mu.Unlock()
			}
		}()
	}
	if fault != nil {
		fault()
	}
	wg.Wait()
	return out
}

// bursty sends bursts of n concurrent requests separated by gap±jitter, the
// pattern that exposes the keep-alive close race (pooled connections sit
// idle for about the upstream's keep-alive timeout).
func bursty(url, arm, scen string, n, bursts int, gap, jitter time.Duration, seed int64) []rec {
	client := newClient(n)
	defer client.CloseIdleConnections()
	rng := rand.New(rand.NewSource(seed))
	t0 := time.Now()
	var out []rec
	for b := 0; b < bursts; b++ {
		var mu sync.Mutex
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				r := doReq(client, url, arm, scen, t0)
				mu.Lock()
				out = append(out, r)
				mu.Unlock()
			}()
		}
		wg.Wait()
		time.Sleep(gap - jitter + time.Duration(rng.Int63n(int64(2*jitter)+1)))
	}
	return out
}

type summary struct {
	Arm, Scenario    string
	Total, OK        int
	Failures         map[string]int
	UpstreamStarted  int64 `json:"upstream_started_delta"`
	TunnelAccepted   int64 `json:"tunnel_accepted_delta"`
	P50Ms, P99Ms     float64
	FailureWindowsMs []float64 `json:"failure_start_ms_sample,omitempty"`
}

func summarize(rs []rec, up int64, acc int64) summary {
	s := summary{Failures: map[string]int{}, UpstreamStarted: up, TunnelAccepted: acc}
	var lat []float64
	for _, r := range rs {
		s.Arm, s.Scenario = r.Arm, r.Scenario
		s.Total++
		if r.Status == 200 {
			s.OK++
			lat = append(lat, r.LatMs)
			continue
		}
		k := r.Err
		if r.Status != 0 {
			k = fmt.Sprintf("status_%d", r.Status)
			if r.Code != "" {
				k += "/" + r.Code
			}
			if r.Dispatch != "" {
				k += "/" + r.Dispatch
			}
		}
		s.Failures[k]++
		if len(s.FailureWindowsMs) < 8 {
			s.FailureWindowsMs = append(s.FailureWindowsMs, r.TStartMs)
		}
	}
	sort.Float64s(lat)
	if len(lat) > 0 {
		s.P50Ms = lat[len(lat)/2]
		s.P99Ms = lat[(len(lat)*99)/100]
	}
	return s
}

func writeCfg(path, profilesDir, tunnelAddr, idle, replay string, port int) error {
	cfg := fmt.Sprintf(`server:
  addr: "127.0.0.1:%d"
  max_body_bytes: 8388608
  read_header_timeout: 10s
  read_timeout: 30s
  request_timeout: 120s
  profiles_dir: "%s"
auth:
  required: true
  tokens:
    - token: "local"
      id: q
      tenant: q
model:
  id: "qwen2.5-7b-instruct-awq"
  execution: native
backend:
  name: vllm
  type: openai
  base_url: "http://%s"
  model: "mock"
  timeout: 120s
%s  connection_replay: {mode: %s}
  capabilities: {native_tool_parsing: true, structured_output: true, raw_completion: true, usage: true, cancellation: true}
reliability:
  mode: strict
  regeneration: {enabled: false, max_attempts: 0}
security:
  max_concurrent: 64
  max_concurrent_per_tenant: 64
  rate_limit_rps: 0
  rate_limit_burst: 0
  allowed_backend_hosts: ["127.0.0.1", "localhost"]
sessions: {enabled: false}
telemetry: {log_level: "info", metrics: true, transport_trace: true}
tool_catalog: {mode: off}
`, port, profilesDir, tunnelAddr, idleLine(idle), replay)
	return os.WriteFile(path, []byte(cfg), 0o644)
}

// idleLine omits idle_conn_timeout when idle is "default" so the arm runs
// on whatever the binary under test ships as its default.
func idleLine(idle string) string {
	if idle == "default" {
		return ""
	}
	return "  idle_conn_timeout: " + idle + "\n"
}

func startBaton(bin, cfgPath, logPath string, port int) (*exec.Cmd, error) {
	lf, err := os.Create(logPath)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(bin, "--config", cfgPath)
	cmd.Stdout, cmd.Stderr = lf, lf
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	for i := 0; i < 100; i++ {
		if c, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port)); err == nil {
			c.Close()
			return cmd, nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	cmd.Process.Kill()
	return nil, fmt.Errorf("baton did not start; see %s", logPath)
}

func main() {
	batonBin := flag.String("baton", "baton", "baton binary")
	out := flag.String("out", "repro502", "output directory")
	upIdle := flag.Duration("upstream-idle", 5*time.Second, "upstream keep-alive idle timeout (vLLM/uvicorn default 5s)")
	delay := flag.Duration("delay", 40*time.Millisecond, "tunnel one-way delay")
	lat := flag.Duration("latency", 300*time.Millisecond, "upstream base latency")
	conc := flag.Int("c", 32, "concurrency")
	bursts := flag.Int("bursts", 40, "bursts in the keep-alive race scenario")
	profiles := flag.String("profiles", "profiles/models", "Baton model profiles directory")
	flag.Parse()
	os.MkdirAll(*out, 0o755)

	up := &upstream{latency: *lat, jitter: *lat / 2}
	uln, _ := net.Listen("tcp", "127.0.0.1:0")
	srv := &http.Server{Handler: up, IdleTimeout: *upIdle}
	go srv.Serve(uln)

	tl, _ := net.Listen("tcp", "127.0.0.1:0")
	tun := &tunnel{ln: tl, target: uln.Addr().String(), delay: *delay, conns: map[net.Conn]net.Conn{}}
	go tun.serve()
	direct := "http://" + tl.Addr().String() + "/v1/chat/completions"

	rf, _ := os.Create(filepath.Join(*out, "requests.jsonl"))
	defer rf.Close()
	sf, _ := os.Create(filepath.Join(*out, "summary.jsonl"))
	defer sf.Close()
	emit := func(rs []rec, s summary) {
		enc := json.NewEncoder(rf)
		for _, r := range rs {
			enc.Encode(r)
		}
		json.NewEncoder(sf).Encode(s)
		b, _ := json.Marshal(s)
		fmt.Println(string(b))
	}
	run := func(arm, url, scen string, f func(url, arm, scen string) []rec) {
		u0, a0 := up.started.Load(), tun.accepted.Load()
		rs := f(url, arm, scen)
		emit(rs, summarize(rs, up.started.Load()-u0, tun.accepted.Load()-a0))
		time.Sleep(*upIdle + time.Second) // let pools drain between arms
	}

	type batonArm struct{ name, idle, replay string }
	arms := []batonArm{
		{"baton_idle4s_replayoff", "4s", "off"},           // championship configuration
		{"baton_idle90s_replayoff", "90s", "off"},         // previous shipped default
		{"baton_idle90s_stale_only", "90s", "stale_only"}, // previous default + opt-in replay
		{"baton_default", "default", "off"},               // the binary's own default
	}
	type live struct {
		arm batonArm
		url string
		cmd *exec.Cmd
	}
	var lives []live
	for i, a := range arms {
		port := 18900 + i
		cfgPath := filepath.Join(*out, a.name+".yaml")
		if err := writeCfg(cfgPath, *profiles, tl.Addr().String(), a.idle, a.replay, port); err != nil {
			panic(err)
		}
		cmd, err := startBaton(*batonBin, cfgPath, filepath.Join(*out, a.name+".log"), port)
		if err != nil {
			panic(err)
		}
		lives = append(lives, live{a, fmt.Sprintf("http://127.0.0.1:%d/v1/chat/completions", port), cmd})
	}
	defer func() {
		for _, l := range lives {
			l.cmd.Process.Signal(os.Interrupt)
			l.cmd.Wait()
		}
	}()

	targets := []struct{ arm, url string }{{"direct", direct}}
	for _, l := range lives {
		targets = append(targets, struct{ arm, url string }{l.arm.name, l.url})
	}

	// S1: control, steady closed loop, no faults.
	for _, t := range targets {
		run(t.arm, t.url, "S1_steady", func(url, arm, scen string) []rec {
			return closedLoop(url, arm, scen, *conc, 6*time.Second, nil)
		})
	}
	// S2: tunnel channel reset: every live tunnelled connection is closed at
	// t=3s, and new channel opens fail for the next 1.5s.
	for _, t := range targets {
		run(t.arm, t.url, "S2_channel_reset", func(url, arm, scen string) []rec {
			return closedLoop(url, arm, scen, *conc, 6*time.Second, func() {
				time.Sleep(3 * time.Second)
				tun.dropNew.Store(true)
				tun.resetAll()
				time.Sleep(1500 * time.Millisecond)
				tun.dropNew.Store(false)
			})
		})
	}
	// S3: keep-alive close race: bursts separated by about the upstream
	// idle timeout.
	for _, t := range targets {
		run(t.arm, t.url, "S3_keepalive_race", func(url, arm, scen string) []rec {
			return bursty(url, arm, scen, *conc, *bursts, *upIdle, 150*time.Millisecond, 7)
		})
	}
}
