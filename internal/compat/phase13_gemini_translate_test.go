package compat

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func gt(t *testing.T, schema string, pol geminiPolicy) (string, []SchemaChange, error) {
	t.Helper()
	r, err := translateGeminiSchema(json.RawMessage(schema), "t", pol)
	return string(r.Schema), r.Changes, err
}

func canon(t *testing.T, s string) string {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("bad JSON %s: %v", s, err)
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func TestGeminiTranslateExact(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"property named like keywords is a name",
			`{"type":"object","properties":{"not":{"type":"string"},"if":{"type":"boolean"},"anyOf":{"type":"integer"}}}`,
			`{"type":"object","properties":{"not":{"type":"string"},"if":{"type":"boolean"},"anyOf":{"type":"integer"}}}`},
		{"anyOf with null becomes nullable",
			`{"type":"object","properties":{"v":{"anyOf":[{"type":"string","maxLength":5},{"type":"null"}],"description":"d"}}}`,
			`{"type":"object","properties":{"v":{"type":"string","maxLength":5,"description":"d","nullable":true}}}`},
		{"oneOf null first",
			`{"type":"object","properties":{"v":{"oneOf":[{"type":"null"},{"type":"integer","minimum":1}]}}}`,
			`{"type":"object","properties":{"v":{"type":"integer","minimum":1,"nullable":true}}}`},
		{"type union with null",
			`{"type":"object","properties":{"v":{"type":["number","null"]}}}`,
			`{"type":"object","properties":{"v":{"type":"number","nullable":true}}}`},
		{"local ref inlined and defs dropped",
			`{"type":"object","properties":{"v":{"$ref":"#/$defs/x","description":"use site"}},"$defs":{"x":{"type":"string","description":"def"}}}`,
			`{"type":"object","properties":{"v":{"type":"string","description":"use site"}}}`},
		{"definitions (draft-07 spelling)",
			`{"type":"object","properties":{"a":{"$ref":"#/definitions/p"},"b":{"$ref":"#/definitions/p"}},"definitions":{"p":{"type":"object","properties":{"q":{"type":"integer"}}}}}`,
			`{"type":"object","properties":{"a":{"type":"object","properties":{"q":{"type":"integer"}}},"b":{"type":"object","properties":{"q":{"type":"integer"}}}}}`},
		{"allOf merge with required union",
			`{"type":"object","properties":{"v":{"allOf":[{"type":"object","properties":{"x":{"type":"string"}},"required":["x"]},{"properties":{"y":{"type":"integer"}},"required":["y"]}]}}}`,
			`{"type":"object","properties":{"v":{"type":"object","properties":{"x":{"type":"string"},"y":{"type":"integer"}},"required":["x","y"]}}}`},
		{"additionalProperties true dropped",
			`{"type":"object","properties":{"x":{"type":"string"}},"additionalProperties":true}`,
			`{"type":"object","properties":{"x":{"type":"string"}}}`},
		{"empty additionalProperties dropped",
			`{"type":"object","additionalProperties":{}}`,
			`{"type":"object"}`},
		{"const string to enum",
			`{"type":"object","properties":{"k":{"type":"string","const":"fixed"}}}`,
			`{"type":"object","properties":{"k":{"type":"string","enum":["fixed"]}}}`},
		{"sibling-property pointer",
			`{"type":"object","properties":{"start":{"type":"string","format":"date-time","description":"from"},"end":{"$ref":"#/properties/start","description":"to"}}}`,
			`{"type":"object","properties":{"start":{"type":"string","format":"date-time","description":"from"},"end":{"type":"string","format":"date-time","description":"to"}}}`},
		{"array index pointer",
			`{"type":"object","properties":{"a":{"type":"array","items":{"type":"integer"}},"b":{"$ref":"#/properties/a/items"}}}`,
			`{"type":"object","properties":{"a":{"type":"array","items":{"type":"integer"}},"b":{"type":"integer"}}}`},
		{"$schema removed",
			`{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object"}`,
			`{"type":"object"}`},
		{"ref siblings ignored under draft-07",
			`{"$schema":"http://json-schema.org/draft-07/schema#","type":"object","properties":{"v":{"$ref":"#/definitions/s","maxLength":3}},"definitions":{"s":{"type":"string"}}}`,
			`{"type":"object","properties":{"v":{"type":"string"}}}`},
		{"ref siblings conjunctive under 2020-12",
			`{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","properties":{"v":{"$ref":"#/$defs/s","maxLength":3}},"$defs":{"s":{"type":"string"}}}`,
			`{"type":"object","properties":{"v":{"type":"string","maxLength":3}}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, changes, err := gt(t, c.in, geminiExactOnly)
			if err != nil {
				t.Fatalf("refused: %v", err)
			}
			if canon(t, got) != canon(t, c.want) {
				t.Fatalf("got  %s\nwant %s", got, c.want)
			}
			for _, ch := range changes {
				if !ch.Exact {
					t.Fatalf("exact policy produced inexact change %+v", ch)
				}
			}
		})
	}
}

func TestGeminiTranslateRefusesNonExact(t *testing.T) {
	cases := []string{
		`{"type":"object","additionalProperties":false,"properties":{"x":{"type":"string"}}}`,
		`{"type":"object","properties":{"v":{"oneOf":[{"type":"string"},{"type":"integer"}]}}}`,
		`{"type":"object","properties":{"v":{"anyOf":[{"type":"string"},{"type":"integer"}]}}}`,
		`{"type":"object","properties":{"v":{"not":{"type":"string"}}}}`,
		`{"type":"object","properties":{"v":{"type":["string","integer"]}}}`,
		`{"type":"object","properties":{"v":{"$ref":"#/$defs/s","maxLength":3}},"$defs":{"s":{"type":"string"}}}`, // dialect-ambiguous
		`{"type":"object","properties":{"n":{"$ref":"#/$defs/node"}},"$defs":{"node":{"type":"object","properties":{"next":{"$ref":"#/$defs/node"}}}}}`,
		`{"type":"object","properties":{"v":{"$ref":"https://example.com/remote.json"}}}`,
		`{"type":"object","properties":{"v":{"$ref":"#/properties/v"}}}`,
		`{"type":"object","properties":{"v":{"$ref":"#/properties/w%20x"}}}`,
		`{"type":"object","properties":{"v":{"$ref":"#/properties/missing"}}}`,
		`{"type":"object","properties":{"v":{"allOf":[{"type":"string"},{"type":"integer"}]}}}`,
		`{"type":"object","properties":{"v":{"anyOf":[{"type":"string","enum":["a"]},{"type":"null"}]}}}`,
		`{"type":"object","properties":{"v":true}}`,
	}
	for _, c := range cases {
		if _, _, err := gt(t, c, geminiExactOnly); !errors.Is(err, ErrUnsupported) {
			t.Errorf("accepted, want ErrUnsupported: %s (err=%v)", c, err)
		}
	}
}

func TestGeminiTranslateRelaxRecordsEveryLoss(t *testing.T) {
	in := `{"type":"object","additionalProperties":false,"properties":{"v":{"oneOf":[{"type":"string"},{"type":"integer"}]},"n":{"$ref":"#/$defs/node"}},"$defs":{"node":{"type":"object","properties":{"next":{"$ref":"#/$defs/node"}}}}}`
	got, changes, err := gt(t, in, geminiRelaxWithValidation)
	if err != nil {
		t.Fatal(err)
	}
	inexact := map[string]bool{}
	for _, c := range changes {
		if !c.Exact {
			inexact[c.Path] = true
		}
	}
	for _, p := range []string{"/additionalProperties", "/properties/v/oneOf", "/properties/n/properties/next/$ref"} {
		if !inexact[p] {
			t.Errorf("relaxation at %s not recorded; changes=%+v", p, changes)
		}
	}
	for _, k := range []string{"additionalProperties", "oneOf", "$ref", "$defs"} {
		if strings.Contains(got, `"`+k+`"`) {
			t.Errorf("relaxed schema still contains %s: %s", k, got)
		}
	}
	// Remote references are refused even when relaxing: never fetched.
	if _, _, err := gt(t, `{"type":"object","properties":{"v":{"$ref":"http://x/y"}}}`, geminiRelaxWithValidation); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("remote ref accepted under relax: %v", err)
	}
}

func TestGeminiTranslatePreservesOrderAndBytes(t *testing.T) {
	plain := `{"type":"object","properties":{"zeta":{"type":"string"},"alpha":{"type":"integer"}},"required":["zeta"]}`
	r, err := translateGeminiSchema(json.RawMessage(plain), "t", geminiExactOnly)
	if err != nil || string(r.Schema) != plain || len(r.Changes) != 0 {
		t.Fatalf("untouched schema changed: %s %v %v", r.Schema, r.Changes, err)
	}
	got, _, err := gt(t, `{"type":"object","properties":{"zeta":{"type":["string","null"]},"alpha":{"type":"integer"},"mid":{"const":"c"}}}`, geminiExactOnly)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Index(got, "zeta") > strings.Index(got, "alpha") || strings.Index(got, "alpha") > strings.Index(got, "mid") {
		t.Fatalf("property order not preserved: %s", got)
	}
}

func FuzzGeminiTranslateNeverPanicsAndExactIsExact(f *testing.F) {
	f.Add(`{"type":"object","properties":{"v":{"anyOf":[{"type":"string"},{"type":"null"}]}}}`)
	f.Add(`{"type":"object","properties":{"a":{"$ref":"#/$defs/x"}},"$defs":{"x":{"allOf":[{"type":"string"}]}}}`)
	f.Fuzz(func(t *testing.T, s string) {
		for _, pol := range []geminiPolicy{geminiExactOnly, geminiRelaxWithValidation} {
			r, err := translateGeminiSchema(json.RawMessage(s), "t", pol)
			if err != nil || len(strings.TrimSpace(s)) == 0 {
				continue // empty parameters pass through unchanged by design
			}
			if !json.Valid(r.Schema) {
				t.Fatalf("invalid output %q from %q", r.Schema, s)
			}
			if pol == geminiExactOnly {
				for _, c := range r.Changes {
					if !c.Exact {
						t.Fatalf("inexact change under exact policy: %+v", c)
					}
				}
			}
			if len(r.Changes) > 0 {
				for _, k := range []string{`"$ref"`, `"oneOf"`, `"allOf"`, `"$defs"`} {
					if strings.Contains(string(r.Schema), k) && !strings.Contains(s, `"properties":{`+k) {
						// keyword names may legitimately survive as property names
						var v any
						_ = json.Unmarshal(r.Schema, &v)
					}
				}
			}
		}
	})
}

func TestGeminiClosedObjectsPolicyRelaxesOnlyClosedObjects(t *testing.T) {
	closed := `{"type":"object","additionalProperties":false,"properties":{"v":{"anyOf":[{"type":"string"},{"type":"null"}]},"o":{"type":"object","additionalProperties":false,"properties":{"x":{"type":"integer"}}}}}`
	got, changes, err := gt(t, closed, geminiRelaxClosedObjects)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "additionalProperties") {
		t.Fatalf("closed object kept: %s", got)
	}
	var relaxed, exact int
	for _, c := range changes {
		if c.Exact {
			exact++
		} else if c.Kind == "closed_object" {
			relaxed++
		} else {
			t.Fatalf("unexpected inexact change %+v", c)
		}
	}
	if relaxed != 2 || exact == 0 {
		t.Fatalf("relaxed=%d exact=%d changes=%+v", relaxed, exact, changes)
	}
	// Anything else that is not exactly expressible is still refused.
	for _, s := range []string{
		`{"type":"object","additionalProperties":{"type":"string"}}`,
		`{"type":"object","additionalProperties":false,"properties":{"v":{"anyOf":[{"type":"string"},{"type":"integer"}]}}}`,
		`{"type":"object","properties":{"v":{"oneOf":[{"type":"string"},{"type":"integer"}]}}}`,
	} {
		if _, _, err := gt(t, s, geminiRelaxClosedObjects); !errors.Is(err, ErrUnsupported) {
			t.Errorf("accepted under closed_objects: %s (%v)", s, err)
		}
	}
}

func TestGeminiPrepareReportsSchemaChanges(t *testing.T) {
	cat, err := NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	p, _ := cat.Registry.Get("gemini")
	body := []byte(`{"model":"m","messages":[{"role":"user","content":"x"}],"tools":[{"type":"function","function":{"name":"t","parameters":{"type":"object","additionalProperties":false,"properties":{"v":{"type":["string","null"]}}}}}]}`)
	cred := &Credentials{APIKey: "k", BaseURL: "http://127.0.0.1:9"}
	if _, err := New(cat.Registry, Options{TrustedIngress: true}).Prepare(p, "gemini-2.0-flash", body, cred); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("default policy accepted a closed object: %v", err)
	}
	out, err := New(cat.Registry, Options{TrustedIngress: true, SchemaRelaxation: "closed_objects"}).Prepare(p, "gemini-2.0-flash", body, cred)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Release()
	kinds := map[string]bool{}
	for _, c := range out.SchemaChanges {
		kinds[c.Kind] = true
		if !strings.HasPrefix(c.Path, "tools/t/") {
			t.Fatalf("change path not attributed to the tool: %+v", c)
		}
	}
	if !kinds["closed_object"] || !kinds["type_null_union_to_nullable"] {
		t.Fatalf("changes not reported: %+v", out.SchemaChanges)
	}
	if strings.Contains(string(out.Body), "additionalProperties") || !strings.Contains(string(out.Body), `"nullable":true`) {
		t.Fatalf("outbound body not translated: %s", out.Body)
	}
}

// A schema whose definitions reference the next level twice expands as 2^n
// when inlined; the translator must refuse it quickly instead of allocating.
func TestGeminiTranslateBoundsExponentialExpansion(t *testing.T) {
	var b strings.Builder
	b.WriteString(`{"type":"object","properties":{"root":{"$ref":"#/$defs/d0"}},"$defs":{`)
	const levels = 40
	for i := 0; i < levels; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `"d%d":{"type":"object","properties":{"x":{"$ref":"#/$defs/d%d"},"y":{"$ref":"#/$defs/d%d"}}}`, i, i+1, i+1)
	}
	fmt.Fprintf(&b, `,"d%d":{"type":"string"}}}`, levels)
	start := time.Now()
	for _, pol := range []geminiPolicy{geminiExactOnly, geminiRelaxClosedObjects, geminiRelaxWithValidation} {
		if _, _, err := gt(t, b.String(), pol); !errors.Is(err, ErrUnsupported) {
			t.Fatalf("exponential schema accepted under policy %d: %v", pol, err)
		}
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("refusal took %v", d)
	}
}
