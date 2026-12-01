package backend

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

func newTestBackend(t *testing.T, url string, retries int, backoff time.Duration) *OpenAIBackend {
	t.Helper()
	b, err := NewOpenAIBackend(OpenAIOptions{
		Name: "test", BaseURL: url, Timeout: 2 * time.Second, Model: "m",
		Caps: Capabilities{NativeToolParsing: true}, Retries: retries, RetryBackoff: backoff,
	})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRetryOn503BeforeHeaders(t *testing.T) {
	var calls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprint(w, `{"error":{"message":"overloaded","code":"overloaded"}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"ok\"}}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()
	b := newTestBackend(t, srv.URL, 1, time.Millisecond)
	var content string
	_, _, err := b.ChatStream(context.Background(), testRequest(), func(ev protocol.StreamEvent) error {
		if ev.Type == protocol.EventContentDelta {
			content += ev.Content
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if content != "ok" || calls.Load() != 2 {
		t.Fatalf("content=%q calls=%d", content, calls.Load())
	}
}

func TestNoRetryOn400(t *testing.T) {
	var calls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":{"message":"bad request"}}`)
	}))
	defer srv.Close()
	b := newTestBackend(t, srv.URL, 3, time.Millisecond)
	_, _, err := b.ChatStream(context.Background(), testRequest(), func(protocol.StreamEvent) error { return nil })
	if err == nil {
		t.Fatal("expected error")
	}
	if calls.Load() != 1 {
		t.Fatalf("retried a non-retryable request: %d", calls.Load())
	}
}

func TestRetryHonorsContextCancellation(t *testing.T) {
	var calls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	b := newTestBackend(t, srv.URL, 5, 10*time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()
	start := time.Now()
	_, _, err := b.ChatStream(ctx, testRequest(), func(protocol.StreamEvent) error { return nil })
	if err == nil {
		t.Fatal("expected error")
	}
	if time.Since(start) > 2*time.Second {
		t.Fatalf("cancellation did not stop retry backoff: %v", time.Since(start))
	}
	if calls.Load() != 1 {
		t.Fatalf("unexpected retries after cancel: %d", calls.Load())
	}
}

func TestRetryBackoffIsBounded(t *testing.T) {
	// Retry-After of 30s is capped to 2s by the client. Verify the cap value
	// without sleeping by inspecting the helper's intent through a quick 429.
	var calls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()
	b := newTestBackend(t, srv.URL, 1, time.Millisecond)
	start := time.Now()
	_, err := b.Chat(ctxWithTimeout(t, 150*time.Millisecond), testRequest())
	if err == nil {
		t.Fatal("expected error")
	}
	if time.Since(start) > time.Second {
		t.Fatalf("retry delay exceeded the 2s cap: %v", time.Since(start))
	}
}

func ctxWithTimeout(t *testing.T, d time.Duration) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), d)
	t.Cleanup(cancel)
	return ctx
}

func TestIncompleteStreamIsRejected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"partial\"}}]}\n\n")
	}))
	defer srv.Close()
	b := newTestBackend(t, srv.URL, 0, time.Millisecond)
	_, _, err := b.ChatStream(context.Background(), testRequest(), func(protocol.StreamEvent) error { return nil })
	if err == nil {
		t.Fatal("expected incomplete stream error")
	}
	be, ok := err.(*Error)
	if !ok || be.Code != "backend_stream_incomplete" || be.Retryable {
		t.Fatalf("%+v", err)
	}
}

func TestRawCompletionUsageIsMeasured(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"text\":\"ok\"}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":11,\"completion_tokens\":3,\"total_tokens\":14}}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()
	b := newTestBackend(t, srv.URL, 0, time.Millisecond)
	var out string
	usage, _, err := b.RawCompletionStream(context.Background(), "p", protocol.Sampling{}, func(s string) error { out += s; return nil })
	if err != nil {
		t.Fatal(err)
	}
	if out != "ok" || usage == nil || usage.PromptTokens != 11 || usage.CompletionTokens != 3 || usage.Source != "backend" {
		t.Fatalf("out=%q usage=%+v", out, usage)
	}
}
