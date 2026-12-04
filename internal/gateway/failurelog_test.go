package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/protocol"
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
