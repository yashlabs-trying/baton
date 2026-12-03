package reliability

import (
	"encoding/json"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// A repair is only acceptable when its result can be fully verified.
func TestRepairRejectedWhenSchemaHasUnenforcedSemantics(t *testing.T) {
	tools := []protocol.Tool{
		{Name: "strict_ok", Parameters: json.RawMessage(`{"type":"object","properties":{"a":{"type":"string"}},"required":["a"]}`)},
		{Name: "partial", Parameters: json.RawMessage(`{"type":"object","properties":{"a":{"type":"string"},"b":{"type":"string"}},"required":["a"],"dependentRequired":{"a":["b"]}}`)},
	}
	ts, err := BuildToolSet(tools)
	if err != nil {
		t.Fatal(err)
	}
	pol := DefaultPolicy()
	broken := []byte(`{"a":"x",}`) // needs R1 trailing-comma repair
	out := ValidateCalls([]Candidate{{Name: "strict_ok", Arguments: broken}}, ts, pol)
	if !out.AllValid || !out.Calls[0].Repaired {
		t.Fatalf("enforceable schema: repair should be accepted: %+v", out)
	}
	out = ValidateCalls([]Candidate{{Name: "partial", Arguments: broken}}, ts, pol)
	if out.AllValid || out.Calls[0].Code != "repair_unverifiable" {
		t.Fatalf("unenforceable schema: repaired call accepted: %+v", out.Calls[0])
	}
	// Unrepaired calls keep transparent behavior even for such schemas.
	out = ValidateCalls([]Candidate{{Name: "partial", Arguments: []byte(`{"a":"x","b":"y"}`)}}, ts, pol)
	if !out.AllValid {
		t.Fatalf("unrepaired call rejected: %+v", out.Calls[0])
	}
}
