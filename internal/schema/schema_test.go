package schema

import (
	"strings"
	"testing"
)

func valid(t *testing.T, sc *Schema, input string) {
	t.Helper()
	vs, err := sc.ValidateJSON([]byte(input))
	if err != nil {
		t.Fatalf("decode %s: %v", input, err)
	}
	if len(vs) != 0 {
		t.Fatalf("expected valid, got %v", vs)
	}
}

func invalid(t *testing.T, sc *Schema, input, code string) []Violation {
	t.Helper()
	vs, err := sc.ValidateJSON([]byte(input))
	if err != nil {
		t.Fatalf("decode %s: %v", input, err)
	}
	for _, v := range vs {
		if v.Code == code {
			return vs
		}
	}
	t.Fatalf("expected %s, got %v", code, vs)
	return nil
}

func TestSchemaObject(t *testing.T) {
	sc := MustCompile(`{
		"type":"object",
		"properties":{
			"path":{"type":"string","minLength":1,"maxLength":10,"pattern":"^[a-z/]+\\.go$"},
			"line":{"type":"integer","minimum":1,"maximum":100},
			"ratio":{"type":"number","exclusiveMinimum":0},
			"mode":{"enum":["read","write"]},
			"tags":{"type":"array","items":{"type":"string"},"minItems":1,"uniqueItems":true},
			"nested":{"type":"object","properties":{"ok":{"type":"boolean"}},"required":["ok"],"additionalProperties":false}
		},
		"required":["path","line"],
		"additionalProperties":false
	}`)
	valid(t, sc, `{"path":"a/b.go","line":3,"ratio":0.5,"mode":"read","tags":["a","b"],"nested":{"ok":true}}`)
	invalid(t, sc, `{"path":"a/b.go"}`, "schema_required")
	invalid(t, sc, `{"path":"A.B","line":1}`, "schema_pattern")
	invalid(t, sc, `{"path":"","line":1}`, "schema_min_length")
	invalid(t, sc, `{"path":"a","line":1.5}`, "schema_type")
	invalid(t, sc, `{"path":"a","line":0}`, "schema_minimum")
	invalid(t, sc, `{"path":"a","line":101}`, "schema_maximum")
	invalid(t, sc, `{"path":"a","line":1,"ratio":0}`, "schema_exclusive_minimum")
	invalid(t, sc, `{"path":"a","line":1,"mode":"delete"}`, "schema_enum")
	invalid(t, sc, `{"path":"a","line":1,"tags":["a","a"]}`, "schema_unique")
	invalid(t, sc, `{"path":"a","line":1,"nested":{}}`, "schema_required")
	invalid(t, sc, `{"path":"a","line":1,"nested":{"ok":true,"x":1}}`, "schema_additional")
	invalid(t, sc, `{"path":"a","line":1,"extra":1}`, "schema_additional")
	invalid(t, sc, `{"path":"a","line":1,"tags":[]}`, "schema_min_items")
	invalid(t, sc, `{"path":"a","line":1,"tags":[1]}`, "schema_type")
}

func TestSchemaUnionAndComposition(t *testing.T) {
	sc := MustCompile(`{
		"type":"object",
		"properties":{
			"v":{"anyOf":[{"type":"string"},{"type":"integer"}]},
			"w":{"oneOf":[{"type":"string","maxLength":3},{"type":"string","minLength":4}]},
			"x":{"allOf":[{"type":"string"},{"minLength":2}]},
			"y":{"not":{"type":"string"}},
			"z":{"const":"fixed"}
		}
	}`)
	valid(t, sc, `{"v":"a","w":"ab","x":"ab","y":1,"z":"fixed"}`)
	valid(t, sc, `{"v":2,"w":"abcd","x":"ab","y":false,"z":"fixed"}`)
	invalid(t, sc, `{"v":true}`, "schema_any_of")
	invalid(t, sc, `{"w":5}`, "schema_one_of")
	invalid(t, sc, `{"x":"a"}`, "schema_min_length")
	invalid(t, sc, `{"y":"s"}`, "schema_not")
	invalid(t, sc, `{"z":"other"}`, "schema_const")
}

func TestSchemaRef(t *testing.T) {
	sc := MustCompile(`{
		"type":"object",
		"$defs":{"point":{"type":"object","properties":{"x":{"type":"number"},"y":{"type":"number"}},"required":["x","y"],"additionalProperties":false}},
		"properties":{"p":{"$ref":"#/$defs/point"}},
		"required":["p"]
	}`)
	valid(t, sc, `{"p":{"x":1,"y":2}}`)
	invalid(t, sc, `{"p":{"x":1}}`, "schema_required")
	bad := MustCompile(`{"$ref":"#/$defs/missing"}`)
	vs, err := bad.ValidateJSON([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(vs) == 0 || vs[0].Code != "schema_ref_unresolved" {
		t.Fatalf("got %v", vs)
	}
}

func TestSchemaDuplicateKeysRejected(t *testing.T) {
	sc := MustCompile(`{"type":"object"}`)
	if _, err := sc.ValidateJSON([]byte(`{"a":1,"a":2}`)); err == nil {
		t.Fatal("duplicate keys accepted")
	}
}

func TestSchemaWarnings(t *testing.T) {
	sc := MustCompile(`{"type":"object","dependentRequired":{"a":["b"]}}`)
	if len(sc.Warnings) == 0 || !strings.Contains(sc.Warnings[0], "dependentRequired") {
		t.Fatalf("warnings=%v", sc.Warnings)
	}
}

func TestSchemaBoolean(t *testing.T) {
	tr := MustCompile(`true`)
	if vs := tr.ValidateJSON2(t, `{"a":1}`); len(vs) != 0 {
		t.Fatalf("true schema rejected: %v", vs)
	}
	fa := MustCompile(`false`)
	if vs := fa.ValidateJSON2(t, `1`); len(vs) == 0 || vs[0].Code != "schema_false" {
		t.Fatalf("false schema accepted: %v", vs)
	}
}

func (s *Schema) ValidateJSON2(t *testing.T, in string) []Violation {
	t.Helper()
	vs, err := s.ValidateJSON([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	return vs
}

func TestSchemaIntegerFloat(t *testing.T) {
	sc := MustCompile(`{"type":"integer"}`)
	valid(t, sc, `1`)
	valid(t, sc, `1.0`)
	invalid(t, sc, `1.5`, "schema_type")
}
