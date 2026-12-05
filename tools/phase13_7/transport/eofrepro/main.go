// Command eofrepro runs deterministic transport fault fixtures (Phase 13.7
// hypotheses A-O) against Baton's shared backend transport and prints one
// JSON line per scenario. It uses only APIs present in the Phase 13.6
// baseline, so the same program measures before and after a transport fix.
//
// Every fixture is a raw TCP server with a trusted counter of complete
// requests it received; client-visible failures, physical attempts and
// upstream-received requests are reported separately.
package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/protocol"
)

const okBody = `{"id":"x","object":"chat.completion","model":"m","choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":"ok"}}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`

type server struct {
	ln       net.Listener
	received atomic.Int64 // complete requests read off the wire
	served   atomic.Int64 // responses fully written
	corrupt  atomic.Int64 // body hash mismatches
	conns    atomic.Int64
	mu       sync.Mutex
	open     []net.Conn
	handle   func(s *server, c net.Conn, br *bufio.Reader, n int, req *http.Request, body []byte) bool
}

func newServer(h func(s *server, c net.Conn, br *bufio.Reader, n int, req *http.Request, body []byte) bool) *server {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	s := &server{ln: ln, handle: h}
	go s.accept()
	return s
}

func (s *server) url() string { return "http://" + s.ln.Addr().String() }

func (s *server) accept() {
	for {
		c, err := s.ln.Accept()
		if err != nil {
			return
		}
		s.conns.Add(1)
		s.mu.Lock()
		s.open = append(s.open, c)
		s.mu.Unlock()
		go s.serve(c)
	}
}

// serve reads requests off one connection; n counts requests on this conn.
func (s *server) serve(c net.Conn) {
	defer c.Close()
	br := bufio.NewReader(c)
	for n := 1; ; n++ {
		req, err := http.ReadRequest(br)
		if err != nil {
			return
		}
		body, err := io.ReadAll(req.Body)
		if err != nil {
			return
		}
		s.received.Add(1)
		if want := req.Header.Get("X-Body-Sha"); want != "" {
			sum := sha256.Sum256(body)
			if hex.EncodeToString(sum[:]) != want {
				s.corrupt.Add(1)
			}
		}
		if !s.handle(s, c, br, n, req, body) {
			return
		}
	}
}

func (s *server) close() {
	s.ln.Close()
	s.mu.Lock()
	for _, c := range s.open {
		c.Close()
	}
	s.mu.Unlock()
}

func writeOK(s *server, c net.Conn) bool {
	_, err := fmt.Fprintf(c, "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: %d\r\n\r\n%s", len(okBody), okBody)
	if err == nil {
		s.served.Add(1)
	}
	return err == nil
}

func normal(s *server, c net.Conn, _ *bufio.Reader, _ int, _ *http.Request, _ []byte) bool {
	return writeOK(s, c)
}

type result struct {
	Scenario      string         `json:"scenario"`
	Reps          int            `json:"reps"`
	ClientOK      int            `json:"client_ok"`
	ClientErrors  int            `json:"client_errors"`
	Physical      int64          `json:"physical_attempts"`
	Received      int64          `json:"upstream_received"`
	Served        int64          `json:"upstream_served"`
	Corrupt       int64          `json:"body_corruption"`
	Conns         int64          `json:"upstream_connections"`
	ErrorKinds    map[string]int `json:"error_kinds"`
	Note          string         `json:"note"`
	DuplicateExec int64          `json:"duplicate_executions"`
}

func newTransport(retries int) *backend.Transport {
	return backend.NewTransport(backend.TransportOptions{Timeout: 5 * time.Second, Retries: retries, RetryBackoff: 50 * time.Millisecond})
}

func post(tr *backend.Transport, ctx context.Context, url string, body []byte) error {
	h := http.Header{}
	sum := sha256.Sum256(body)
	h.Set("X-Body-Sha", hex.EncodeToString(sum[:]))
	resp, err := tr.Post(ctx, url+"/v1/chat/completions", h, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, err = io.ReadAll(resp.Body)
	return err
}

var addrRe = regexp.MustCompile(`127\.0\.0\.1:[0-9]+`)

func kind(err error) string {
	b, _ := json.Marshal(err)
	msg := addrRe.ReplaceAllString(err.Error(), "[upstream]")
	var be *backend.Error
	if errors.As(err, &be) {
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		d, _ := m["dispatch"].(string)
		return fmt.Sprintf("%s|retryable=%v|dispatch=%s|%s", be.Code, be.Retryable, d, msg)
	}
	return msg
}

type scenario struct {
	name    string
	reps    int
	retries int
	note    string
	run     func(r *result, retries int)
}

func body(i int) []byte {
	return []byte(fmt.Sprintf(`{"model":"m","messages":[{"role":"user","content":"request %d %s"}]}`, i, strings.Repeat("x", 64+i%512)))
}

func count(r *result, err error) {
	if err == nil {
		r.ClientOK++
		return
	}
	r.ClientErrors++
	r.ErrorKinds[kind(err)]++
}

// twoRequests sends a warm-up request and then a second request on the
// reused connection; the fixture decides what happens to the second.
func twoRequests(h func(s *server, c net.Conn, br *bufio.Reader, n int, req *http.Request, body []byte) bool, wait time.Duration) func(r *result, retries int) {
	return func(r *result, retries int) {
		s := newServer(h)
		defer s.close()
		tr := newTransport(retries)
		var ac backend.AttemptCounter
		ctx := backend.WithRequest(context.Background(), "t", &ac)
		if err := post(tr, ctx, s.url(), body(r.Reps)); err != nil {
			r.ErrorKinds["warmup:"+kind(err)]++
		}
		time.Sleep(wait)
		var ac2 backend.AttemptCounter
		ctx2 := backend.WithRequest(context.Background(), "t", &ac2)
		count(r, post(tr, ctx2, s.url(), body(r.Reps+1)))
		r.Physical += int64(ac.Load() + ac2.Load())
		r.Received += s.received.Load()
		r.Served += s.served.Load()
		r.Corrupt += s.corrupt.Load()
		r.Conns += s.conns.Load()
	}
}

func main() {
	out := flag.String("out", "", "JSONL output path (stdout when empty)")
	scale := flag.Int("scale", 1, "repetition multiplier")
	only := flag.String("only", "", "comma-separated scenario prefixes")
	flag.Parse()
	var w io.Writer = os.Stdout
	if *out != "" {
		f, err := os.Create(*out)
		if err != nil {
			panic(err)
		}
		defer f.Close()
		w = f
	}

	// A: the upstream reads the second request on the reused connection and
	// closes without answering: the keep-alive close crossing the request.
	staleRace := func(s *server, c net.Conn, br *bufio.Reader, n int, req *http.Request, b []byte) bool {
		if n == 2 && c.RemoteAddr() != nil {
			s.received.Add(-1) // the close raced the request: never processed
			return false
		}
		return writeOK(s, c)
	}
	scenarios := []scenario{
		{name: "A_stale_keepalive_race_retries0", reps: 1000, retries: 0,
			note: "reused conn; upstream closes as the request arrives; nothing processed (13.6 default config)",
			run:  twoRequests(staleRace, time.Millisecond)},
		{name: "A_stale_keepalive_race_retries2", reps: 300, retries: 2,
			note: "same race with max_retries=2",
			run:  twoRequests(staleRace, time.Millisecond)},
		{name: "A_idle_close_detected", reps: 300, retries: 0,
			note: "upstream closes idle conn 20ms after response; client sends after 80ms (FIN already seen)",
			run: twoRequests(func(s *server, c net.Conn, br *bufio.Reader, n int, req *http.Request, b []byte) bool {
				ok := writeOK(s, c)
				go func() { time.Sleep(20 * time.Millisecond); c.Close() }()
				return ok
			}, 80*time.Millisecond)},
		{name: "B_fresh_accept_then_close", reps: 300, retries: 0,
			note: "fresh conn closed before the request is read (ssh channel-open failure shape)",
			run: func(r *result, retries int) {
				ln, _ := net.Listen("tcp", "127.0.0.1:0")
				defer ln.Close()
				go func() {
					for {
						c, err := ln.Accept()
						if err != nil {
							return
						}
						c.(*net.TCPConn).SetLinger(0)
						c.Close()
					}
				}()
				tr := newTransport(retries)
				var ac backend.AttemptCounter
				count(r, post(tr, backend.WithRequest(context.Background(), "t", &ac), "http://"+ln.Addr().String(), body(r.Reps)))
				r.Physical += int64(ac.Load())
			}},
		{name: "C_partial_body_then_reset", reps: 300, retries: 1,
			note: "upstream reads headers and 16 body bytes, then resets",
			run: func(r *result, retries int) {
				ln, _ := net.Listen("tcp", "127.0.0.1:0")
				defer ln.Close()
				var got atomic.Int64
				go func() {
					for {
						c, err := ln.Accept()
						if err != nil {
							return
						}
						go func(c net.Conn) {
							br := bufio.NewReader(c)
							req, err := http.ReadRequest(br)
							if err == nil {
								buf := make([]byte, 16)
								io.ReadFull(req.Body, buf)
							}
							c.(*net.TCPConn).SetLinger(0)
							c.Close()
						}(c)
					}
				}()
				tr := newTransport(retries)
				var ac backend.AttemptCounter
				big := []byte(`{"model":"m","messages":[{"role":"user","content":"` + strings.Repeat("y", 4<<20) + `"}]}`)
				count(r, post(tr, backend.WithRequest(context.Background(), "t", &ac), "http://"+ln.Addr().String(), big))
				r.Physical += int64(ac.Load())
				r.Received += got.Load()
			}},
		{name: "D_fresh_full_request_then_close", reps: 300, retries: 2,
			note: "fresh conn; upstream reads the whole request then closes before headers (it may have started work)",
			run: func(r *result, retries int) {
				s := newServer(func(s *server, c net.Conn, br *bufio.Reader, n int, req *http.Request, b []byte) bool { return false })
				defer s.close()
				tr := newTransport(retries)
				var ac backend.AttemptCounter
				count(r, post(tr, backend.WithRequest(context.Background(), "t", &ac), s.url(), body(r.Reps)))
				r.Physical += int64(ac.Load())
				r.Received += s.received.Load()
				r.DuplicateExec += max64(0, s.received.Load()-1)
			}},
		{name: "D_reused_close_after_1500ms", reps: 30, retries: 2,
			note: "reused conn; upstream reads the request, works 1.5s, then closes (crash while generating)",
			run: func(r *result, retries int) {
				twoRequests(func(s *server, c net.Conn, br *bufio.Reader, n int, req *http.Request, b []byte) bool {
					if n == 2 {
						time.Sleep(1500 * time.Millisecond)
						return false
					}
					return writeOK(s, c)
				}, time.Millisecond)(r, retries)
				r.DuplicateExec = max64(0, r.Received-2*int64(r.Reps+1))
			}},
		{name: "E_headers_then_close", reps: 300, retries: 2,
			note: "upstream sends headers and half the body, then closes",
			run: twoRequests(func(s *server, c net.Conn, br *bufio.Reader, n int, req *http.Request, b []byte) bool {
				if n == 2 {
					fmt.Fprintf(c, "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: %d\r\n\r\n%s", len(okBody), okBody[:len(okBody)/2])
					return false
				}
				return writeOK(s, c)
			}, time.Millisecond)},
		{name: "F_sse_cut_midstream", reps: 300, retries: 2,
			note: "streaming: one SSE event, then the upstream closes",
			run: func(r *result, retries int) {
				s := newServer(func(s *server, c net.Conn, br *bufio.Reader, n int, req *http.Request, b []byte) bool {
					ev := `data: {"choices":[{"index":0,"delta":{"content":"he"}}]}` + "\n\n"
					fmt.Fprintf(c, "HTTP/1.1 200 OK\r\nContent-Type: text/event-stream\r\nTransfer-Encoding: chunked\r\n\r\n%x\r\n%s\r\n", len(ev), ev)
					return false
				})
				defer s.close()
				tr := newTransport(retries)
				b, _ := backend.NewOpenAIBackend(backend.OpenAIOptions{Name: "f", BaseURL: s.url(), Timeout: 5 * time.Second, Model: "m",
					Caps: backend.Capabilities{NativeToolParsing: true}, Transport: tr})
				var ac backend.AttemptCounter
				var content strings.Builder
				_, _, err := b.ChatStream(backend.WithRequest(context.Background(), "t", &ac),
					&protocol.Request{Model: "m", Stream: true, Messages: []protocol.Message{{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "hi"}}}}},
					func(ev protocol.StreamEvent) error { content.WriteString(ev.Content); return nil })
				count(r, err)
				if content.String() != "he" {
					r.ErrorKinds["concatenated_or_lost:"+content.String()]++
				}
				r.Physical += int64(ac.Load())
				r.Received += s.received.Load()
			}},
		{name: "H_deadline_cancellation", reps: 100, retries: 2,
			note: "client deadline 50ms; upstream takes 300ms",
			run: func(r *result, retries int) {
				s := newServer(func(s *server, c net.Conn, br *bufio.Reader, n int, req *http.Request, b []byte) bool {
					time.Sleep(300 * time.Millisecond)
					return writeOK(s, c)
				})
				defer s.close()
				tr := newTransport(retries)
				var ac backend.AttemptCounter
				ctx, cancel := context.WithTimeout(backend.WithRequest(context.Background(), "t", &ac), 50*time.Millisecond)
				count(r, post(tr, ctx, s.url(), body(r.Reps)))
				cancel()
				r.Physical += int64(ac.Load())
				r.Received += s.received.Load()
			}},
		{name: "I_backend_restart", reps: 100, retries: 2,
			note: "upstream stops (listener and conns closed) after request 1; restarts 30ms later on the same port",
			run: func(r *result, retries int) {
				s := newServer(normal)
				addr := s.ln.Addr().String()
				tr := newTransport(retries)
				var ac backend.AttemptCounter
				ctx := backend.WithRequest(context.Background(), "t", &ac)
				count(r, post(tr, ctx, s.url(), body(1)))
				r.ClientOK-- // warm-up not counted
				s.close()
				var s2 *server
				done := make(chan struct{})
				go func() {
					time.Sleep(30 * time.Millisecond)
					for i := 0; i < 50; i++ {
						ln, err := net.Listen("tcp", addr)
						if err == nil {
							s2 = &server{ln: ln, handle: normal}
							go s2.accept()
							break
						}
						time.Sleep(10 * time.Millisecond)
					}
					close(done)
				}()
				time.Sleep(5 * time.Millisecond)
				count(r, post(tr, ctx, "http://"+addr, body(2)))
				<-done
				if s2 != nil {
					r.Received += s2.received.Load()
					s2.close()
				}
				r.Physical += int64(ac.Load())
			}},
		{name: "J_protocol_mismatch", reps: 100, retries: 2,
			note: "upstream answers with a non-HTTP banner",
			run: func(r *result, retries int) {
				s := newServer(func(s *server, c net.Conn, br *bufio.Reader, n int, req *http.Request, b []byte) bool {
					io.WriteString(c, "SSH-2.0-OpenSSH_9.6\r\n")
					return false
				})
				defer s.close()
				tr := newTransport(retries)
				var ac backend.AttemptCounter
				count(r, post(tr, backend.WithRequest(context.Background(), "t", &ac), s.url(), body(r.Reps)))
				r.Physical += int64(ac.Load())
				r.Received += s.received.Load()
			}},
		{name: "K_pool_64_concurrent", reps: 20, retries: 0,
			note: "64 concurrent requests, 20ms upstream latency, 3 waves on one transport",
			run: func(r *result, retries int) {
				s := newServer(func(s *server, c net.Conn, br *bufio.Reader, n int, req *http.Request, b []byte) bool {
					time.Sleep(20 * time.Millisecond)
					return writeOK(s, c)
				})
				defer s.close()
				tr := newTransport(retries)
				var mu sync.Mutex
				for wave := 0; wave < 3; wave++ {
					var wg sync.WaitGroup
					for i := 0; i < 64; i++ {
						wg.Add(1)
						go func(i int) {
							defer wg.Done()
							var ac backend.AttemptCounter
							err := post(tr, backend.WithRequest(context.Background(), "t", &ac), s.url(), body(i))
							mu.Lock()
							count(r, err)
							r.Physical += int64(ac.Load())
							mu.Unlock()
						}(i)
					}
					wg.Wait()
				}
				r.Received += s.received.Load()
				r.Corrupt += s.corrupt.Load()
				r.Conns += s.conns.Load()
			}},
		{name: "M_shared_health_and_metrics", reps: 50, retries: 0,
			note: "Health and ScrapeMetrics run concurrently with inference on the shared transport",
			run: func(r *result, retries int) {
				s := newServer(func(s *server, c net.Conn, br *bufio.Reader, n int, req *http.Request, b []byte) bool {
					if req.Method == http.MethodGet {
						s.received.Add(-1)
						m := "vllm:num_requests_running 0\n"
						fmt.Fprintf(c, "HTTP/1.1 200 OK\r\nContent-Length: %d\r\n\r\n%s", len(m), m)
						return true
					}
					return writeOK(s, c)
				})
				defer s.close()
				tr := newTransport(retries)
				b, _ := backend.NewOpenAIBackend(backend.OpenAIOptions{Name: "m", BaseURL: s.url(), Timeout: 5 * time.Second, Model: "m",
					Caps: backend.Capabilities{NativeToolParsing: true}, Transport: tr})
				var wg sync.WaitGroup
				var mu sync.Mutex
				for i := 0; i < 20; i++ {
					wg.Add(2)
					go func() {
						defer wg.Done()
						_ = b.Health(context.Background())
						_, _ = b.ScrapeMetrics(context.Background(), "/metrics")
					}()
					go func(i int) {
						defer wg.Done()
						var ac backend.AttemptCounter
						err := post(tr, backend.WithRequest(context.Background(), "t", &ac), s.url(), body(i))
						mu.Lock()
						count(r, err)
						r.Physical += int64(ac.Load())
						mu.Unlock()
					}(i)
				}
				wg.Wait()
				r.Received += s.received.Load()
			}},
	}
	for _, sc := range scenarios {
		if *only != "" {
			match := false
			for _, p := range strings.Split(*only, ",") {
				if strings.HasPrefix(sc.name, p) {
					match = true
				}
			}
			if !match {
				continue
			}
		}
		r := &result{Scenario: sc.name, Note: sc.note, ErrorKinds: map[string]int{}}
		n := sc.reps * *scale
		for i := 0; i < n; i++ {
			sc.run(r, sc.retries)
			r.Reps++
		}
		keys := make([]string, 0, len(r.ErrorKinds))
		for k := range r.ErrorKinds {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b, _ := json.Marshal(r)
		fmt.Fprintln(w, string(b))
	}
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
