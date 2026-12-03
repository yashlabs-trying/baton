package toolselect

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

func TestSelectDeterministicAndBounded(t *testing.T) {
	tools := make([]protocol.Tool, 52)
	for i := range tools {
		tools[i] = protocol.Tool{Name: fmt.Sprintf("tool_%02d", i), Description: "read a customer record", Parameters: json.RawMessage(`{"type":"object","properties":{"key":{"type":"string"}}}`)}
	}
	tools[0].Name = "read_file"
	tools[1].Name = "write_file"
	tools[42].Description = "current customer lookup"
	ir := &protocol.Request{
		Messages: []protocol.Message{{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "find current customer record 7"}}}},
		Tools:    tools,
	}
	opt := Options{MinTools: 20, K: 8, Core: []string{"read_file", "write_file"}}
	d1 := Select(ir, opt)
	d2 := Select(ir, opt)
	if !d1.Applied || len(d1.Selected) > 10 || len(d1.Selected) == len(tools) {
		t.Fatalf("decision = %+v", d1)
	}
	if fmt.Sprint(d1.Order) != fmt.Sprint(d2.Order) {
		t.Fatal("selection is not deterministic")
	}
	if len(ir.Tools) != 52 || len(ir.OriginalTools) != 0 {
		t.Fatal("selector mutated the request")
	}
	for _, n := range []string{"read_file", "write_file"} {
		found := false
		for _, s := range d1.Order {
			if s == n {
				found = true
			}
		}
		if !found {
			t.Fatalf("core tool %s missing", n)
		}
	}
}

func TestSelectAbstainsBelowMinimum(t *testing.T) {
	ir := &protocol.Request{Tools: make([]protocol.Tool, 19)}
	d := Select(ir, Options{MinTools: 20, K: 8, Core: []string{"read_file"}})
	if d.Applied {
		t.Fatal("must abstain below minimum")
	}
}
