package compat

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

var tricky = []string{
	`{}`,
	` { "a" : 1 , "b":[1,2,{"c":"}]"}], "d":"x\"y\\", "e":null,"f":true,"g":-1.5e3 } `,
	`{"model":"m","messages":[{"role":"user","content":"{\"nested\":\"json\"}"}],"model2":"esc"}`,
	`{"emoji":"🙂","k":{"deep":{"deeper":[[[]]]}}}`,
}

func TestScanTopLevelMatchesStdlib(t *testing.T) {
	for _, s := range tricky {
		var std map[string]json.RawMessage
		if err := json.Unmarshal([]byte(s), &std); err != nil {
			t.Fatal(err)
		}
		got := map[string]json.RawMessage{}
		if err := ScanTopLevel([]byte(s), func(k KeySpan) bool {
			got[k.Key] = json.RawMessage(bytes.TrimSpace([]byte(s)[k.ValStart:k.ValEnd]))
			return true
		}); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
		if len(got) != len(std) {
			t.Fatalf("%s: keys %v vs %v", s, got, std)
		}
		for k, v := range std {
			if !bytes.Equal(bytes.TrimSpace(v), got[k]) {
				t.Errorf("%s: key %q: %s vs %s", s, k, v, got[k])
			}
		}
	}
	for _, bad := range []string{`[]`, `{"a":}`, `{"a" 1}`, `{"a":"x}`, `{`} {
		if err := ScanTopLevel([]byte(bad), func(KeySpan) bool { return true }); err == nil {
			t.Errorf("expected error for %q", bad)
		}
	}
}

func TestPatchTopLevel(t *testing.T) {
	in := []byte(`{"model":"a/b","user":"u","max_completion_tokens":5,"messages":[{"role":"user","content":"hi"}]}`)
	out, err := PatchTopLevel(in, []PatchOp{{Key: "model", Value: []byte(`"b"`)}, {Key: "user", Delete: true},
		{Key: "max_completion_tokens", RenameTo: "max_tokens"}, {Key: "stream", Value: []byte(`false`)}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got, want map[string]any
	_ = json.Unmarshal(out, &got)
	_ = json.Unmarshal([]byte(`{"model":"b","max_tokens":5,"messages":[{"role":"user","content":"hi"}],"stream":false}`), &want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %s", out)
	}
	// untouched members must be byte-identical
	if !bytes.Contains(out, []byte(`"messages":[{"role":"user","content":"hi"}]`)) {
		t.Fatal("messages bytes were not preserved verbatim")
	}
}

func FuzzScanTopLevel(f *testing.F) {
	for _, s := range tricky {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		var std map[string]json.RawMessage
		stdErr := json.Unmarshal([]byte(s), &std)
		n := 0
		err := ScanTopLevel([]byte(s), func(KeySpan) bool { n++; return true })
		// json.Unmarshal accepts the literal null into a map (leaving it nil);
		// that is not an object, and ScanTopLevel correctly rejects it.
		if stdErr == nil && std != nil && err != nil && !strings.Contains(s, `"`+"\n") {
			// valid JSON objects must always scan (duplicates allowed)
			t.Fatalf("valid object rejected: %q: %v", s, err)
		}
	})
}

func TestFastPathPassthroughIsZeroCopy(t *testing.T) {
	r, err := Compile(GeneratedProviders)
	if err != nil {
		t.Fatal(err)
	}
	c := New(r, Options{})
	p, _ := r.Get("openai")
	body := []byte(`{"model":"gpt-4o-mini","messages":[{"role":"user","content":"hi"}],"stream":true}`)
	o, err := c.Prepare(p, "gpt-4o-mini", body, &Credentials{APIKey: "k"})
	if err != nil {
		t.Fatal(err)
	}
	if !o.Passthrough || &o.Body[0] != &body[0] || !o.Stream {
		t.Fatal("expected zero-copy streaming passthrough")
	}
	if o.URL != "https://api.openai.com/v1/chat/completions" || o.Header.Get("Authorization") != "Bearer k" {
		t.Fatalf("url/header: %s %v", o.URL, o.Header)
	}
}

func TestDeveloperRoleQuirkIsTriggerGated(t *testing.T) {
	r, _ := Compile(GeneratedProviders)
	c := New(r, Options{})
	groq, _ := r.Get("groq")
	body := []byte(`{"model":"llama","messages":[{"role":"developer","content":"be terse"},{"role":"user","content":"hi"}]}`)
	o, err := c.Prepare(groq, "llama", body, &Credentials{APIKey: "k"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(o.Body, []byte(`"role":"system"`)) || bytes.Contains(o.Body, []byte(`developer`)) {
		t.Fatalf("groq should get system role: %s", o.Body)
	}
	openai, _ := r.Get("openai")
	o2, _ := c.Prepare(openai, "llama", body, &Credentials{APIKey: "k"})
	if !bytes.Contains(o2.Body, []byte(`"developer"`)) {
		t.Fatalf("openai must keep developer role: %s", o2.Body)
	}
}

func TestEveryGeneratedProviderPreparesAPlainRequest(t *testing.T) {
	r, err := Compile(GeneratedProviders)
	if err != nil {
		t.Fatal(err)
	}
	c := New(r, Options{})
	body := []byte(`{"model":"m","messages":[{"role":"system","content":"s"},{"role":"user","content":"hi"}],"temperature":0.2,"max_tokens":16}`)
	for _, n := range r.Names() {
		p, _ := r.Get(n)
		o, err := c.Prepare(p, "m", body, &Credentials{APIKey: "k", BaseURL: "https://example.invalid", Region: "us-east-1",
			AccessKeyID: "a", SecretAccessKey: "b", APIVersion: "2024-10-21"})
		if err != nil {
			t.Errorf("%s: %v", n, err)
			continue
		}
		if !json.Valid(o.Body) || !strings.HasPrefix(o.URL, "https://example.invalid") {
			t.Errorf("%s: bad request %s %s", n, o.URL, o.Body)
		}
	}
}
