package schema

import "testing"

func TestLocalPointerRefs(t *testing.T) {
	cases := []struct {
		schema, inst string
		valid        bool
	}{
		{`{"type":"object","properties":{"start":{"type":"string","format":"date"},"end":{"$ref":"#/properties/start"}}}`, `{"start":"a","end":"b"}`, true},
		{`{"type":"object","properties":{"start":{"type":"string"},"end":{"$ref":"#/properties/start"}}}`, `{"end":5}`, false},
		{`{"type":"object","properties":{"a":{"anyOf":[{"type":"integer"},{"type":"string"}]},"b":{"$ref":"#/properties/a/anyOf/0"}}}`, `{"b":3}`, true},
		{`{"type":"object","properties":{"a":{"anyOf":[{"type":"integer"},{"type":"string"}]},"b":{"$ref":"#/properties/a/anyOf/0"}}}`, `{"b":"x"}`, false},
		// self-referential tree through a pointer (not $defs)
		{`{"type":"object","properties":{"node":{"type":"object","properties":{"v":{"type":"integer"},"next":{"$ref":"#/properties/node"}}}}}`, `{"node":{"v":1,"next":{"v":2,"next":{"v":3}}}}`, true},
		{`{"type":"object","properties":{"node":{"type":"object","properties":{"v":{"type":"integer"},"next":{"$ref":"#/properties/node"}}}}}`, `{"node":{"v":1,"next":{"v":"x"}}}`, false},
		// escaped tokens
		{`{"type":"object","properties":{"a/b":{"type":"boolean"},"c":{"$ref":"#/properties/a~1b"}}}`, `{"c":true}`, true},
		// unresolved pointer fails closed
		{`{"type":"object","properties":{"c":{"$ref":"#/properties/missing"}}}`, `{"c":1}`, false},
	}
	for _, c := range cases {
		sc, err := Compile([]byte(c.schema))
		if err != nil {
			t.Fatalf("%s: %v", c.schema, err)
		}
		v, err := sc.ValidateJSON([]byte(c.inst))
		if err != nil {
			t.Fatal(err)
		}
		if (len(v) == 0) != c.valid {
			t.Errorf("%s on %s: valid=%v want %v (%v)", c.schema, c.inst, len(v) == 0, c.valid, v)
		}
	}
}
