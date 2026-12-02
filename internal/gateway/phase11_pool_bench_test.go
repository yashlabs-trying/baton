package gateway

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

// BenchmarkP11_AgentLong_Pool3 measures the enabled Phase 11 path: context
// observation, an agent session header, and placement over three in-process
// replicas.
func BenchmarkP11_AgentLong_Pool3(b *testing.B) {
	cfg := controlplane.Default()
	cfg.Model.ID = "qwen2.5-7b-instruct-awq"
	cfg.Model.Execution = "native"
	cfg.Reliability.Mode = "strict"
	cfg.Auth.Required = false
	cfg.Sessions.Enabled = true
	cfg.Sessions.SQLitePath = ":memory:"
	cfg.Sessions.AgentHeaders = true
	cfg.Security.RateLimitRPS = 0
	cfg.Context.Mode = "observe"
	var reps []backend.Backend
	for i := 0; i < 3; i++ {
		mb := &mockBackend{name: "vllm", noRecord: true, caps: backend.Capabilities{NativeToolParsing: true, Usage: true}}
		mb.chatFn = func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
			return &protocol.Response{ID: "x", Model: req.Model, Finish: protocol.FinishStop,
				Usage:   protocol.Usage{PromptTokens: 20000, CompletionTokens: 10, Source: "backend", CacheObserved: true, CachedTokens: 19000},
				Message: protocol.Message{Role: protocol.RoleAssistant, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "ok"}}}}, nil
		}
		reps = append(reps, fwdMock{mb})
	}
	pool, err := backend.NewPool(backend.PoolOptions{Name: "vllm", Replicas: reps, Names: []string{"a", "b", "c"}})
	if err != nil {
		b.Fatal(err)
	}
	prof := &model.Profile{ID: cfg.Model.ID, Family: "qwen2.5", BackendModel: cfg.Model.ID, ContextLimit: 32768}
	// Sessions persistence is disabled here so the benchmark isolates the
	// Phase 11 hook from SQLite writes; identity resolution still runs.
	cfg.Sessions.Enabled = false
	g, err := New(Options{Config: cfg, Profile: prof, Backend: pool, Metrics: telemetry.NewMetrics()})
	if err != nil {
		b.Fatal(err)
	}
	h := g.Routes()
	body := agentLongBody(b)
	b.ReportAllocs()
	b.SetBytes(int64(len(body)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
		req.Header.Set("X-Claude-Code-Session-Id", "bench-session")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != 200 || rec.Header().Get("X-Baton-Replica") == "" {
			b.Fatalf("status %d headers %v", rec.Code, rec.Header())
		}
	}
}
