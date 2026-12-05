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

// catalogBody builds an OpenAI chat request with n tools; tool_07 is the only
// lexical match for "invoice".
func catalogNames(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("tool_%02d", i)
	}
	out[0], out[1] = "read_file", "write_file"
	return out
}

func catalogBody(n int, extra string) string {
	tools := make([]string, n)
	for i := range tools {
		name, desc := fmt.Sprintf("tool_%02d", i), "generic helper"
		switch i {
		case 0:
			name = "read_file"
		case 1:
			name = "write_file"
		case 7:
			desc = "settle an overdue invoice"
		}
		tools[i] = fmt.Sprintf(`{"type":"function","function":{"name":%q,"description":%q,"parameters":{"type":"object","properties":{"id":{"type":"string"}},"required":["id"],"additionalProperties":false}}}`, name, desc)
	}
	return `{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"pay the invoice"}` + extra + `],"tools":[` + strings.Join(tools, ",") + `]}`
}

func catalogGateway(t *testing.T, call string) (*mockBackend, *httptest.Server) {
	t.Helper()
	return catalogGatewayWith(t, call, nil)
}

func catalogGatewayWith(t *testing.T, call string, mutate func(*controlplane.Config)) (*mockBackend, *httptest.Server) {
	t.Helper()
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}}
	mb.chatFn = func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
		return &protocol.Response{ID: req.ID, Model: req.Model, Message: protocol.Message{
			Role: protocol.RoleAssistant, ToolCalls: []protocol.ToolCall{{ID: "c1", Name: call, Arguments: []byte(`{"id":"9"}`)}},
		}, Finish: protocol.FinishToolCalls, Usage: protocol.Usage{PromptTokens: 3, CompletionTokens: 2}}, nil
	}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.ToolCatalog = controlplane.ToolCatalogConfig{Mode: "experimental", MinTools: 20, K: 3, Core: []string{"read_file", "write_file"}}
		if mutate != nil {
			mutate(c)
		}
	})
	srv := httptest.NewServer(g.Routes())
	t.Cleanup(srv.Close)
	return mb, srv
}

func lastChatTools(mb *mockBackend) []string {
	mb.mu.Lock()
	defer mb.mu.Unlock()
	req := mb.chatReqs[len(mb.chatReqs)-1]
	out := make([]string, len(req.Tools))
	for i, t := range req.Tools {
		out[i] = t.Name
	}
	return out
}

func TestToolCatalogPrunesModelFacingOnly(t *testing.T) {
	mb, srv := catalogGateway(t, "tool_07")
	resp, body := post(t, srv, catalogBody(30, ""), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d %s", resp.StatusCode, body)
	}
	got := lastChatTools(mb)
	// Reference semantics: top-k=3 over all tools is tool_07 then the
	// zero-score name order (read_file, tool_02); core is then dropped from
	// it, leaving core + {tool_07, tool_02}, sent in catalog order.
	if strings.Join(got, ",") != "read_file,write_file,tool_02,tool_07" {
		t.Fatalf("model-facing tools %v", got)
	}
	found := false
	for _, n := range got {
		found = found || n == "tool_07"
	}
	if !found {
		t.Fatalf("best match missing: %v", got)
	}
	if resp.Header.Get("X-Baton-Tool-Catalog-Selected") != "4" || resp.Header.Get("X-Baton-Tool-Catalog-Original") != "30" {
		t.Fatalf("headers %v", resp.Header)
	}
}

// A call to an authorized but pruned tool is still validated against the
// original catalog and accepted; the next turn then restores the catalog.
func TestToolCatalogPrunedCallAcceptedThenRestored(t *testing.T) {
	mb, srv := catalogGateway(t, "tool_25")
	resp, body := post(t, srv, catalogBody(30, ""), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("pruned-but-authorized call rejected: %d %s", resp.StatusCode, body)
	}
	var out protocol.OpenAIChatResponse
	if err := json.Unmarshal(body, &out); err != nil || len(out.Choices[0].Message.ToolCalls) != 1 {
		t.Fatalf("out %s", body)
	}
	hist := `,{"role":"assistant","content":null,"tool_calls":[{"id":"c1","type":"function","function":{"name":"tool_25","arguments":"{\"id\":\"9\"}"}}]},{"role":"tool","tool_call_id":"c1","content":"ok"}`
	resp, body = post(t, srv, catalogBody(30, hist), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d %s", resp.StatusCode, body)
	}
	if got := lastChatTools(mb); len(got) != 30 || resp.Header.Get("X-Baton-Tool-Catalog-Restored") != "true" {
		t.Fatalf("expected full catalog restore, got %d tools headers=%v", len(got), resp.Header)
	}
}

func TestToolCatalogRejectsUnauthorizedName(t *testing.T) {
	_, srv := catalogGatewayWith(t, "drop_database", func(c *controlplane.Config) { c.Reliability.InvalidOutput = "reject" })
	resp, body := post(t, srv, catalogBody(30, ""), nil)
	if resp.StatusCode != 422 {
		t.Fatalf("undeclared tool not rejected: %d %s", resp.StatusCode, body)
	}
}

// Under the default deliver policy an undeclared name is returned to the
// agent unchanged and flagged; it is never delivered when a tool allowlist
// does not permit it.
func TestToolCatalogDeliverUndeclaredNameRespectsAllowlist(t *testing.T) {
	_, srv := catalogGateway(t, "drop_database")
	resp, body := post(t, srv, catalogBody(30, ""), nil)
	if resp.StatusCode != 200 || resp.Header.Get("X-Baton-Invalid-Output") != "delivered" || resp.Header.Get("X-Baton-Error-Code") != "unknown_tool" {
		t.Fatalf("deliver: %d %v %s", resp.StatusCode, resp.Header, body)
	}
	_, srv = catalogGatewayWith(t, "drop_database", func(c *controlplane.Config) {
		c.Security.ToolAllowlist = catalogNames(30)
	})
	resp, body = post(t, srv, catalogBody(30, ""), nil)
	if resp.StatusCode == 200 || strings.Contains(string(body), `"tool_calls"`) {
		t.Fatalf("call outside the allowlist delivered: %d %s", resp.StatusCode, body)
	}
}

func TestToolCatalogAbstentionsKeepRequestTransparent(t *testing.T) {
	mb, srv := catalogGateway(t, "tool_07")
	// Below minimum.
	post(t, srv, catalogBody(19, ""), nil)
	if got := lastChatTools(mb); len(got) != 19 {
		t.Fatalf("19-tool catalog pruned: %v", got)
	}
	// Named tool_choice.
	b := strings.Replace(catalogBody(30, ""), `"tools":`, `"tool_choice":{"type":"function","function":{"name":"tool_25"}},"tools":`, 1)
	mb.chatFn = func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
		return &protocol.Response{ID: req.ID, Model: req.Model, Message: protocol.Message{Role: protocol.RoleAssistant,
			ToolCalls: []protocol.ToolCall{{ID: "c1", Name: "tool_25", Arguments: []byte(`{"id":"1"}`)}}}, Finish: protocol.FinishToolCalls}, nil
	}
	resp, body := post(t, srv, b, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("named choice status %d %s", resp.StatusCode, body)
	}
	if got := lastChatTools(mb); len(got) != 30 {
		t.Fatalf("named tool_choice must not prune: %d tools", len(got))
	}
}

func TestToolCatalogOffIsTransparent(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}, chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
		return &protocol.Response{ID: req.ID, Model: req.Model, Message: protocol.Message{Role: protocol.RoleAssistant,
			Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "ok"}}}, Finish: protocol.FinishStop}, nil
	}}
	g := testGateway(t, mb, nil)
	if g.toolIndex != nil {
		t.Fatal("index allocated with tool_catalog off")
	}
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, _ := post(t, srv, catalogBody(60, ""), nil)
	if len(lastChatTools(mb)) != 60 || resp.Header.Get("X-Baton-Tool-Catalog") != "" {
		t.Fatal("off mode changed the request")
	}
}
