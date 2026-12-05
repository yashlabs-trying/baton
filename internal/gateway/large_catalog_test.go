package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// Enterprise catalogs reach the shortlist when configured for them; the model
// sees k+core tools, every original schema stays authoritative, and catalogs
// over the configured limit are rejected before any inference.
func TestLargeCatalogsReachSelectorAndStayAuthoritative(t *testing.T) {
	for _, n := range []int{500, 1000, 5000} {
		var seen []int
		mb := &mockBackend{name: "vllm", noRecord: true, caps: backend.Capabilities{NativeToolParsing: true}}
		mb.chatFn = func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
			seen = append(seen, len(req.Tools))
			// Call a tool the shortlist hides: authorized by the original catalog.
			return &protocol.Response{ID: "r", Model: req.Model, Finish: protocol.FinishToolCalls,
				Message: protocol.Message{Role: protocol.RoleAssistant, ToolCalls: []protocol.ToolCall{{ID: "c1", Name: fmt.Sprintf("svc_%d", n-1), Arguments: []byte(`{"id":"1"}`)}}}}, nil
		}
		g := testGateway(t, mb, func(c *controlplane.Config) {
			c.Reliability.MaxTools = n
			c.Reliability.InvalidOutput = "reject"
			c.Reliability.SchemaCacheEntries = n
			c.Server.MaxBodyBytes = 16 << 20
			c.ToolCatalog = controlplane.ToolCatalogConfig{Mode: "experimental", MinTools: 20, K: 8, Core: []string{"read_file", "write_file"}}
		})
		srv := httptest.NewServer(g.Routes())
		body := fmt.Sprintf(`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"update invoice"}],"tools":%s}`, soakTools(n, 1))
		resp, out := post(t, srv, body, nil)
		if resp.StatusCode != 200 || len(seen) != 1 || seen[0] > 10 || resp.Header.Get("X-Baton-Tool-Catalog-Original") != fmt.Sprint(n) {
			t.Fatalf("n=%d: status %d model-facing %v headers %v %s", n, resp.StatusCode, seen, resp.Header, out)
		}
		// Schema-invalid arguments for the hidden tool are still rejected.
		mb.chatFn = func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
			return &protocol.Response{ID: "r", Model: req.Model, Finish: protocol.FinishToolCalls,
				Message: protocol.Message{Role: protocol.RoleAssistant, ToolCalls: []protocol.ToolCall{{ID: "c1", Name: fmt.Sprintf("svc_%d", n-1), Arguments: []byte(`{"id":7}`)}}}}, nil
		}
		if resp, _ := post(t, srv, body, nil); resp.StatusCode == 200 {
			t.Fatalf("n=%d: invalid arguments for pruned tool accepted", n)
		}
		// One over the limit: rejected before inference.
		calls := 0
		mb.chatFn = func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
			calls++
			return nil, fmt.Errorf("unexpected")
		}
		over := fmt.Sprintf(`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"x"}],"tools":%s}`, soakTools(n+1, 2))
		resp, out = post(t, srv, over, nil)
		var e struct{ Error struct{ Code string } }
		_ = json.Unmarshal(out, &e)
		if resp.StatusCode != 400 || e.Error.Code != "too_many_tools" || calls != 0 {
			t.Fatalf("n+1=%d: status %d code %q calls %d", n+1, resp.StatusCode, e.Error.Code, calls)
		}
		srv.Close()
	}
	_ = strings.TrimSpace
}
