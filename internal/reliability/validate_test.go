package reliability

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/parser"
	"github.com/yashlabs-opensource/baton/internal/protocol"
)

func toolset(t *testing.T) *ToolSet {
	t.Helper()
	ts, err := BuildToolSet([]protocol.Tool{
		{Name: "edit", Parameters: json.RawMessage(`{
			"type":"object",
			"properties":{"path":{"type":"string"},"line":{"type":"integer"},"content":{"type":"string"}},
			"required":["path","line"],"additionalProperties":false}`)},
		{Name: "noargs", Parameters: json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`)},
	})
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

func TestValidateR0(t *testing.T) {
	o := ValidateCalls([]Candidate{{Index: 0, Name: "edit", Arguments: []byte(`{"path":"a.go","line":1}`)}}, toolset(t), DefaultPolicy())
	if !o.AllValid || o.Repaired || len(o.Calls) != 1 {
		t.Fatalf("%+v", o)
	}
	if !o.Calls[0].SemanticUnverified {
		t.Fatal("semantic verification must never be claimed")
	}
}

func TestValidateRepairs(t *testing.T) {
	cases := []struct{ name, args string }{
		{"edit", `{"path":"a.go","line":1,}`},
		{"edit", `{"path":"a.go","line":1`},
		{"noargs", `{}`},
	}
	for _, c := range cases {
		o := ValidateCalls([]Candidate{{Index: 0, Name: c.name, Arguments: []byte(c.args)}}, toolset(t), DefaultPolicy())
		if !o.AllValid {
			t.Fatalf("%s %s: %+v", c.name, c.args, o.Calls)
		}
	}
	o := ValidateCalls([]Candidate{{Index: 0, Name: "edit", Arguments: []byte(`{"path":"a.go","line":1`)}}, toolset(t), DefaultPolicy())
	if !o.AllValid || !o.Repaired {
		t.Fatalf("expected repaired valid: %+v", o)
	}
	if len(o.Repairs) == 0 {
		t.Fatal("repair ledger empty")
	}
}

func TestValidateNoInvention(t *testing.T) {
	// A required argument cannot be synthesized by closing containers.
	o := ValidateCalls([]Candidate{{Index: 0, Name: "edit", Arguments: []byte(`{"path":"a.go"`)}}, toolset(t), DefaultPolicy())
	if o.AllValid {
		t.Fatal("missing required argument accepted")
	}
	if o.Code != "schema_invalid" || len(o.Calls[0].Violations) == 0 {
		t.Fatalf("%+v", o)
	}
	if o.Calls[0].Violations[0].Code != "schema_required" {
		t.Fatalf("violations=%+v", o.Calls[0].Violations)
	}
	// No string/path/command may be added.
	if strings.Contains(string(o.Calls[0].Arguments), "content") {
		t.Fatalf("invented content: %s", o.Calls[0].Arguments)
	}
}

func TestValidateUnknownTool(t *testing.T) {
	o := ValidateCalls([]Candidate{{Index: 0, Name: "shell", Arguments: []byte(`{"cmd":"rm -rf /"}`)}}, toolset(t), DefaultPolicy())
	if o.AllValid || o.Code != "unknown_tool" {
		t.Fatalf("%+v", o)
	}
}

func TestValidateDuplicateKeys(t *testing.T) {
	o := ValidateCalls([]Candidate{{Index: 0, Name: "edit", Arguments: []byte(`{"path":"a","path":"b","line":1}`)}}, toolset(t), DefaultPolicy())
	if o.AllValid || o.Code != "duplicate_key" {
		t.Fatalf("%+v", o)
	}
}

func TestValidateDoubleEncoded(t *testing.T) {
	o := ValidateCalls([]Candidate{{Index: 0, Name: "edit", Arguments: []byte(`"{\"path\":\"a.go\",\"line\":1}"`)}}, toolset(t), DefaultPolicy())
	if !o.AllValid || !o.Repaired || o.Repairs[0].Level != parser.R2AlternativeParse {
		t.Fatalf("%+v", o)
	}
	if string(o.Calls[0].Arguments) != `{"path":"a.go","line":1}` {
		t.Fatalf("args=%s", o.Calls[0].Arguments)
	}
}

func TestValidateTruncatedString(t *testing.T) {
	o := ValidateCalls([]Candidate{{Index: 0, Name: "edit", Arguments: []byte(`{"path":"a.go","line":1,"content":"package ma`)}}, toolset(t), DefaultPolicy())
	if o.AllValid {
		t.Fatal("truncated string accepted")
	}
	if o.Calls[0].Code == "" {
		t.Fatalf("%+v", o)
	}
}

func TestValidateMultiple(t *testing.T) {
	o := ValidateCalls([]Candidate{
		{Index: 0, Name: "edit", Arguments: []byte(`{"path":"a","line":1}`)},
		{Index: 1, Name: "edit", Arguments: []byte(`{"path":"b","line":2,}`)},
	}, toolset(t), DefaultPolicy())
	if !o.AllValid || len(o.Calls) != 2 || !o.Repaired {
		t.Fatalf("%+v", o)
	}
}

func TestBuildToolSetErrors(t *testing.T) {
	if _, err := BuildToolSet([]protocol.Tool{{Name: "a"}, {Name: "a"}}); err == nil {
		t.Fatal("duplicate tool accepted")
	}
	if _, err := BuildToolSet([]protocol.Tool{{Name: ""}}); err == nil {
		t.Fatal("empty tool name accepted")
	}
	if _, err := BuildToolSet([]protocol.Tool{{Name: "a", Parameters: json.RawMessage(`{"type":"wat"}`)}}); err == nil {
		t.Fatal("bad schema accepted")
	}
}
