package backend

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

const p137OK = `{"id":"x","object":"chat.completion","model":"m","choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":"ok"}}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`

// p137Server is a raw HTTP/1.1 fixture. decide(n) is called for the n-th
// request on a connection after the full request was read; it returns what
// to do: "ok", "close" (drop without a response), or "sse".
type p137Server struct {
	ln        net.Listener
	processed atomic.Int64 // requests answered (or streamed)
	dropped   atomic.Int64 // requests read and dropped
	conns     atomic.Int64
}

func newP137Server(t *testing.T, decide func(n int) (string, time.Duration)) *p137Server {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &p137Server{ln: ln}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			s.conns.Add(1)
			go func(c net.Conn) {
				defer c.Close()
				br := bufio.NewReader(c)
				for n := 1; ; n++ {
					req, err := http.ReadRequest(br)
					if err != nil {
						return
					}
					io.Copy(io.Discard, req.Body)
					action, delay := decide(n)
					time.Sleep(delay)
					switch action {
					case "close":
						s.dropped.Add(1)
						return
					case "sse":
						s.processed.Add(1)
						ev := `data: {"choices":[{"index":0,"delta":{"content":"ok"}}]}` + "\n\n" + "data: [DONE]\n\n"
						fmt.Fprintf(c, "HTTP/1.1 200 OK\r\nContent-Type: text/event-stream\r\nContent-Length: %d\r\n\r\n%s", len(ev), ev)
					default:
						s.processed.Add(1)
						fmt.Fprintf(c, "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: %d\r\n\r\n%s", len(p137OK), p137OK)
					}
				}
			}(c)
		}
	}()
	t.Cleanup(func() { ln.Close() })
	return s
}

func (s *p137Server) url() string { return "http://" + s.ln.Addr().String() }

func p137Post(t *testing.T, tr *Transport, url string) (int, error) {
	t.Helper()
	var ac AttemptCounter
	resp, err := tr.Post(WithRequest(context.Background(), "t", &ac), url+"/v1/chat/completions", http.Header{}, []byte(`{"model":"m"}`))
	if err == nil {
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}
	return ac.Load(), err
}

// The Phase 13.6 failure: the upstream closes a reused keep-alive connection
// as the second request arrives. With max_retries=0 the request must be
// replayed once on a new connection and processed exactly once.
func TestP137StaleConnectionReplayedOnce(t *testing.T) {
	s := newP137Server(t, func(n int) (string, time.Duration) {
		if n == 2 {
			return "close", 0
		}
		return "ok", 0
	})
	var replays atomic.Int64
	var recs []AttemptRecord
	tr := NewTransport(TransportOptions{Timeout: 5 * time.Second, StaleReplays: 1, OnReplay: func() { replays.Add(1) },
		OnAttempt: func(r AttemptRecord) { recs = append(recs, r) }})
	if _, err := p137Post(t, tr, s.url()); err != nil {
		t.Fatal(err)
	}
	phys, err := p137Post(t, tr, s.url())
	if err != nil {
		t.Fatalf("stale race not recovered: %v", err)
	}
	if phys != 2 || replays.Load() != 1 || s.processed.Load() != 2 || s.dropped.Load() != 1 {
		t.Fatalf("phys=%d replays=%d processed=%d dropped=%d", phys, replays.Load(), s.processed.Load(), s.dropped.Load())
	}
	if len(recs) != 3 || !recs[1].Reused || !recs[1].Stale || recs[1].Dispatch != DispatchUnknown || !recs[2].Replay || recs[2].Reused {
		t.Fatalf("trace records %+v", recs)
	}
}

func TestP137StreamingStaleReplayNoConcatenation(t *testing.T) {
	s := newP137Server(t, func(n int) (string, time.Duration) {
		if n == 2 {
			return "close", 0
		}
		return "sse", 0
	})
	tr := NewTransport(TransportOptions{Timeout: 5 * time.Second, StaleReplays: 1})
	b, err := NewOpenAIBackend(OpenAIOptions{Name: "s", BaseURL: s.url(), Timeout: 5 * time.Second, Model: "m",
		Caps: Capabilities{NativeToolParsing: true}, Transport: tr})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		var content string
		var ac AttemptCounter
		_, _, err := b.ChatStream(WithRequest(context.Background(), "t", &ac), testRequest(), func(ev protocol.StreamEvent) error {
			content += ev.Content
			return nil
		})
		if err != nil || content != "ok" {
			t.Fatalf("i=%d content=%q err=%v", i, content, err)
		}
	}
}

// A fresh connection that closes after the full request was written may have
// started inference: it must not be repeated, even with max_retries > 0.
func TestP137UnknownDispatchNotRetried(t *testing.T) {
	s := newP137Server(t, func(n int) (string, time.Duration) { return "close", 0 })
	tr := NewTransport(TransportOptions{Timeout: 5 * time.Second, Retries: 3, RetryBackoff: time.Millisecond})
	phys, err := p137Post(t, tr, s.url())
	var be *Error
	if !errors.As(err, &be) || be.Dispatch != DispatchUnknown || be.Retryable || be.Stale {
		t.Fatalf("err=%v", err)
	}
	if phys != 1 || s.dropped.Load() != 1 {
		t.Fatalf("duplicate dispatch: phys=%d dropped=%d", phys, s.dropped.Load())
	}
}

// Opt-in restores the old availability-first behaviour, still bounded.
func TestP137RetryUnknownDispatchOptIn(t *testing.T) {
	s := newP137Server(t, func(n int) (string, time.Duration) { return "close", 0 })
	tr := NewTransport(TransportOptions{Timeout: 5 * time.Second, Retries: 2, RetryBackoff: time.Millisecond, RetryUnknownDispatch: true})
	phys, _ := p137Post(t, tr, s.url())
	if phys != 3 {
		t.Fatalf("phys=%d want 3", phys)
	}
}

// A close long after the write is not the keep-alive race: the upstream may
// have been generating. No replay.
func TestP137LateCloseOnReusedConnNotReplayed(t *testing.T) {
	s := newP137Server(t, func(n int) (string, time.Duration) {
		if n == 2 {
			return "close", 300 * time.Millisecond
		}
		return "ok", 0
	})
	tr := NewTransport(TransportOptions{Timeout: 5 * time.Second, StaleReplays: 1, StaleWindow: 100 * time.Millisecond})
	p137Post(t, tr, s.url())
	phys, err := p137Post(t, tr, s.url())
	var be *Error
	if !errors.As(err, &be) || be.Stale || phys != 1 {
		t.Fatalf("phys=%d err=%v", phys, err)
	}
}

// Replays share one bounded budget: every request on a reused connection is
// dropped, so the transport gives up after 1+max(retries, stale) attempts.
func TestP137ReplayBudgetBoundedAndShared(t *testing.T) {
	for _, tc := range []struct{ retries, stale, want int }{{0, 0, 1}, {0, -1, 1}, {0, 1, 2}, {0, 2, 3}, {2, 1, 3}, {2, 0, 1}} {
		s := newP137Server(t, func(n int) (string, time.Duration) {
			if n >= 2 {
				return "close", 0
			}
			return "ok", 0
		})
		tr := NewTransport(TransportOptions{Timeout: 5 * time.Second, Retries: tc.retries, StaleReplays: tc.stale, RetryBackoff: time.Millisecond, MaxIdleConnsPerHost: 8})
		// Warm several idle connections so every replay can land on a reused one.
		done := make(chan struct{})
		for i := 0; i < 4; i++ {
			go func() { p137Post(t, tr, s.url()); done <- struct{}{} }()
		}
		for i := 0; i < 4; i++ {
			<-done
		}
		phys, _ := p137Post(t, tr, s.url())
		if phys > tc.want || phys < 1 {
			t.Fatalf("retries=%d stale=%d phys=%d want<=%d", tc.retries, tc.stale, phys, tc.want)
		}
	}
}

func TestP137DialFailureIsNotDispatched(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := ln.Addr().String()
	ln.Close()
	tr := NewTransport(TransportOptions{Timeout: time.Second})
	_, err := p137Post(t, tr, "http://"+addr)
	var be *Error
	if !errors.As(err, &be) || be.Dispatch != DispatchNotSent || !be.Retryable {
		t.Fatalf("err=%v", err)
	}
}
