package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

// A model that sends "7" for an integer argument. With schema_coercion on,
// Baton fixes it locally: one backend call, no regeneration.
func stringLineStream(attempts *int32) func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
	return func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
		atomic.AddInt32(attempts, 1)
		emit(protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: 0, ID: "c1", Name: "edit"}})
		emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: 0, ArgumentsDelta: `{"path":"a.go","line":"7"}`}})
		return &protocol.Usage{}, protocol.FinishToolCalls, nil
	}
}

func TestGatewaySchemaCoercionStreamAvoidsRegeneration(t *testing.T) {
	var attempts int32
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}, streamFn: stringLineStream(&attempts)}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Reliability.Mode = "strict_full"
		c.Reliability.Regeneration.Enabled = true
		c.Reliability.Regeneration.MaxAttempts = 1
		c.Reliability.SchemaCoercion = controlplane.SchemaCoercionConfig{Enabled: true}
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(true, editTools), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	r := collectSSE(t, bytes.NewReader(body))
	if r.args[0] != `{"path":"a.go","line":7}` {
		t.Fatalf("args=%q err=%s", r.args[0], r.errCode)
	}
	if n := atomic.LoadInt32(&attempts); n != 1 {
		t.Fatalf("backend attempts=%d, want 1 (no regeneration)", n)
	}
	if g.metrics.Value("baton_repairs_total", telemetry.Labels{"level": "R3", "kind": "coerce_string_to_integer"}) != 1 {
		t.Fatal("R3 metric not recorded")
	}
}

func TestGatewaySchemaCoercionOffRegenerates(t *testing.T) {
	var attempts int32
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}, streamFn: stringLineStream(&attempts)}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Reliability.Mode = "strict_full"
		c.Reliability.Regeneration.Enabled = true
		c.Reliability.Regeneration.MaxAttempts = 1
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	_, body := post(t, srv, chatBody(true, editTools), nil)
	r := collectSSE(t, bytes.NewReader(body))
	if r.args[0] == `{"path":"a.go","line":7}` {
		t.Fatal("coercion applied while disabled")
	}
	if n := atomic.LoadInt32(&attempts); n < 2 {
		t.Fatalf("expected a regeneration without coercion, attempts=%d", n)
	}
}

func TestGatewaySchemaCoercionNonStreaming(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}, chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
		return &protocol.Response{ID: req.ID, Model: req.Model, Message: protocol.Message{
			Role:      protocol.RoleAssistant,
			ToolCalls: []protocol.ToolCall{{ID: "c1", Name: "edit", Arguments: []byte(`{"path":["a.go"],"line":"3"}`)}},
		}, Finish: protocol.FinishToolCalls}, nil
	}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Reliability.SchemaCoercion = controlplane.SchemaCoercionConfig{Enabled: true}
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(false, editTools), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	var out protocol.OpenAIChatResponse
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatal(err)
	}
	if got := out.Choices[0].Message.ToolCalls[0].Function.Arguments; got != `{"path":"a.go","line":3}` {
		t.Fatalf("args=%s", got)
	}
}
