package compat

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestGeminiNullableFollowsValidatorDialect(t *testing.T) {
	src := `{"type":"object","properties":{"a":{"type":"string","nullable":true},"b":{"type":"integer","nullable":false},"c":{"anyOf":[{"type":"string"},{"type":"null"}]}}}`
	// json_schema: source nullable is an annotation the validator ignores, so
	// Gemini must not see it; the translator's own null-union rewrite stays.
	r, err := translateGeminiSchemaDialect(json.RawMessage(src), "t", geminiExactOnly, false)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]map[string]map[string]any
	_ = json.Unmarshal(r.Schema, &got)
	p := got["properties"]
	if _, ok := p["a"]["nullable"]; ok {
		t.Fatalf("json_schema dialect kept source nullable: %s", r.Schema)
	}
	if _, ok := p["b"]["nullable"]; ok {
		t.Fatalf("nullable:false kept: %s", r.Schema)
	}
	if p["c"]["nullable"] != true {
		t.Fatalf("translator-produced nullable lost: %s", r.Schema)
	}
	drops := 0
	for _, c := range r.Changes {
		if c.Kind == "drop_nullable_annotation_json_schema" {
			if !c.Exact {
				t.Fatal("drop must be exact under json_schema")
			}
			drops++
		}
	}
	if drops != 2 {
		t.Fatalf("expected 2 recorded drops, got %d: %+v", drops, r.Changes)
	}
	// openapi: same meaning on both sides, nullable:true passes through.
	r2, err := translateGeminiSchemaDialect(json.RawMessage(src), "t", geminiExactOnly, true)
	if err != nil {
		t.Fatal(err)
	}
	got = nil
	_ = json.Unmarshal(r2.Schema, &got)
	if got["properties"]["a"]["nullable"] != true || got["properties"]["c"]["nullable"] != true {
		t.Fatalf("openapi dialect: %s", r2.Schema)
	}
	if _, ok := got["properties"]["b"]["nullable"]; ok {
		t.Fatalf("openapi dialect kept nullable:false: %s", r2.Schema)
	}
	// A property named "nullable" is a name, not a keyword.
	r3, err := translateGeminiSchemaDialect(json.RawMessage(`{"type":"object","properties":{"nullable":{"type":"boolean"}}}`), "t", geminiExactOnly, false)
	if err != nil || !strings.Contains(string(r3.Schema), `"nullable":{"type":"boolean"}`) {
		t.Fatalf("property named nullable altered: %s %v", r3.Schema, err)
	}
}
