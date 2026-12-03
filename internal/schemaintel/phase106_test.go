package schemaintel

import (
	"testing"

	"github.com/yashlabs-opensource/baton/internal/schema"
)

func TestPhase106RefSiblingSurvivesTransformation(t *testing.T) {
	params := `{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","properties":{"o":{"$ref":"#/$defs/A","required":["y"]}},"additionalProperties":false,"$defs":{"A":{"type":"object","properties":{"x":{"type":"string"}}}}}`
	body := []byte(`{"model":"qwen2.5-7b-instruct-awq","messages":[],"tool_choice":"auto","tools":[{"type":"function","function":{"name":"f","parameters":` + params + `}}]}`)
	sc, err := schema.Compile([]byte(params))
	if err != nil {
		t.Fatal(err)
	}
	out, d := Apply(profile(t), body, map[string]*schema.Schema{"f": sc})
	if !d.Applied {
		t.Fatalf("expected transformation, got %+v", d)
	}
	if len(sc.Warnings) != 0 || !sc.RootRejectsAdditionalProperties() {
		t.Fatalf("unexpected gate inputs: warnings=%v root=%v", sc.Warnings, sc.RootRejectsAdditionalProperties())
	}
	if vs, _ := sc.ValidateJSON([]byte(`{"o":{"x":"ok","y":true}}`)); len(vs) != 0 {
		t.Fatalf("valid instance rejected: %v", vs)
	}
	if vs, _ := sc.ValidateJSON([]byte(`{"o":{"x":"ok"}}`)); len(vs) == 0 {
		t.Fatal("sibling required was not enforced")
	}
	if len(out) >= len(body) {
		t.Fatal("transformation did not remove bytes")
	}
}
