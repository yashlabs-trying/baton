package compat

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestGeminiSchemaStrictPolicy(t *testing.T) {
	ok := json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`)
	got, err := cleanSchema(ok, "get_weather")
	if err != nil || string(got) != string(ok) {
		t.Fatalf("simple schema changed: %s %v", got, err)
	}
	meta := json.RawMessage(`{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","properties":{"x":{"type":"string"}}}`)
	got, err = cleanSchema(meta, "t")
	if err != nil || strings.Contains(string(got), "$schema") {
		t.Fatalf("$schema not removed: %s %v", got, err)
	}
	cases := []string{
		`{"type":"object","properties":{"v":{"oneOf":[{"type":"string"},{"type":"integer"}]}}}`,
		`{"type":"object","properties":{"v":{"anyOf":[{"type":"string"},{"type":"integer"}]}}}`,
		`{"type":"object","properties":{"v":{"allOf":[{"type":"object"},{"required":["x"]}]}}}`,
		`{"type":"object","additionalProperties":{"type":"string"}}`,
		`{"type":"object","properties":{"v":{"$ref":"#/$defs/x"}},"$defs":{"x":{"type":"string"}}}`,
	}
	for _, c := range cases {
		if _, err := cleanSchema(json.RawMessage(c), "t"); !errors.Is(err, ErrUnsupported) {
			t.Errorf("schema accepted, want ErrUnsupported: %s (%v)", c, err)
		}
	}
}

func TestGeminiPrepareRejectsUnsupportedSchema(t *testing.T) {
	cat, err := NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	p, _ := cat.Registry.Get("gemini")
	c := New(cat.Registry, Options{TrustedIngress: true})
	body := []byte(`{"model":"m","messages":[{"role":"user","content":"x"}],"tools":[{"type":"function","function":{"name":"t","parameters":{"type":"object","properties":{"v":{"oneOf":[{"type":"string"},{"type":"integer"}]}}}}}]}`)
	_, err = c.Prepare(p, "gemini-2.0-flash", body, &Credentials{APIKey: "k", BaseURL: "http://127.0.0.1:9"})
	if !errors.Is(err, ErrUnsupported) {
		t.Fatalf("err = %v, want ErrUnsupported", err)
	}
}
