package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

type errEnvelope struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func doJSON(t *testing.T, url, body string, headers map[string]string) (int, []byte) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

func TestGatewayBudgetRejectsAfterLimit(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true},
		chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
			return &protocol.Response{ID: req.ID, Model: req.Model, Finish: protocol.FinishStop,
				Message: protocol.Message{Role: protocol.RoleAssistant, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "ok"}}}}, nil
		}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Sessions.Enabled = true
		c.Reliability.Budgets = controlplane.BudgetsConfig{Enabled: true, MaxTurns: 1, MaxTrackedSessions: 8, IdleTTL: time.Hour}
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	body := chatBody(false, "")
	h := map[string]string{"X-Baton-Session-Id": "s1"}
	if code, raw := doJSON(t, srv.URL+"/v1/chat/completions", body, h); code != 200 {
		t.Fatalf("first: %d %s", code, raw)
	}
	code, raw := doJSON(t, srv.URL+"/v1/chat/completions", body, h)
	if code != http.StatusTooManyRequests {
		t.Fatalf("second: %d %s", code, raw)
	}
	var env errEnvelope
	_ = json.Unmarshal(raw, &env)
	if env.Error.Code != "session_turn_budget_exhausted" {
		t.Fatalf("code=%q body=%s", env.Error.Code, raw)
	}
	if g.budgets.Tracked() != 1 {
		t.Fatalf("tracked=%d", g.budgets.Tracked())
	}
}

func TestGatewayDrainingReadiness(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}}
	g := testGateway(t, mb, nil)
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/readyz")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("ready=%d", resp.StatusCode)
	}
	g.SetDraining(true)
	resp, err = http.Get(srv.URL + "/readyz")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("draining ready=%d", resp.StatusCode)
	}
}

func TestGatewayInflightGaugeReturnsToZero(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true},
		chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
			return &protocol.Response{ID: req.ID, Model: req.Model, Finish: protocol.FinishStop,
				Message: protocol.Message{Role: protocol.RoleAssistant, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "ok"}}}}, nil
		}}
	g := testGateway(t, mb, nil)
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	if code, raw := doJSON(t, srv.URL+"/v1/chat/completions", chatBody(false, ""), nil); code != 200 {
		t.Fatalf("%d %s", code, raw)
	}
	if v := g.metrics.Gauge("baton_inflight_requests", nil); v != 0 {
		t.Fatalf("inflight gauge=%v", v)
	}
}

func TestGatewayFailureClassMetric(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true},
		streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
			emit(protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: 0, ID: "c1", Name: "edit"}})
			emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: 0, ArgumentsDelta: `{"path":1}`}})
			return &protocol.Usage{}, protocol.FinishToolCalls, nil
		}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Reliability.Regeneration.Enabled = false
		c.Reliability.InvalidOutput = "reject"
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	if code, raw := doJSON(t, srv.URL+"/v1/chat/completions", chatBody(true, editTools), nil); code != http.StatusUnprocessableEntity {
		t.Fatalf("%d %s", code, raw)
	}
	if v := g.metrics.Value("baton_failures_total", telemetry.Labels{"class": "model_output"}); v != 1 {
		t.Fatalf("failure class metric=%v", v)
	}
}

func TestGatewayRequestTimeout(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true},
		chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Server.RequestTimeout = 30 * time.Millisecond
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	start := time.Now()
	code, raw := doJSON(t, srv.URL+"/v1/chat/completions", chatBody(false, ""), nil)
	if time.Since(start) > 2*time.Second {
		t.Fatalf("request timeout not enforced: %v", time.Since(start))
	}
	if code != http.StatusGatewayTimeout {
		t.Fatalf("%d %s", code, raw)
	}
	var env errEnvelope
	_ = json.Unmarshal(raw, &env)
	if env.Error.Code != "timeout" {
		t.Fatalf("code=%q", env.Error.Code)
	}
}

func TestGatewayMalformedSSE(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {not-json}\n\n")
	}))
	defer srv.Close()
	g, gw := benchGateway(t, srv.URL, "strict")
	_ = g
	defer gw.Close()
	code, raw := doJSON(t, gw.URL+"/v1/chat/completions", chatBody(true, ""), nil)
	if code != http.StatusBadGateway {
		t.Fatalf("%d %s", code, raw)
	}
	var env errEnvelope
	_ = json.Unmarshal(raw, &env)
	if env.Error.Code != "backend_bad_chunk" {
		t.Fatalf("code=%q body=%s", env.Error.Code, raw)
	}
}

func TestGatewayTruncatedStreamAfterTextIsUncertain(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"partial\"}}]}\n\n")
		w.(http.Flusher).Flush()
	}))
	defer srv.Close()
	_, gw := benchGateway(t, srv.URL, "strict")
	defer gw.Close()
	resp, err := http.Post(gw.URL+"/v1/chat/completions", "application/json", strings.NewReader(chatBody(true, "")))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status=%d", resp.StatusCode)
	}
	res := collectSSE(t, resp.Body)
	if res.content != "partial" {
		t.Fatalf("content=%q", res.content)
	}
	if res.errCode != "backend_stream_incomplete" {
		t.Fatalf("errCode=%q", res.errCode)
	}
}

func TestGatewayClientCancellationStopsBackend(t *testing.T) {
	started := make(chan struct{})
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true},
		streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
			close(started)
			<-ctx.Done()
			return nil, "", ctx.Err()
		}}
	g := testGateway(t, mb, nil)
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+"/v1/chat/completions", strings.NewReader(chatBody(true, "")))
	req.Header.Set("Content-Type", "application/json")
	done := make(chan struct{})
	go func() {
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			resp.Body.Close()
		}
		close(done)
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("backend not called")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("request did not stop after cancellation")
	}
}
