package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

func TestAppendTopLevelString(t *testing.T) {
	cases := map[string]string{
		`{}`:                    `{"cache_salt":"s"}`,
		`{ }`:                   `{ "cache_salt":"s"}`,
		`{"a":1}`:               `{"a":1,"cache_salt":"s"}`,
		"{\"a\":{\"b\":2}}\n  ": "{\"a\":{\"b\":2},\"cache_salt\":\"s\"}\n  ",
		`{"m":[1,{"x":"}"}]}`:   `{"m":[1,{"x":"}"}],"cache_salt":"s"}`,
	}
	for in, want := range cases {
		got, err := appendTopLevelString([]byte(in), "cache_salt", "s")
		if err != nil || string(got) != want {
			t.Errorf("%q -> %q (%v), want %q", in, got, err, want)
			continue
		}
		if !json.Valid(got) {
			t.Errorf("%q produced invalid JSON %q", in, got)
		}
	}
	for _, bad := range []string{``, `[]`, `"x"`, `{"a":1`} {
		if _, err := appendTopLevelString([]byte(bad), "k", "v"); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	if _, err := appendTopLevelString([]byte(`{}`), "k", `a"b`); err == nil {
		t.Error("accepted a value needing escapes")
	}
}

func TestTenantCacheSaltDerivation(t *testing.T) {
	f := TenantCacheSalt([]byte("0123456789abcdef0123456789abcdef"))
	g := TenantCacheSalt([]byte("0123456789abcdef0123456789abcdef"))
	h := TenantCacheSalt([]byte("ffffffffffffffffffffffffffffffff"))
	if f("t1") != g("t1") {
		t.Fatal("salt must be stable for a fixed key (restarts, instances)")
	}
	if f("t1") == f("t2") || f("t1") == h("t1") {
		t.Fatal("salt must separate tenants and keys")
	}
	if n := len(f("t1")); n != 43 {
		t.Fatalf("salt length %d, want 43 (256-bit base64url)", n)
	}
}

func TestCacheSaltOnRawAndRebuiltBodies(t *testing.T) {
	salt := TenantCacheSalt([]byte("0123456789abcdef0123456789abcdef"))
	raw := []byte(`{"model":"m","stream":true,"messages":[{"role":"user","content":"hi"}]}`)
	orig := append([]byte(nil), raw...)
	mk := func(override string) *OpenAIBackend {
		b, _ := NewOpenAIBackend(OpenAIOptions{Name: "vllm", BaseURL: "http://127.0.0.1:1", Model: "m", ModelOverride: override, Timeout: time.Second, CacheSalt: salt})
		return b
	}
	req := &protocol.Request{Model: "m", Stream: true, Messages: []protocol.Message{{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "hi"}}}}, RawBody: raw}
	ctx1 := WithTenant(context.Background(), "t1")
	ctx2 := WithTenant(context.Background(), "t2")
	b := mk("")
	a1, _ := b.chatBody(ctx1, req, true)
	a2, _ := b.chatBody(ctx2, req, true)
	if !bytes.HasPrefix(a1, raw[:len(raw)-1]) {
		t.Fatal("raw forwarding must keep every original byte before the appended salt")
	}
	if !bytes.Equal(raw, orig) {
		t.Fatal("client RawBody mutated")
	}
	var m1, m2 map[string]any
	_ = json.Unmarshal(a1, &m1)
	_ = json.Unmarshal(a2, &m2)
	if m1["cache_salt"] != salt("t1") || m2["cache_salt"] != salt("t2") || m1["cache_salt"] == m2["cache_salt"] {
		t.Fatalf("salts: %v %v", m1["cache_salt"], m2["cache_salt"])
	}
	// Re-encoded path (model rewrite) is salted too.
	r, _ := mk("other").chatBody(ctx1, req, true)
	var mr map[string]any
	_ = json.Unmarshal(r, &mr)
	if mr["cache_salt"] != salt("t1") || mr["model"] != "other" {
		t.Fatalf("rebuilt body: %s", r)
	}
	// Off by default.
	plain, _ := NewOpenAIBackend(OpenAIOptions{Name: "vllm", BaseURL: "http://127.0.0.1:1", Model: "m", Timeout: time.Second})
	if p, _ := plain.chatBody(ctx1, req, true); !bytes.Equal(p, raw) {
		t.Fatal("salt added without isolation configured")
	}
}
