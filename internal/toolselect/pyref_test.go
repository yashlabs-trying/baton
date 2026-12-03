package toolselect

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// TestPythonReferenceCorpus replays cases whose expected outputs were produced
// by the unmodified frozen Python reference (tools/apex/seldiff/pyref.py).
// Regenerate with that script; never edit expectations by hand.
func TestPythonReferenceCorpus(t *testing.T) {
	f, err := os.Open("testdata/pyref_corpus.jsonl.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(zr)
	sc.Buffer(make([]byte, 16<<20), 16<<20)
	type caseTool struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
		Parameters  *string `json:"parameters"`
	}
	var c struct {
		ID       int        `json:"id"`
		Tools    []caseTool `json:"tools"`
		Query    string     `json:"query"`
		Followup string     `json:"followup"`
		Calls    []string   `json:"calls"`
		K        int        `json:"k"`
		Core     []string   `json:"core"`
		MinTools int        `json:"min_tools"`
		Ref      struct {
			Kept  []string `json:"kept"`
			Turn1 []string `json:"turn1"`
			Turn2 []string `json:"turn2"`
		} `json:"ref"`
	}
	text := func(s string) []protocol.ContentBlock {
		return []protocol.ContentBlock{{Type: protocol.ContentText, Text: s}}
	}
	n := 0
	for sc.Scan() {
		c.Tools, c.Calls = nil, nil
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		n++
		tools := make([]protocol.Tool, len(c.Tools))
		all := make([]string, len(c.Tools))
		for i, ct := range c.Tools {
			tools[i].Name, all[i] = ct.Name, ct.Name
			if ct.Description != nil {
				tools[i].Description = *ct.Description
			}
			if ct.Parameters != nil {
				tools[i].Parameters = json.RawMessage(*ct.Parameters)
			}
		}
		facing := func(d Decision) []string {
			if !d.Applied {
				return all
			}
			out := make([]string, len(d.Selected))
			for i, s := range d.Selected {
				out[i] = s.Name
			}
			return out
		}
		opt := Options{MinTools: c.MinTools, K: c.K, Core: c.Core}
		ir := &protocol.Request{Tools: tools, Messages: []protocol.Message{
			{Role: protocol.RoleSystem, Content: text("sys")}, {Role: protocol.RoleUser, Content: text(c.Query)}}}
		d1 := Plan(ir, opt)
		calls := make([]protocol.ToolCall, len(c.Calls))
		for j, name := range c.Calls {
			calls[j] = protocol.ToolCall{ID: fmt.Sprint("c", j), Name: name}
		}
		ir.Messages = append(ir.Messages, protocol.Message{Role: protocol.RoleAssistant, ToolCalls: calls},
			protocol.Message{Role: protocol.RoleUser, Content: text(c.Followup)})
		d2 := Plan(ir, opt)
		if len(tools) < c.MinTools {
			if d1.Applied || d2.Applied {
				t.Errorf("case %d: below minimum must abstain", c.ID)
			}
			continue
		}
		if got := facing(d1); !reflect.DeepEqual(got, c.Ref.Turn1) {
			t.Errorf("case %d turn1:\n go  %v\n ref %v", c.ID, got, c.Ref.Turn1)
		}
		if got := facing(d2); !reflect.DeepEqual(got, c.Ref.Turn2) {
			t.Errorf("case %d turn2:\n go  %v\n ref %v", c.ID, got, c.Ref.Turn2)
		}
		if d1.Applied && !reflect.DeepEqual(d1.Kept, c.Ref.Kept) {
			t.Errorf("case %d kept:\n go  %v\n ref %v", c.ID, d1.Kept, c.Ref.Kept)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if n < 100 {
		t.Fatalf("corpus too small: %d", n)
	}
}
