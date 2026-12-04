// Package faultkit is the network fault matrix: a fault-injecting
// OpenAI-compatible upstream, auxiliary broken endpoints, a preregistered
// expectation table and a runner that drives a Baton gateway (in-process or
// the release binary) through every case over real TCP.
//
// A request selects its fault with a marker in the message text:
// FAULT:<mode>:<id>. The upstream counts physical requests per id, so the
// runner can check how many upstream attempts one client request caused.
package faultkit

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Secret is the upstream API key the gateway under test is configured with.
// ClientToken is the client bearer token. Neither may ever appear in a
// client-visible response.
const (
	Secret      = "sk-faultkit-UPSTREAM-SECRET-7f3a9c"
	ClientToken = "faultkit-client-token-91be44d0"
)

var marker = regexp.MustCompile(`FAULT:([a-z0-9_]+):([A-Za-z0-9-]+)`)

// Upstream is a fault-injecting OpenAI-compatible server on a real TCP port.
type Upstream struct {
	Addr string

	mu       sync.Mutex
	srv      *http.Server
	hits     map[string]int
	canceled map[string]int
	active   atomic.Int64
	peak     atomic.Int64
	seen     chan string
}

// StartUpstream listens on addr ("127.0.0.1:0" for any port).
func StartUpstream(addr string) (*Upstream, error) {
	u := &Upstream{hits: map[string]int{}, canceled: map[string]int{}, seen: make(chan string, 1024)}
	return u, u.start(addr)
}

func (u *Upstream) start(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	u.Addr = ln.Addr().String()
	// A short idle timeout makes the upstream close idle keep-alive
	// connections, like uvicorn's 5s default but fast enough to test.
	srv := &http.Server{Handler: http.HandlerFunc(u.serve), IdleTimeout: 150 * time.Millisecond, ReadHeaderTimeout: 5 * time.Second}
	u.mu.Lock()
	u.srv = srv
	u.mu.Unlock()
	go srv.Serve(ln)
	return nil
}

// URL is the base URL a gateway backend should use.
func (u *Upstream) URL() string { return "http://" + u.Addr }

// Stop closes the listener and every connection (an upstream crash).
func (u *Upstream) Stop() {
	u.mu.Lock()
	srv := u.srv
	u.mu.Unlock()
	if srv != nil {
		srv.Close()
	}
}

// Restart brings the upstream back on the same address.
func (u *Upstream) Restart() error {
	var err error
	for i := 0; i < 50; i++ {
		if err = u.start(u.Addr); err == nil {
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	return err
}

func (u *Upstream) Hits(id string) int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.hits[id]
}

func (u *Upstream) Canceled(id string) int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.canceled[id]
}

// Peak returns and resets the peak number of concurrently active requests.
func (u *Upstream) Peak() int64 { return u.peak.Swap(u.active.Load()) }

// Active is the number of requests the upstream is currently serving.
func (u *Upstream) Active() int64 { return u.active.Load() }

// WaitSeen blocks until a request with id reaches the upstream.
func (u *Upstream) WaitSeen(id string, d time.Duration) bool {
	deadline := time.After(d)
	for {
		if u.Hits(id) > 0 {
			return true
		}
		select {
		case <-deadline:
			return false
		case <-time.After(5 * time.Millisecond):
		}
	}
}

func (u *Upstream) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"object":"list","data":[{"id":"m","object":"model"}]}`)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return
	}
	n := u.active.Add(1)
	for {
		p := u.peak.Load()
		if n <= p || u.peak.CompareAndSwap(p, n) {
			break
		}
	}
	defer u.active.Add(-1)
	mode, id := "ok", ""
	if m := marker.FindSubmatch(body); m != nil {
		mode, id = string(m[1]), string(m[2])
	}
	u.mu.Lock()
	u.hits[id]++
	u.mu.Unlock()
	stream := strings.Contains(string(body), `"stream":true`)
	ctx := r.Context()
	wait := func(d time.Duration) bool { // false: client went away
		select {
		case <-ctx.Done():
			u.mu.Lock()
			u.canceled[id]++
			u.mu.Unlock()
			return false
		case <-time.After(d):
			return true
		}
	}
	auth := r.Header.Get("Authorization")
	switch mode {
	case "ok":
	case "slow":
		if !wait(400 * time.Millisecond) {
			return
		}
	case "slow1s":
		if !wait(time.Second) {
			return
		}
	case "hang":
		wait(60 * time.Second)
		return
	case "s429":
		w.Header().Set("Retry-After", "2")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(429)
		io.WriteString(w, `{"error":{"message":"rate limited","code":"rate_limit_exceeded"}}`)
		return
	case "s503":
		// A careless upstream that echoes the credential it received, both
		// in header form and bare.
		key := strings.TrimPrefix(auth, "Bearer ")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(503)
		fmt.Fprintf(w, `{"error":{"message":"overloaded; got authorization: %s; key %s; from %s"}}`, auth, key, r.Host)
		return
	case "malformed":
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"x","choices":[{"message":{"content":"half`+"\x00"+`"}}`)
		return
	case "truncated":
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Length", "400")
		w.WriteHeader(200)
		io.WriteString(w, `{"id":"x","object":"chat.completion","choices":[{"index":0,`)
		w.(http.Flusher).Flush()
		panic(http.ErrAbortHandler)
	case "eof_after_receipt":
		panic(http.ErrAbortHandler)
	case "exec_disconnect":
		if !wait(300 * time.Millisecond) {
			return
		}
		panic(http.ErrAbortHandler)
	case "stall":
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		io.WriteString(w, `{"id":"x","object":"chat.completion","choices":[{"index":0,`)
		w.(http.Flusher).Flush()
		wait(60 * time.Second)
		return
	case "partial_stream", "stall_stream", "bad_chunk", "big_stream":
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		fl := w.(http.Flusher)
		switch mode {
		case "partial_stream":
			io.WriteString(w, chunk("par", "")+"\n\n")
			fl.Flush()
			panic(http.ErrAbortHandler)
		case "stall_stream":
			io.WriteString(w, chunk("sta", "")+"\n\n")
			fl.Flush()
			wait(60 * time.Second)
			return
		case "bad_chunk":
			io.WriteString(w, chunk("ok", "")+"\n\ndata: {\"choices\":[{\"delta\":\n\n")
			fl.Flush()
			io.WriteString(w, chunk("", "stop")+"\n\ndata: [DONE]\n\n")
			return
		case "big_stream":
			piece := strings.Repeat("y", 1024)
			bw := bufio.NewWriter(w)
			for i := 0; i < 256; i++ {
				bw.WriteString(chunk(piece, "") + "\n\n")
				if i%16 == 0 {
					bw.Flush()
					fl.Flush()
				}
			}
			bw.WriteString(chunk("", "stop") + "\n\ndata: [DONE]\n\n")
			bw.Flush()
			return
		}
	default:
		http.Error(w, "unknown fault mode", 400)
		return
	}
	if stream {
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, chunk("ok", "")+"\n\n"+chunk("", "stop")+"\n\ndata: [DONE]\n\n")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	io.WriteString(w, `{"id":"chatcmpl-f","object":"chat.completion","created":1,"model":"m","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":1,"total_tokens":4}}`)
}

func chunk(content, finish string) string {
	f := "null"
	if finish != "" {
		f = `"` + finish + `"`
	}
	return fmt.Sprintf(`data: {"id":"chatcmpl-f","object":"chat.completion.chunk","created":1,"model":"m","choices":[{"index":0,"delta":{"content":%q},"finish_reason":%s}]}`, content, f)
}

// EOFListener accepts connections and closes them at once, before reading
// anything: the upstream dies between accept and dispatch.
type EOFListener struct {
	ln      net.Listener
	accepts atomic.Int64
}

func StartEOFListener() (*EOFListener, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	e := &EOFListener{ln: ln}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			e.accepts.Add(1)
			if tc, ok := c.(*net.TCPConn); ok {
				tc.SetLinger(0) // RST, not FIN
			}
			c.Close()
		}
	}()
	return e, nil
}

func (e *EOFListener) URL() string    { return "http://" + e.ln.Addr().String() }
func (e *EOFListener) Accepts() int64 { return e.accepts.Load() }
func (e *EOFListener) Close()         { e.ln.Close() }

// RefusedURL returns a URL on a local port nothing listens on.
func RefusedURL() (string, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	addr := ln.Addr().String()
	ln.Close()
	return "http://" + addr, nil
}

// DNSFailURL is a name that can never resolve (RFC 6761 .invalid).
const DNSFailURL = "http://baton-faultkit.invalid:8000"

