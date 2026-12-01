package security

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type hdr map[string]string

func (h hdr) Get(k string) string { return h[k] }

func TestAuthenticator(t *testing.T) {
	a, err := NewAuthenticator(true, []StaticToken{
		{Token: "one", Tenant: "t1"},
		{Token: "two", Tenant: "t2", Tools: []string{"read"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Authenticate(hdr{}); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("%v", err)
	}
	if _, err := a.Authenticate(hdr{"Authorization": "Bearer nope"}); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("%v", err)
	}
	id, err := a.Authenticate(hdr{"Authorization": "Bearer two"})
	if err != nil || id.Tenant != "t2" || !id.AllowedTools["read"] {
		t.Fatalf("%+v %v", id, err)
	}
	// Unknown token must not match a prefix of a configured token.
	if _, err := a.Authenticate(hdr{"Authorization": "Bearer on"}); err == nil {
		t.Fatal("prefix matched")
	}
	anon, err := NewAuthenticator(false, nil)
	if err != nil {
		t.Fatal(err)
	}
	id, err = anon.Authenticate(hdr{})
	if err != nil || id.Tenant != "anonymous" {
		t.Fatalf("%+v %v", id, err)
	}
}

func TestToolAllowlist(t *testing.T) {
	id := Identity{Tenant: "t", AllowedTools: map[string]bool{"read": true}}
	if err := CheckToolAllowlist(id, nil, []string{"read"}); err != nil {
		t.Fatal(err)
	}
	err := CheckToolAllowlist(id, nil, []string{"read", "exec"})
	if err == nil || !errors.Is(err, ErrForbidden) {
		t.Fatalf("%v", err)
	}
	if err := CheckToolAllowlist(Identity{Tenant: "t"}, []string{"read"}, []string{"read", "exec"}); err == nil {
		t.Fatal("global allowlist not enforced")
	}
}

func TestLimiter(t *testing.T) {
	l := NewLimiter(1, 2)
	if !l.Allow("a") || !l.Allow("a") {
		t.Fatal("burst not available")
	}
	if l.Allow("a") {
		t.Fatal("rate limit not applied")
	}
	if !l.Allow("b") {
		t.Fatal("tenant isolation failed")
	}
}

func TestGate(t *testing.T) {
	g := NewGate(1, 1)
	ctx := context.Background()
	release, err := g.Acquire(ctx, "a")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.Acquire(ctx, "b"); !errors.Is(err, ErrBusy) {
		t.Fatalf("%v", err)
	}
	release()
	release() // idempotent
	if _, err := g.Acquire(ctx, "b"); err != nil {
		t.Fatal(err)
	}
}

func TestBackendURL(t *testing.T) {
	if err := ValidateBackendURL("http://127.0.0.1:8000", []string{"127.0.0.1"}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"file:///etc/passwd", "ftp://x", "http://169.254.169.254"} {
		if err := ValidateBackendURL(bad, []string{"127.0.0.1"}); err == nil {
			t.Fatalf("%s accepted", bad)
		}
	}
}

func TestRedact(t *testing.T) {
	in := `Authorization: Bearer abc.def.ghi api_key: "supersecret" password="hunter2"`
	out := Redact(in)
	if out == in || hasSub(out, "abc.def.ghi") || hasSub(out, "supersecret") || hasSub(out, "hunter2") {
		t.Fatalf("redaction failed: %q", out)
	}
}

func hasSub(s, sub string) bool { return strings.Contains(s, sub) }

func TestRedactUpstreamTopology(t *testing.T) {
	cases := []string{
		`Post "http://127.0.0.1:9000/v1/chat/completions": dial tcp 127.0.0.1:9000: connect: connection refused`,
		`dial tcp 10.0.0.12:8000: i/o timeout`,
		`lookup api.backend.internal: no such host`,
		`x509: certificate is valid for api.internal, not 10.0.0.9`,
		`proxyconnect tcp: dial tcp 192.168.1.2:3128: connect: connection reset by peer`,
	}
	for _, in := range cases {
		out := RedactUpstream(in)
		for _, bad := range []string{"127.0.0.1", "10.0.0.", "192.168.", "api.backend.internal", "api.internal", ":9000", ":8000"} {
			if strings.Contains(out, bad) {
				t.Fatalf("leaked %q in %q", bad, out)
			}
		}
	}
}
