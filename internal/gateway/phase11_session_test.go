package gateway

import (
	"net/http/httptest"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/security"
)

func TestAgentSessionHeadersResolveIdentity(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Sessions.Enabled = true
		c.Sessions.SQLitePath = ":memory:"
		c.Sessions.AgentHeaders = true
	})
	id := security.Identity{Tenant: "t1"}
	ir := &protocol.Request{}
	cases := []struct {
		name    string
		headers map[string]string
		want    string
	}{
		{"claude code", map[string]string{"X-Claude-Code-Session-Id": "3f1c2a8e-1111-2222-3333-444455556666"}, "3f1c2a8e-1111-2222-3333-444455556666"},
		{"codex lower-case", map[string]string{"session-id": "0199a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b"}, "0199a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b"},
		{"opencode", map[string]string{"X-Session-Id": "ses_0123456789abcdef"}, "ses_0123456789abcdef"},
		{"baton header wins", map[string]string{"X-Baton-Session-Id": "explicit", "X-Session-Id": "other"}, "explicit"},
		{"configured order: claude before codex", map[string]string{"Session-Id": "b", "X-Claude-Code-Session-Id": "a"}, "a"},
		{"invalid value rejected", map[string]string{"X-Session-Id": "bad id with spaces"}, ""},
		{"none", map[string]string{"X-Other": "x"}, ""},
	}
	for _, c := range cases {
		r := httptest.NewRequest("POST", "/v1/chat/completions", nil)
		for k, v := range c.headers {
			r.Header.Set(k, v)
		}
		got, inferred := g.resolveSession(r, ir, id)
		if got != c.want || inferred {
			t.Errorf("%s: got %q inferred=%v want %q", c.name, got, inferred, c.want)
		}
	}
	// The same agent session id under two tenants never aliases.
	if g.scopeSession("t1", "x") == g.scopeSession("t2", "x") {
		t.Fatal("agent session identity not tenant scoped")
	}
}

func TestAgentSessionHeadersOffByDefault(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Sessions.Enabled = true
		c.Sessions.SQLitePath = ":memory:"
	})
	r := httptest.NewRequest("POST", "/v1/chat/completions", nil)
	r.Header.Set("X-Claude-Code-Session-Id", "abc")
	if got, _ := g.resolveSession(r, &protocol.Request{}, security.Identity{Tenant: "t"}); got != "" {
		t.Fatalf("agent headers must be opt-in, got %q", got)
	}
}

func TestSessionHeaderConfigRejectsCredentialHeaders(t *testing.T) {
	base := controlplane.Default()
	base.Model.ID = "m"
	base.Backend.BaseURL = "http://127.0.0.1:8000"
	base.Sessions.IdentityHeaders = []string{"X-Claude-Code-Session-Id"}
	if err := base.Validate(); err != nil {
		t.Fatalf("baseline config must validate: %v", err)
	}
	for _, h := range []string{"Authorization", "cookie", "X-Api-Key", "bad header", ""} {
		cfg := controlplane.Default()
		cfg.Model.ID = "m"
		cfg.Backend.BaseURL = "http://127.0.0.1:8000"
		cfg.Sessions.IdentityHeaders = []string{h}
		if h == "" {
			// Empty names are dropped, not rejected.
			continue
		}
		if err := cfg.Validate(); err == nil {
			t.Errorf("header %q accepted", h)
		}
	}
	cfg := controlplane.Default()
	cfg.Sessions.IdentityHeaders = []string{"x-session-id"}
	cfg.Sessions.AgentHeaders = true
	if got := cfg.Sessions.SessionHeaders(); len(got) != 3 {
		t.Fatalf("de-duplication failed: %v", got)
	}
}
