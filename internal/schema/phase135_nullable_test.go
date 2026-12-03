package schema

import "testing"

func TestOpenAPINullableDialect(t *testing.T) {
	cases := []struct {
		schema, inst string
		jsonSchema   bool // valid under the default (JSON Schema) dialect
		openapi      bool // valid with OpenAPINullable
	}{
		{`{"type":"string","nullable":true}`, `null`, false, true},
		{`{"type":"string","nullable":true}`, `"x"`, true, true},
		{`{"type":"string","nullable":false}`, `null`, false, false},
		{`{"type":"string","nullable":true,"enum":["a","b"]}`, `null`, false, false}, // OAS 3.0.3: enum still applies
		{`{"type":"string","nullable":true,"enum":["a",null]}`, `null`, false, true},
		{`{"type":"string","nullable":true,"minLength":2}`, `null`, false, true}, // string keywords ignore null
		{`{"type":["string","null"]}`, `null`, true, true},
		{`{"nullable":true}`, `3`, true, true}, // no type: anything
		{`{"type":"object","properties":{"nullable":{"type":"boolean"}}}`, `{"nullable":null}`, false, false},
		{`{"type":"object","properties":{"v":{"type":"integer","nullable":true}},"required":["v"]}`, `{"v":null}`, false, true},
	}
	for _, c := range cases {
		for _, opt := range []Options{{}, {OpenAPINullable: true}} {
			sc, err := CompileWith([]byte(c.schema), opt)
			if err != nil {
				t.Fatalf("%s: %v", c.schema, err)
			}
			v, err := sc.ValidateJSON([]byte(c.inst))
			if err != nil {
				t.Fatal(err)
			}
			want := c.jsonSchema
			if opt.OpenAPINullable {
				want = c.openapi
			}
			if (len(v) == 0) != want {
				t.Errorf("%s on %s (openapi=%v): valid=%v want %v (%v)", c.schema, c.inst, opt.OpenAPINullable, len(v) == 0, want, v)
			}
		}
	}
}
