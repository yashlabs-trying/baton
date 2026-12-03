package toolselect

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

func catalog(n int) []protocol.Tool {
	tools := make([]protocol.Tool, n)
	for i := range tools {
		tools[i] = protocol.Tool{Name: fmt.Sprintf("tool_%02d", i), Description: "read a customer record",
			Parameters: json.RawMessage(`{"type":"object","properties":{"key":{"type":"string"}}}`)}
	}
	if n > 0 {
		tools[0].Name = "read_file"
		tools[42%n].Description = "current customer lookup"
	}
	if n > 1 {
		tools[1].Name = "write_file"
	}
	return tools
}

func userReq(text string, tools []protocol.Tool) *protocol.Request {
	return &protocol.Request{
		Messages: []protocol.Message{{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: text}}}},
		Tools:    tools,
	}
}

var refOpt = Options{MinTools: 20, K: 8, Core: []string{"read_file", "write_file", "list_files", "run_python"}}

func TestPlanDeterministicOriginalOrderAndCore(t *testing.T) {
	ir := userReq("find current customer record 7", catalog(52))
	d1, d2 := Plan(ir, refOpt), Plan(ir, refOpt)
	if !d1.Applied || !reflect.DeepEqual(d1.Kept, d2.Kept) {
		t.Fatalf("not applied or not deterministic: %+v", d1)
	}
	if len(ir.Tools) != 52 || len(ir.OriginalTools) != 0 {
		t.Fatal("Plan mutated the request")
	}
	// Model-facing tools keep original catalog order (reference filters tools in place).
	last := -1
	for _, s := range d1.Selected {
		idx := -1
		for i, t := range ir.Tools {
			if t.Name == s.Name {
				idx = i
			}
		}
		if idx <= last {
			t.Fatalf("selected tools not in catalog order: %v", d1.Kept)
		}
		last = idx
	}
	if d1.Kept[0] != "read_file" || d1.Kept[1] != "write_file" {
		t.Fatalf("core must lead kept list: %v", d1.Kept)
	}
	if d1.Kept[2] != "tool_42" {
		t.Fatalf("best lexical match must rank first after core: %v", d1.Kept)
	}
}

// The reference takes the top-k of all tools and then drops core names, so a
// core tool that ranks in the top-k reduces the non-core count.
func TestTopKIncludesCoreBeforeFiltering(t *testing.T) {
	tools := catalog(30)
	tools[0].Description = "customer customer customer"
	d := Plan(userReq("customer", tools), refOpt)
	if !d.Applied {
		t.Fatal(d.Reason)
	}
	if got := len(d.Kept); got != 2+7 {
		t.Fatalf("kept %d (%v), want 2 core + 7 non-core", got, d.Kept)
	}
}

func TestStatelessStickyAcrossTurns(t *testing.T) {
	tools := catalog(40)
	ir := userReq("find current customer record", tools)
	first := Plan(ir, refOpt)
	ir.Messages = append(ir.Messages,
		protocol.Message{Role: protocol.RoleAssistant, ToolCalls: []protocol.ToolCall{{ID: "c1", Name: "read_file", Arguments: json.RawMessage(`{}`)}}},
		protocol.Message{Role: protocol.RoleTool, ToolCallID: "c1", Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "unrelated words zebra"}}},
		protocol.Message{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "now do something about zebra"}}})
	later := Plan(ir, refOpt)
	if !later.Applied || !reflect.DeepEqual(first.Kept, later.Kept) {
		t.Fatalf("shortlist changed across turns: %v vs %v", first.Kept, later.Kept)
	}
}

func TestRestoreWhenHistoryCallsPrunedTool(t *testing.T) {
	tools := catalog(40)
	ir := userReq("find current customer record", tools)
	d := Plan(ir, refOpt)
	hidden := ""
	shown := map[string]bool{}
	for _, n := range d.Kept {
		shown[n] = true
	}
	for _, t := range tools {
		if !shown[t.Name] {
			hidden = t.Name
			break
		}
	}
	ir.Messages = append(ir.Messages, protocol.Message{Role: protocol.RoleAssistant, ToolCalls: []protocol.ToolCall{{Name: hidden}}})
	r := Plan(ir, refOpt)
	if r.Applied || !r.Restored {
		t.Fatalf("expected restore, got %+v", r)
	}
	// A call to a name outside the authorized catalog never restores.
	ir.Messages[len(ir.Messages)-1].ToolCalls[0].Name = "not_in_catalog"
	if r := Plan(ir, refOpt); r.Restored || !r.Applied {
		t.Fatalf("unknown name must not restore: %+v", r)
	}
}

func TestAbstentions(t *testing.T) {
	if d := Plan(userReq("x", catalog(19)), refOpt); d.Applied || d.Reason != "catalog_below_minimum_or_disabled" {
		t.Fatalf("19 tools: %+v", d)
	}
	if d := Plan(userReq("x", catalog(20)), refOpt); !d.Applied {
		t.Fatalf("20 tools must apply: %+v", d)
	}
	dup := catalog(25)
	dup[5].Name = dup[6].Name
	if d := Plan(userReq("x", dup), refOpt); d.Applied || d.Reason != "ambiguous_tool_names" {
		t.Fatalf("duplicate names: %+v", d)
	}
	bad := catalog(25)
	bad[3].Parameters = json.RawMessage(`{"a":NaN}`)
	if d := Plan(userReq("x", bad), refOpt); d.Applied || d.Reason != "unsupported_parameters_json" {
		t.Fatalf("bad params: %+v", d)
	}
	if d := Plan(userReq("x", catalog(30)), Options{MinTools: 20, K: 40, Core: refOpt.Core}); d.Applied || d.Reason != "shortlist_not_smaller" {
		t.Fatalf("k>=n: %+v", d)
	}
}

func TestPyWords(t *testing.T) {
	cases := map[string][]string{
		"Read_File v2": {"read", "file", "v2"},
		"İx":           {"i", "x"},
		"Kelvin":       {"kelvin"},
		"café-Ünïcode": {"caf", "n", "code"},
		"":             nil,
		"\xff\xfeabc":  {"abc"},
	}
	for in, want := range cases {
		if got := pyWords(in); !reflect.DeepEqual(got, want) {
			t.Errorf("pyWords(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestPyDumps(t *testing.T) {
	cases := map[string]string{
		`{"a":1,"b":[true,false,null]}`:   `{"a": 1, "b": [true, false, null]}`,
		`{"a":1,"a":2,"b":3}`:             `{"a": 2, "b": 3}`,
		`"é\u00E9😀"`:                      `"\u00e9\u00e9\ud83d\ude00"`,
		`"\ud800x"`:                       `"\ud800x"`,
		`[1.0,1e3,1E16,1e-5,0.0001,-0]`:   `[1.0, 1000.0, 1e+16, 1e-05, 0.0001, 0]`,
		`[-0.0,1e400,123456789012345678]`: `[-0.0, Infinity, 123456789012345678]`,
		`"\u0041\/\b\f\u007f"`:            `"A/\b\f\u007f"`,
		`{}`:                              `{}`,
	}
	for in, want := range cases {
		got, err := pyDumps([]byte(in))
		if err != nil || got != want {
			t.Errorf("pyDumps(%s) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{`{"a":NaN}`, `[1,]`, `01`, "\"a\x01\"", `{"a" 1}`, `[1] x`, "\"\xff\""} {
		if _, err := pyDumps([]byte(bad)); err == nil {
			t.Errorf("pyDumps(%q) accepted invalid JSON", bad)
		}
	}
}

func FuzzPyDumps(f *testing.F) {
	for _, s := range []string{`{"a":[1,2.5e10,"x\u00e9"]}`, `"\ud83d\ude00"`, `[]`, `{"a":{"b":{"c":null}}}`} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		out, err := pyDumps(raw)
		if err != nil {
			return
		}
		if !json.Valid(raw) {
			t.Fatalf("accepted invalid JSON %q", raw)
		}
		for i := 0; i < len(out); i++ {
			if out[i] >= 0x80 {
				t.Fatalf("non-ASCII output %q", out)
			}
		}
		// Dumped text must itself be valid JSON, except Python's Infinity.
		if !json.Valid([]byte(out)) && !containsInf(out) {
			t.Fatalf("output not JSON: %q", out)
		}
	})
}

func containsInf(s string) bool {
	for i := 0; i+8 <= len(s); i++ {
		if s[i:i+8] == "Infinity" {
			return true
		}
	}
	return false
}

func FuzzPlan(f *testing.F) {
	f.Add("find current customer record", uint8(25), uint8(8), "zz")
	f.Fuzz(func(t *testing.T, query string, n, k uint8, extra string) {
		tools := catalog(int(n%60) + 1)
		if len(tools) > 3 {
			tools[3].Description = extra
		}
		opt := Options{MinTools: 20, K: int(k%16) + 1, Core: refOpt.Core}
		ir := userReq(query, tools)
		d := Plan(ir, opt)
		if d.Applied {
			if len(d.Selected) >= len(tools) || len(d.Selected) == 0 {
				t.Fatalf("bad subset size %d of %d", len(d.Selected), len(tools))
			}
			if len(d.Selected) > opt.K+len(opt.Core) {
				t.Fatalf("subset exceeds k+core")
			}
		}
		if d2 := Plan(ir, opt); !reflect.DeepEqual(d.Kept, d2.Kept) {
			t.Fatal("nondeterministic")
		}
	})
}
