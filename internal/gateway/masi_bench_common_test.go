package gateway

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

// fwdMock is an in-process native backend that reports raw-body forwarding,
// so gateway overhead can be measured without network noise.
type fwdMock struct{ *mockBackend }

func (fwdMock) ForwardsRawBody(req *protocol.Request) bool { return len(req.RawBody) > 0 }

func benchMASIGateway(b *testing.B, mutate func(*controlplane.Config)) http.Handler {
	b.Helper()
	cfg := controlplane.Default()
	cfg.Model.ID = "qwen2.5-7b-instruct-awq"
	cfg.Model.Execution = "native"
	cfg.Reliability.Mode = "strict"
	cfg.Auth.Required = false
	cfg.Sessions.Enabled = false
	cfg.Security.RateLimitRPS = 0
	if mutate != nil {
		mutate(cfg)
	}
	mb := &mockBackend{name: "vllm", noRecord: true, caps: backend.Capabilities{NativeToolParsing: true, Usage: true}}
	mb.chatFn = func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
		return &protocol.Response{ID: "x", Model: req.Model, Finish: protocol.FinishToolCalls, Message: protocol.Message{
			Role: protocol.RoleAssistant, ToolCalls: []protocol.ToolCall{{ID: "c0", Name: "write_file",
				Arguments: []byte(`{"path":"a.py","content":"def f():\n    return 1"}`)}}}}, nil
	}
	mb.streamFn = func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
		_ = emit(protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: 0, ID: "c0", Name: "write_file"}})
		_ = emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: 0, ArgumentsDelta: `{"path":"a.py",`}})
		_ = emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: 0, ArgumentsDelta: `"content":"def f():\n    return 1"}`}})
		return &protocol.Usage{}, protocol.FinishToolCalls, nil
	}
	prof := &model.Profile{ID: cfg.Model.ID, Family: "qwen2.5", BackendModel: cfg.Model.ID, ContextLimit: 32768,
		ChatTemplateSHA: "cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f"}
	rend, _ := model.NewRenderer(prof)
	g, err := New(Options{Config: cfg, Profile: prof, Renderer: rend, Backend: fwdMock{mb}, Metrics: telemetry.NewMetrics()})
	if err != nil {
		b.Fatal(err)
	}
	return g.Routes()
}

func phase9Body(b *testing.B, stream bool) []byte {
	raw, err := os.ReadFile("../schemaintel/testdata/phase9_direct_first_turn.json")
	if err != nil {
		b.Fatal(err)
	}
	if stream {
		raw = bytes.Replace(raw, []byte(`"max_tokens":1024,`), []byte(`"max_tokens":1024,"stream":true,`), 1)
	}
	return raw
}

func runBench(b *testing.B, h http.Handler, body []byte) {
	b.ReportAllocs()
	b.SetBytes(int64(len(body)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != 200 {
			b.Fatalf("status %d: %s", rec.Code, rec.Body.String())
		}
	}
}

// A: optimization disabled (identical code on Phase 8 baseline and Phase 10).
func BenchmarkMASI_A_Disabled_NonStream(b *testing.B) {
	runBench(b, benchMASIGateway(b, nil), phase9Body(b, false))
}

func BenchmarkMASI_A_Disabled_Stream(b *testing.B) {
	runBench(b, benchMASIGateway(b, nil), phase9Body(b, true))
}
