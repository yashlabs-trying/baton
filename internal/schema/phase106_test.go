package schema

import "testing"

func TestPhase106RefSiblingRequired2020(t *testing.T) {
	sc := MustCompile(`{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","properties":{"o":{"$ref":"#/$defs/A","required":["y"]}},"additionalProperties":false,"$defs":{"A":{"type":"object","properties":{"x":{"type":"string"}}}}}`)
	valid := []byte(`{"o":{"x":"ok","y":true}}`)
	invalid := []byte(`{"o":{"x":"ok"}}`)
	if vs, err := sc.ValidateJSON(valid); err != nil || len(vs) != 0 {
		t.Fatalf("valid instance rejected: %v %v", err, vs)
	}
	if vs, err := sc.ValidateJSON(invalid); err != nil || len(vs) == 0 {
		t.Fatalf("sibling required was not enforced: %v %v", err, vs)
	}
}

func TestPhase106Draft7RefSiblingsIgnored(t *testing.T) {
	sc := MustCompile(`{"$schema":"http://json-schema.org/draft-07/schema#","$defs":{"A":{"type":"object","properties":{"x":{"type":"string"}}}},"type":"object","properties":{"o":{"$ref":"#/$defs/A","type":"string"}},"additionalProperties":false}`)
	if vs, err := sc.ValidateJSON([]byte(`{"o":{"x":"ok"}}`)); err != nil || len(vs) != 0 {
		t.Fatalf("draft-07 sibling should be ignored: %v %v", err, vs)
	}
}

func TestPhase106NestedDefsDoNotCollide(t *testing.T) {
	sc := MustCompile(`{"$schema":"https://json-schema.org/draft/2020-12/schema","$defs":{"A":{"type":"object","properties":{"v":{"type":"string"}},"additionalProperties":false}},"type":"object","properties":{"one":{"$ref":"#/$defs/A"},"two":{"type":"object","properties":{},"$defs":{"A":{"type":"integer"}}}},"additionalProperties":false}`)
	if vs, err := sc.ValidateJSON([]byte(`{"one":{"v":"ok"},"two":{}}`)); err != nil || len(vs) != 0 {
		t.Fatalf("root definition was shadowed: %v %v", err, vs)
	}
	if vs, err := sc.ValidateJSON([]byte(`{"one":7,"two":{}}`)); err != nil || len(vs) == 0 {
		t.Fatalf("root definition type was not enforced: %v %v", err, vs)
	}
}

func TestPhase106UnsupportedDialectRejected(t *testing.T) {
	if _, err := Compile([]byte(`{"$schema":"https://json-schema.org/draft/04/schema#","type":"object"}`)); err == nil {
		t.Fatal("unsupported dialect was accepted")
	}
}

func TestPhase106RemoteReferenceIsExplicitlyUnsupported(t *testing.T) {
	sc := MustCompile(`{"type":"object","properties":{"x":{"$ref":"https://example.invalid/schema.json"}},"additionalProperties":false}`)
	if len(sc.Warnings) == 0 {
		t.Fatal("remote reference produced no unsupported warning")
	}
	if vs, err := sc.ValidateJSON([]byte(`{"x":1}`)); err != nil || len(vs) == 0 {
		t.Fatalf("remote reference did not fail closed: %v %v", err, vs)
	}
}
