package gateway

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

// attemptGateway wires a real OpenAIBackend + Transport (like main.go) to an
// upstream that always answers 503, with both transport retries and gateway
// regeneration enabled.
func attemptGateway(t *testing.T, retries, regen int) (http.Handler, *atomic.Int64) {
	var hits atomic.Int64
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.Error(w, `{"error":{"message":"busy","code":"overloaded"}}`, http.StatusServiceUnavailable)
	}))
	t.Cleanup(up.Close)
	cfg := controlplane.Default()
	cfg.Model.ID = "m"
	cfg.Model.Execution = "native"
	cfg.Auth.Required = false
	cfg.Sessions.Enabled = false
	cfg.Security.RateLimitRPS = 0
	cfg.Backend.Model = "m"
	cfg.Backend.MaxRetries = retries
	cfg.Reliability.Regeneration = controlplane.RegenerationConfig{Enabled: regen > 0, MaxAttempts: regen}
	prof := &model.Profile{ID: "m", Family: "qwen2.5", BackendModel: "m", ContextLimit: 32768}
	tr := backend.NewTransport(backend.TransportOptions{Timeout: 5 * time.Second, Retries: retries, RetryBackoff: time.Millisecond})
	b, err := backend.NewOpenAIBackend(backend.OpenAIOptions{Name: "vllm", BaseURL: up.URL, Model: "m", ModelOverride: "m",
		Timeout: 5 * time.Second, Transport: tr, Caps: backend.Capabilities{NativeToolParsing: true, Usage: true}})
	if err != nil {
		t.Fatal(err)
	}
	g, err := New(Options{Config: cfg, Profile: prof, Backend: b, Metrics: telemetry.NewMetrics()})
	if err != nil {
		t.Fatal(err)
	}
	return g.Routes(), &hits
}

func TestTransportFailureIsNotRetriedByTwoLayers(t *testing.T) {
	for _, stream := range []bool{false, true} {
		h, hits := attemptGateway(t, 2, 1)
		body := `{"model":"m","messages":[{"role":"user","content":"hi"}],"stream":` + strconv.FormatBool(stream) + `}`
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader([]byte(body))))
		if rec.Code == 200 {
			t.Fatal("expected failure")
		}
		// Transport budget: 1 + 2 retries. The gateway must not multiply it.
		if got := hits.Load(); got != 3 {
			t.Fatalf("stream=%v: %d physical upstream requests, want 3 (no nested retry)", stream, got)
		}
		if got := rec.Header().Get("X-Baton-Physical-Attempts"); got != "3" {
			t.Fatalf("stream=%v: X-Baton-Physical-Attempts=%q want 3", stream, got)
		}
	}
}

func TestGatewayRetryStillUsedWithoutTransportBudget(t *testing.T) {
	h, hits := attemptGateway(t, 0, 1)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader([]byte(`{"model":"m","messages":[{"role":"user","content":"hi"}]}`))))
	if got := hits.Load(); got != 2 {
		t.Fatalf("%d physical requests, want 2 (one gateway-level transport retry)", got)
	}
	if got := rec.Header().Get("X-Baton-Physical-Attempts"); got != "2" {
		t.Fatalf("X-Baton-Physical-Attempts=%q want 2", got)
	}
}

// TestClientDisconnectCancelsUpstream measures gateway-side cancellation
// propagation: when the client goes away, the upstream HTTP request must be
// closed (vLLM aborts generation on disconnect) and no further attempt made.
func TestClientDisconnectCancelsUpstream(t *testing.T) {
	for _, stream := range []bool{false, true} {
		var hits atomic.Int64
		closed := make(chan time.Time, 4)
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Like a real engine, parse the body first; Go (and ASGI servers)
			// can only observe a disconnect once the body is consumed.
			_, _ = io.ReadAll(r.Body)
			hits.Add(1)
			if stream {
				w.Header().Set("Content-Type", "text/event-stream")
				w.WriteHeader(200)
				w.(http.Flusher).Flush()
			}
			<-r.Context().Done() // a long generation that only ends on disconnect
			closed <- time.Now()
		}))
		cfg := controlplane.Default()
		cfg.Model.ID, cfg.Model.Execution = "m", "native"
		cfg.Auth.Required, cfg.Sessions.Enabled, cfg.Security.RateLimitRPS = false, false, 0
		cfg.Backend.Model = "m"
		cfg.Reliability.Regeneration = controlplane.RegenerationConfig{Enabled: true, MaxAttempts: 2}
		prof := &model.Profile{ID: "m", Family: "qwen2.5", BackendModel: "m", ContextLimit: 32768}
		b, _ := backend.NewOpenAIBackend(backend.OpenAIOptions{Name: "vllm", BaseURL: up.URL, Model: "m", Timeout: time.Minute,
			Caps: backend.Capabilities{NativeToolParsing: true, Usage: true}})
		g, _ := New(Options{Config: cfg, Profile: prof, Backend: b, Metrics: telemetry.NewMetrics()})
		srv := httptest.NewServer(g.Routes())

		ctx, cancel := context.WithCancel(context.Background())
		body := `{"model":"m","messages":[{"role":"user","content":"hi"}],"stream":` + strconv.FormatBool(stream) + `}`
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+"/v1/chat/completions", bytes.NewReader([]byte(body)))
		req.Header.Set("Content-Type", "application/json")
		done := make(chan struct{})
		go func() {
			resp, err := http.DefaultClient.Do(req)
			if err == nil {
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
			}
			close(done)
		}()
		for hits.Load() == 0 {
			time.Sleep(time.Millisecond)
		}
		t0 := time.Now()
		cancel()
		select {
		case at := <-closed:
			lat := at.Sub(t0)
			t.Logf("stream=%v upstream released %v after client disconnect", stream, lat)
			if lat > time.Second {
				t.Fatalf("upstream held %v after disconnect", lat)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("stream=%v: upstream request not cancelled after client disconnect", stream)
		}
		<-done
		time.Sleep(50 * time.Millisecond)
		if n := hits.Load(); n != 1 {
			t.Fatalf("stream=%v: %d upstream requests; cancellation must not trigger a retry", stream, n)
		}
		srv.Close()
		up.Close()
	}
}
