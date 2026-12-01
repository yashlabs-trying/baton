package reliability

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

func doubleEscapeToolset(t *testing.T) *ToolSet {
	t.Helper()
	ts, err := BuildToolSet([]protocol.Tool{{Name: "write_file", Parameters: []byte(`{
		"type":"object",
		"properties":{"path":{"type":"string"},"content":{"type":"string"}},
		"required":["path","content"]
	}`)}})
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

func dsPolicy() Policy {
	p := DefaultPolicy()
	p.DoubleEscape = &DoubleEscapePolicy{
		Tools: map[string]bool{"write_file": true}, Fields: map[string]bool{"content": true},
	}
	return p
}

func TestDoubleEscapeRepairIsScopedAndRecorded(t *testing.T) {
	args := []byte(`{"path":"a.py","content":"def f():\\n    return 1"}`)
	o := ValidateCalls([]Candidate{{Index: 0, Name: "write_file", Arguments: args}}, doubleEscapeToolset(t), dsPolicy())
	if !o.AllValid || !o.Repaired {
		t.Fatalf("outcome = %+v", o)
	}
	var got map[string]string
	if err := json.Unmarshal(o.Calls[0].Arguments, &got); err != nil {
		t.Fatal(err)
	}
	if got["content"] != "def f():\n    return 1" {
		t.Fatalf("newline not repaired: %q", got["content"])
	}
	if strings.Contains(got["content"], `\n`) {
		t.Fatalf("literal backslash-n remains")
	}
	found := false
	for _, r := range o.Calls[0].Repairs {
		if r.Kind == "double_escaped_string_breaks" {
			found = true
		}
	}
	if !found {
		t.Fatalf("repair not recorded: %+v", o.Calls[0].Repairs)
	}
}

func TestDoubleEscapeAbstainsOnAmbiguousEscapes(t *testing.T) {
	cases := []string{
		`{"path":"a.py","content":"pattern \\d+ and \\n"}`,
		`{"path":"a.py","content":"C:\\\\new"}`,
		`{"path":"a.py","content":"already\nreal"}`,
		`{"path":"a.py","content":"nothing to do"}`,
	}
	for _, args := range cases {
		o := ValidateCalls([]Candidate{{Index: 0, Name: "write_file", Arguments: []byte(args)}}, doubleEscapeToolset(t), dsPolicy())
		if o.Repaired {
			t.Errorf("repaired ambiguous input: %s -> %s", args, o.Calls[0].Arguments)
		}
	}
}

func TestDoubleEscapeRequiresToolAndFieldAllowlist(t *testing.T) {
	args := []byte(`{"path":"a.py","content":"def f():\\n    return 1"}`)
	ts := doubleEscapeToolset(t)

	p := dsPolicy()
	p.DoubleEscape.Tools = map[string]bool{"other": true}
	if o := ValidateCalls([]Candidate{{Index: 0, Name: "write_file", Arguments: args}}, ts, p); o.Repaired {
		t.Fatal("tool allowlist not enforced")
	}

	p = dsPolicy()
	p.DoubleEscape.Fields = map[string]bool{"body": true}
	if o := ValidateCalls([]Candidate{{Index: 0, Name: "write_file", Arguments: args}}, ts, p); o.Repaired {
		t.Fatal("field allowlist not enforced")
	}
}

func TestDoubleEscapeDisabledByDefault(t *testing.T) {
	args := []byte(`{"path":"a.py","content":"def f():\\n    return 1"}`)
	o := ValidateCalls([]Candidate{{Index: 0, Name: "write_file", Arguments: args}}, doubleEscapeToolset(t), DefaultPolicy())
	if o.Repaired {
		t.Fatal("default policy must not rewrite escapes")
	}
}
