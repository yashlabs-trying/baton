package schema

import "testing"

// patternProperties: properties and patternProperties both apply to a
// member; additionalProperties only to members matched by neither.
func TestP137PatternProperties(t *testing.T) {
	s, err := Compile([]byte(`{"type":"object","properties":{"n_fixed":{"type":"string"}},` +
		`"patternProperties":{"^n_":{"type":"integer"},"^s_":{"type":"string"}},"additionalProperties":false}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range s.Warnings {
		t.Fatalf("unexpected warning %s", w)
	}
	for inst, want := range map[string]bool{
		`{"n_1":1}`:           true,
		`{"n_1":"v"}`:         false, // pattern schema violated
		`{"s_1":"v"}`:         true,
		`{"x":1}`:             false, // matched by neither: additionalProperties false
		`{"n_fixed":"a"}`:     false, // properties says string, ^n_ says integer: both apply
		`{"s_a":"v","n_b":2}`: true,
		`{}`:                  true,
	} {
		v, err := s.ValidateJSON([]byte(inst))
		if err != nil {
			t.Fatal(err)
		}
		if (len(v) == 0) != want {
			t.Errorf("%s: violations %v, want valid=%v", inst, v, want)
		}
	}
	if _, err := Compile([]byte(`{"type":"object","patternProperties":{"(":{}}}`)); err == nil {
		t.Fatal("invalid pattern must not compile")
	}
}
