package compat

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// Independent fuzz targets. They assert only safety properties: no panic, no
// unbounded allocation, and (for accepted requests) a well-formed outbound
// request. Correctness for known shapes is covered by the conformance suite.

func FuzzScannerSafety(f *testing.F) {
	seeds := []string{
		`{}`,
		`{"model":"m","messages":[]}`,
		`{"a":"\u0000","b":"\\\"","c":12345678901234567890}`,
		`{"model":"m","model":"n","messages":[]}`,
		`{"messages":[{"role":"user","content":"` + strings.Repeat("x", 1000) + `"}]}`,
		`{"a":[[[[[[[[[[[[[[[[[[[[1]]]]]]]]]]]]]]]]]]]]}`,
		"{\"a\":\"\xff\xfe\"}",
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		spans := 0
		_ = ScanTopLevel(b, func(KeySpan) bool {
			spans++
			if spans > 1<<16 {
				t.Fatalf("unbounded top-level members")
			}
			return true
		})
		// Patching an arbitrary body must not panic.
		_, _ = PatchTopLevel(b, []PatchOp{{Key: "model", Value: []byte(`"x"`)}}, nil)
	})
}

func FuzzPrepareSafety(f *testing.F) {
	f.Add([]byte(`{"model":"m","messages":[{"role":"user","content":"hi"}]}`))
	f.Add([]byte(`{"model":"m","messages":[],"stream":true}`))
	f.Add([]byte(`{"model":"m","messages":[{"role":"user","content":[{"type":"text","text":"hi"}]}],"tools":[{"type":"function","function":{"name":"f","parameters":{"type":"object"}}}]}`))
	f.Add([]byte(`{"model":"m","model":"n","messages":[]}`))
	f.Add([]byte(`not json`))
	reg, err := NewCatalog()
	if err != nil {
		f.Fatal(err)
	}
	c := New(reg.Registry, Options{})
	f.Fuzz(func(t *testing.T, body []byte) {
		p, _ := reg.Registry.Get("openai")
		creds := &Credentials{APIKey: "k", BaseURL: "http://127.0.0.1:9"}
		out, err := c.Prepare(p, "up", body, creds)
		if err != nil {
			return
		}
		defer out.Release()
		if out.URL == "" {
			t.Fatalf("accepted request with empty URL")
		}
		if !json.Valid(out.Body) {
			t.Fatalf("accepted request produced invalid JSON: %q", out.Body)
		}

	})
}

func FuzzDecodeSafety(f *testing.F) {
	f.Add([]byte(`{"model":"m","messages":[{"role":"user","content":"hi"}]}`))
	f.Add([]byte(`{"model":"m","messages":[{"role":"user","content":null}]}`))
	f.Add([]byte(`{"model":"m","messages":[{"role":"user","content":"\ud800"}]}`))
	f.Add([]byte(`{"model":"m","messages":[{"role":"user","content":"+1e999"}]}`))
	f.Add([]byte(`{"model":"m","messages":[],"tools":[{"type":"function","function":{"name":"f","arguments":"{}"}}]}`))
	f.Fuzz(func(t *testing.T, body []byte) {
		req, err := decodeChatRequest(body)
		if err != nil {
			return
		}
		if req == nil {
			t.Fatal("nil request without error")
		}
	})
}

func TestDuplicateTopLevelKeysRejected(t *testing.T) {
	reg, err := NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	c := New(reg.Registry, Options{})
	p, _ := reg.Registry.Get("openai")
	body := []byte(`{"model":"a","model":"b","messages":[{"role":"user","content":"x"}]}`)
	_, err = c.Prepare(p, "up", body, &Credentials{APIKey: "k", BaseURL: "http://127.0.0.1:9"})
	if err == nil || !strings.Contains(err.Error(), "duplicate top-level key") {
		t.Fatalf("err = %v, want duplicate-key rejection", err)
	}
}

func TestInvalidUnicodeAndAmbiguousNumbersDoNotPanic(t *testing.T) {
	reg, err := NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	c := New(reg.Registry, Options{})
	p, _ := reg.Registry.Get("anthropic")
	cases := [][]byte{
		[]byte("{\"model\":\"m\",\"messages\":[{\"role\":\"user\",\"content\":\"\xff\xfe\"}]}"),
		[]byte(`{"model":"m","messages":[{"role":"user","content":"\u0000\uD800"}]}`),
		[]byte(`{"model":"m","messages":[{"role":"user","content":"123456789012345678901234567890"}]}`),
	}
	for _, body := range cases {
		out, err := c.Prepare(p, "m", body, &Credentials{APIKey: "k", BaseURL: "http://127.0.0.1:9"})
		if err != nil {
			continue
		}
		if !json.Valid(out.Body) {
			t.Fatalf("invalid outbound JSON for input %q", body)
		}
		out.Release()
	}
}

func TestNoUnexpectedEndpointFromClientBytes(t *testing.T) {
	reg, err := NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	c := New(reg.Registry, Options{})
	p, _ := reg.Registry.Get("vllm")
	body := []byte(`{"model":"m","messages":[{"role":"user","content":"x"}],"base_url":"https://evil.example"}`)
	_, err = c.Prepare(p, "m", body, &Credentials{APIKey: "k"})
	if err == nil || !strings.Contains(err.Error(), "no base url") {
		t.Fatalf("err = %v, want fail-fast, no redirect", err)
	}
	_ = http.MethodPost
}
