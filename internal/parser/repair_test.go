package parser

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRepairTrailingComma(t *testing.T) {
	in := `{"path":"a.go","line":1,}`
	res := RepairArguments([]byte(in), DefaultRepairOptions())
	if !res.Changed {
		t.Fatal("expected repair")
	}
	if !json.Valid(res.Output) {
		t.Fatalf("output invalid: %q", res.Output)
	}
	if strings.Contains(string(res.Output), ",}") {
		t.Fatalf("comma not removed: %q", res.Output)
	}
	var v map[string]any
	if err := json.Unmarshal(res.Output, &v); err != nil {
		t.Fatal(err)
	}
	if v["path"] != "a.go" {
		t.Fatalf("value changed: %+v", v)
	}
}

func TestRepairControlChars(t *testing.T) {
	in := "{\"command\":\"line1\nline2\ttab\"}"
	res := RepairArguments([]byte(in), DefaultRepairOptions())
	if !res.Changed || !json.Valid(res.Output) {
		t.Fatalf("res=%+v out=%q", res, res.Output)
	}
	var v struct{ Command string }
	if err := json.Unmarshal(res.Output, &v); err != nil {
		t.Fatal(err)
	}
	if v.Command != "line1\nline2\ttab" {
		t.Fatalf("value changed: %q", v.Command)
	}
}

func TestRepairCloseContainers(t *testing.T) {
	cases := map[string]string{
		`{"a":1`:         `{"a":1}`,
		`{"a":[1,2`:      `{"a":[1,2]}`,
		`{"a":{"b":true`: `{"a":{"b":true}}`,
	}
	for in, want := range cases {
		res := RepairArguments([]byte(in), DefaultRepairOptions())
		if !res.Changed || string(res.Output) != want {
			t.Fatalf("%q -> %q (changed=%v recs=%+v)", in, res.Output, res.Changed, res.Records)
		}
	}
}

func TestRepairRefusesAmbiguity(t *testing.T) {
	cases := []string{
		`{"a":"unterminated`,
		`{"a":`,
		`{"a":1,`,
		`{"a":tru`,
		`{"a":-`,
		`{"a":1e`,
		`{"a":1} }`,
		`{"a":1}garbage`,
		`{"a":"\q"}`,
		`{"a":1,"a":2}`, // duplicate keys are not "repairable"
	}
	for _, in := range cases {
		res := RepairArguments([]byte(in), DefaultRepairOptions())
		if res.Changed {
			// A control-char-only change is impossible here; any change on
			// these cases would be an invented interpretation.
			t.Fatalf("%q was repaired to %q", in, res.Output)
		}
	}
}

func TestRepairCloseLimit(t *testing.T) {
	in := strings.Repeat("[", 12) + strings.Repeat("1,", 0)
	opt := DefaultRepairOptions()
	opt.MaxClosers = 4
	res := RepairArguments([]byte(in), opt)
	if res.Changed {
		t.Fatalf("repaired beyond closer limit: %q", res.Output)
	}
}

func TestRepairDoesNotChangeValues(t *testing.T) {
	in := `{"a":"x\u0041","b":[1,2,3],"c":{"d":null},"e":true}`
	res := RepairArguments([]byte(in), DefaultRepairOptions())
	if res.Changed {
		t.Fatalf("valid JSON changed: %q", res.Output)
	}
	var orig, out any
	if err := json.Unmarshal([]byte(in), &orig); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(res.Output, &out); err != nil {
		t.Fatal(err)
	}
}

func TestR2DoubleEncoded(t *testing.T) {
	in := `"{\"a\": 1}"`
	out, ok := R2DecodeDoubleEncoded([]byte(in))
	if !ok || string(out) != `{"a": 1}` {
		t.Fatalf("out=%q ok=%v", out, ok)
	}
	for _, bad := range []string{`"not json"`, `{}`, `"[]"`, `"[1,2]"`} {
		if out, ok := R2DecodeDoubleEncoded([]byte(bad)); ok && !json.Valid(out) {
			t.Fatalf("bad decode %q", bad)
		}
	}
}

func TestRepairBOMAndWhitespace(t *testing.T) {
	in := "\xef\xbb\xbf  {\"a\":1}  \n"
	res := RepairArguments([]byte(in), DefaultRepairOptions())
	if string(res.Output) != `{"a":1}` {
		t.Fatalf("out=%q", res.Output)
	}
}
