package gateway

import (
	"bytes"
	"context"
	"fmt"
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

// TestClientCancellationReachesUpstream measures confirmed termination: the
// upstream handler observes its own request context end (the gateway closed
// the upstream connection), not merely that the gateway decided to stop.
// The upstream generates slowly (one SSE chunk per 50 ms for 10 s).
func TestClientCancellationReachesUpstream(t *testing.T) {
	for _, stream := range []bool{false, true} {
		var hits atomic.Int64
		cancelled := make(chan time.Time, 4)
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			w.Header().Set("Content-Type", "text/event-stream")
			fl := w.(http.Flusher)
			for i := 0; i < 200; i++ {
				select {
				case <-r.Context().Done():
					cancelled <- time.Now()
					return
				case <-time.After(50 * time.Millisecond):
				}
				fmt.Fprintf(w, "data: {\"id\":\"x\",\"object\":\"chat.completion.chunk\",\"model\":\"m\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"tok%d \"},\"finish_reason\":null}]}\n\n", i)
				fl.Flush()
			}
		}))
		cfg := controlplane.Default()
		cfg.Model.ID, cfg.Model.Execution, cfg.Backend.Model = "m", "native", "m"
		cfg.Auth.Required, cfg.Sessions.Enabled, cfg.Security.RateLimitRPS = false, false, 0
		cfg.Reliability.Regeneration = controlplane.RegenerationConfig{Enabled: true, MaxAttempts: 2, SuppressIneffective: true}
		prof := &model.Profile{ID: "m", Family: "qwen2.5", BackendModel: "m", ContextLimit: 32768}
		tr := backend.NewTransport(backend.TransportOptions{Timeout: 30 * time.Second, Retries: 2, RetryBackoff: time.Millisecond})
		b, err := backend.NewOpenAIBackend(backend.OpenAIOptions{Name: "vllm", BaseURL: up.URL, Model: "m", ModelOverride: "m",
			Timeout: 30 * time.Second, Transport: tr, Caps: backend.Capabilities{NativeToolParsing: true, Usage: true, Cancellation: true}})
		if err != nil {
			t.Fatal(err)
		}
		g, err := New(Options{Config: cfg, Profile: prof, Backend: b, Metrics: telemetry.NewMetrics()})
		if err != nil {
			t.Fatal(err)
		}
		gw := httptest.NewServer(g.Routes())
		ctx, cancel := context.WithCancel(context.Background())
		body := []byte(`{"model":"m","stream":` + strconv.FormatBool(stream) + `,"messages":[{"role":"user","content":"long answer"}]}`)
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, gw.URL+"/v1/chat/completions", bytes.NewReader(body))
		go func() { time.Sleep(300 * time.Millisecond); cancel() }()
		start := time.Now()
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			buf := make([]byte, 4096)
			for {
				if _, rerr := resp.Body.Read(buf); rerr != nil {
					break
				}
			}
			resp.Body.Close()
		}
		clientCancel := start.Add(300 * time.Millisecond)
		select {
		case at := <-cancelled:
			lag := at.Sub(clientCancel)
			t.Logf("stream=%v: upstream observed termination %v after client cancellation", stream, lag.Round(time.Millisecond))
			if lag > 500*time.Millisecond {
				t.Errorf("stream=%v: termination took %v", stream, lag)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("stream=%v: upstream kept generating after the client cancelled", stream)
		}
		time.Sleep(200 * time.Millisecond)
		if h := hits.Load(); h != 1 {
			t.Errorf("stream=%v: %d upstream requests after cancellation, want 1 (no retry or regeneration)", stream, h)
		}
		gw.Close()
		up.Close()
	}
}
