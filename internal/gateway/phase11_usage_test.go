package gateway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// TestNonStreamingTurnRecordsBackendUsage is a Phase 11 regression test: the
// non-streaming native commit passed an assembly without usage to finishTurn,
// so session token budgets counted 0 tokens for every successful turn.
func TestNonStreamingTurnRecordsBackendUsage(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true, Usage: true},
		chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
			return &protocol.Response{ID: req.ID, Model: req.Model, Finish: protocol.FinishStop,
				Usage:   protocol.Usage{PromptTokens: 700, CompletionTokens: 300, TotalTokens: 1000, Source: "backend"},
				Message: protocol.Message{Role: protocol.RoleAssistant, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "ok"}}}}, nil
		}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Sessions.Enabled = true
		c.Sessions.SQLitePath = ":memory:"
		c.Reliability.Budgets = controlplane.BudgetsConfig{Enabled: true, MaxTotalTokens: 1500, MaxTrackedSessions: 8, IdleTTL: time.Hour}
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	h := map[string]string{"X-Baton-Session-Id": "s1"}
	body := chatBody(false, "")
	for i, want := range []int{200, 200, http.StatusTooManyRequests} {
		if code, raw := doJSON(t, srv.URL+"/v1/chat/completions", body, h); code != want {
			t.Fatalf("request %d: status %d want %d: %s", i, code, want, raw)
		}
	}
	_, tokens, _, ok := g.budgets.Usage(g.scopeSessionModel("anonymous", g.profile.ID, "s1"))
	if !ok || tokens != 2000 {
		t.Fatalf("recorded tokens=%d ok=%v, want 2000", tokens, ok)
	}
}
