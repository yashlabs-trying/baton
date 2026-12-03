package schema

import (
	"strings"
	"testing"
)

func TestUnenforcedClassification(t *testing.T) {
	cases := []struct {
		name       string
		schema     string
		unenforced bool
	}{
		{"supported", `{"type":"object","properties":{"a":{"type":"integer","minimum":1}},"required":["a"],"additionalProperties":false}`, false},
		{"annotations", `{"$id":"https://x/s","title":"T","description":"d","$comment":"c","examples":[1],"default":{},"deprecated":true,"readOnly":true,"format":"email","type":"object"}`, false},
		{"vendor keywords", `{"type":"object","x-order":1,"propertyOrdering":["a"],"$anchor":"a"}`, false},
		{"dependentRequired", `{"type":"object","dependentRequired":{"a":["b"]}}`, true},
		{"dependentSchemas", `{"type":"object","dependentSchemas":{"a":{"required":["b"]}}}`, true},
		{"unevaluatedProperties", `{"type":"object","unevaluatedProperties":false}`, true},
		{"nested unevaluated", `{"type":"object","properties":{"p":{"type":"object","unevaluatedProperties":false}}}`, true},
		{"if/then", `{"if":{"required":["a"]},"then":{"required":["b"]}}`, true},
		{"multipleOf", `{"type":"number","multipleOf":2}`, true},
		{"prefixItems", `{"type":"array","prefixItems":[{"type":"string"}]}`, true},
		{"remote ref", `{"$ref":"https://example.com/s.json"}`, true},
		{"unresolved pointer", `{"$ref":"#/properties/missing"}`, true},
		{"nested $id", `{"type":"object","properties":{"p":{"$id":"p.json","type":"string"}}}`, true},
		{"nested $schema", `{"type":"object","properties":{"p":{"$schema":"http://json-schema.org/draft-07/schema#"}}}`, true},
		{"dynamicRef", `{"$dynamicRef":"#meta"}`, true},
		{"supported local ref", `{"$defs":{"n":{"type":"integer"}},"properties":{"a":{"$ref":"#/$defs/n"}}}`, false},
		{"draft-07 definitions ref", `{"definitions":{"n":{"type":"integer"}},"properties":{"a":{"$ref":"#/definitions/n"}}}`, false},
		{"missing definition", `{"properties":{"a":{"$ref":"#/$defs/missing"}}}`, true},
		{"container mismatch", `{"$defs":{"n":{"type":"integer"}},"properties":{"a":{"$ref":"#/definitions/n"}}}`, true},
		{"ambiguous definition", `{"$defs":{"n":{"type":"integer"}},"definitions":{"n":{"type":"string"}}}`, true},
	}
	for _, c := range cases {
		s, err := Compile([]byte(c.schema))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := len(s.Unenforced) > 0; got != c.unenforced {
			t.Errorf("%s: unenforced=%v (%v), want %v", c.name, got, s.Unenforced, c.unenforced)
		}
		for _, u := range s.Unenforced {
			if !containsString(s.Warnings, u) {
				t.Errorf("%s: unenforced %q missing from warnings", c.name, u)
			}
		}
	}
}

func containsString(xs []string, s string) bool {
	for _, x := range xs {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}
