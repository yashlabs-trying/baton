package gateway

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

// Every gateway-returned 5xx must leave one content-free record that names
// the transport class and dispatch certainty (Operation Ascension: the
// championship's twelve 502s left no trace at log_level=error).
func TestGatewayLogsUpstreamFailure(t *testing.T) {
	upErr := &backend.Error{Code: "backend_unreachable", Message: "Post http://10.0.0.9:8000/v1: EOF", Cause: io.EOF, Dispatch: backend.DispatchUnknown}
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true},
		chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) { return nil, upErr },
		streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
			return nil, "", upErr
		}}
	for _, stream := range []bool{false, true} {
		g := testGateway(t, mb, nil)
		var buf bytes.Buffer
		g.log = slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelError}))
		srv := httptest.NewServer(g.Routes())
		resp, body := post(t, srv, chatBody(stream, editTools), nil)
		srv.Close()
		if resp.StatusCode != 502 {
			t.Fatalf("stream=%v status %d body=%s", stream, resp.StatusCode, body)
		}
		var rec map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &rec); err != nil {
			t.Fatalf("stream=%v: want one JSON log record, got %q", stream, buf.String())
		}
		want := map[string]any{"msg": "request_failed", "status": float64(502), "code": "backend_unreachable",
			"dispatch": "dispatched_unknown", "transport_class": "eof", "backend": "mock"}
		for k, v := range want {
			if rec[k] != v {
				t.Fatalf("stream=%v: %s=%v want %v (record %v)", stream, k, rec[k], v, rec)
			}
		}
		if rec["request_id"] == "" || rec["request_id"] == nil {
			t.Fatalf("missing request_id: %v", rec)
		}
		if strings.Contains(buf.String(), "10.0.0.9") || strings.Contains(buf.String(), "edit a.go") {
			t.Fatalf("record leaked upstream address or prompt: %s", buf.String())
		}
	}
}

func TestGatewayDoesNotLogClientErrorsAsFailures(t *testing.T) {
	g := testGateway(t, &mockBackend{name: "mock"}, nil)
	var buf bytes.Buffer
	g.log = slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelError}))
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, _ := post(t, srv, `{"model":"qwen2.5-0.5b-instruct","messages":`, nil)
	if resp.StatusCode != 400 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if strings.Contains(buf.String(), "request_failed") {
		t.Fatalf("4xx logged as failure: %s", buf.String())
	}
}

func TestFailureLogNeverCarriesCredentialsOrUpstreamText(t *testing.T) {
	secret := "sk-live-ABCDEF0123456789"
	upErr := &backend.Error{Status: 500, Code: "bad key " + secret, Message: "Authorization: Bearer " + secret + " at https://user:" + secret + "@api.example.com/v1?key=" + secret,
		Cause: errors.New("dial https://api.example.com/v1?key=" + secret)}
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true},
		chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) { return nil, upErr },
		streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
			return nil, "", upErr
		}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Auth.Required = true
		c.Auth.Tokens = []controlplane.AuthToken{{Token: "client-token-XYZ", Tenant: "t1", ID: "k1"}}
	})
	var buf bytes.Buffer
	g.log = slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(false, editTools), map[string]string{"Authorization": "Bearer client-token-XYZ"})
	if resp.StatusCode < 500 || strings.Contains(string(body), "client-token-XYZ") {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	out := buf.String()
	if !strings.Contains(out, "request_failed") {
		t.Fatalf("no failure record: %s", out)
	}
	for _, bad := range []string{secret, "api.example.com", "client-token-XYZ", "edit a.go"} {
		if strings.Contains(out, bad) {
			t.Fatalf("log contains %q: %s", bad, out)
		}
	}
	if !strings.Contains(out, `"code":"upstream_code_redacted"`) {
		t.Fatalf("unsafe upstream code not replaced: %s", out)
	}
}

// An upstream that reads the complete request, starts work and drops the
// connection must surface through the gateway as 502 dispatched_unknown, run
// exactly once, and not be replayed under the default configuration.
func TestGatewayUnknownExecutionNotReplayedEndToEnd(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	var executed atomic.Int64
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				req, err := http.ReadRequest(bufio.NewReader(c))
				if err != nil {
					return
				}
				io.Copy(io.Discard, req.Body)
				executed.Add(1) // inference "started"
			}(c)
		}
	}()
	bk, err := backend.NewOpenAIBackend(backend.OpenAIOptions{Name: "vllm", BaseURL: "http://" + ln.Addr().String(), Model: "m",
		Timeout: 5 * time.Second, Caps: backend.Capabilities{NativeToolParsing: true, Usage: true, Cancellation: true}})
	if err != nil {
		t.Fatal(err)
	}
	cfg := controlplane.Default()
	cfg.Model.ID = "qwen2.5-0.5b-instruct"
	cfg.Auth.Required = false
	cfg.Sessions.Enabled = false
	profile := &model.Profile{ID: cfg.Model.ID, Family: "qwen2.5", BackendModel: cfg.Model.ID, ContextLimit: 32768}
	rend, err := model.NewRenderer(profile)
	if err != nil {
		t.Fatal(err)
	}
	g, err := New(Options{Config: cfg, Profile: profile, Renderer: rend, Backend: bk, Metrics: telemetry.NewMetrics()})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	g.log = slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelError}))
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(false, ""), nil)
	if resp.StatusCode != 502 {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	if d := resp.Header.Get("X-Baton-Dispatch"); d != "dispatched_unknown" {
		t.Fatalf("X-Baton-Dispatch=%q want dispatched_unknown (must not claim non-execution)", d)
	}
	time.Sleep(50 * time.Millisecond)
	if n := executed.Load(); n != 1 {
		t.Fatalf("upstream executions=%d, want exactly 1 (no replay)", n)
	}
	if a := resp.Header.Get("X-Baton-Physical-Attempts"); a != "1" {
		t.Fatalf("physical attempts header=%q want 1", a)
	}
	if !strings.Contains(buf.String(), `"dispatch":"dispatched_unknown"`) {
		t.Fatalf("failure record missing dispatch: %s", buf.String())
	}
}
