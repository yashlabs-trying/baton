package compat

import (
	"encoding/json"
	"strings"
	"testing"
)

// A returned provider name maps back to exactly one original identity, even
// when the catalog contains a tool literally named like an escaped form.
func TestGeminiReservedPrefixCannotAuthorizeAnotherTool(t *testing.T) {
	body := `{"model":"m","messages":[{"role":"user","content":"x"}],"tools":[
	 {"type":"function","function":{"name":"1tool","parameters":{"type":"object"}}},
	 {"type":"function","function":{"name":"_e.1tool","parameters":{"type":"object"}}}]}`
	out, _ := geminiPrepare(t, body)
	if got := out.ToolNames.Original("_e.1tool"); got != "1tool" {
		t.Fatalf("_e.1tool -> %q, want 1tool", got)
	}
	if got := out.ToolNames.Original("_e._e.1tool"); got != "_e.1tool" {
		t.Fatalf("_e._e.1tool -> %q, want _e.1tool", got)
	}
}

func TestGeminiBoundariesAndUnicode(t *testing.T) {
	ok64 := "a" + strings.Repeat("b", 63)
	if geminiToolName(ok64) != ok64 {
		t.Fatal("valid 64-char name must be unchanged")
	}
	long := strings.Repeat("c", 65)
	if p := geminiToolName(long); !strings.HasPrefix(p, "_h.") || len(p) > 64 {
		t.Fatalf("65-char name -> %q", p)
	}
	if p := geminiToolName("搜索"); p != "_e.-e6-90-9c-e7-b4-a2" {
		t.Fatalf("unicode -> %q", p)
	}
	// Two long names sharing a 60-char prefix stay distinct.
	a, b := strings.Repeat("x", 70)+"/1", strings.Repeat("x", 70)+"/2"
	if geminiToolName(a) == geminiToolName(b) {
		t.Fatal("hashed names collided")
	}
}

// Parallel calls and multi-turn history: every call and every tool result is
// sent under the provider name, and each response call maps back.
func TestGeminiParallelCallsAndHistory(t *testing.T) {
	body := `{"model":"m","messages":[
	 {"role":"user","content":"go"},
	 {"role":"assistant","content":null,"tool_calls":[
	   {"id":"c1","type":"function","function":{"name":"1a","arguments":"{}"}},
	   {"id":"c2","type":"function","function":{"name":"b/c","arguments":"{}"}}]},
	 {"role":"tool","tool_call_id":"c2","content":"r2"},
	 {"role":"tool","tool_call_id":"c1","content":"r1"}],
	 "tools":[{"type":"function","function":{"name":"1a","parameters":{"type":"object"}}},
	          {"type":"function","function":{"name":"b/c","parameters":{"type":"object"}}}]}`
	out, got := geminiPrepare(t, body)
	b, _ := json.Marshal(got["contents"])
	s := string(b)
	// The function_response parts must carry the provider name of the call
	// they answer (association by tool_call_id, not order).
	i2 := strings.Index(s, `"function_response":{"name":"_e.b-2fc"`)
	i1 := strings.Index(s, `"function_response":{"name":"_e.1a"`)
	if i1 < 0 || i2 < 0 || i2 > i1 {
		t.Fatalf("tool results not associated by id: %s", s)
	}
	resp := `{"candidates":[{"content":{"role":"model","parts":[
	  {"functionCall":{"name":"_e.1a","args":{"k":1}}},{"functionCall":{"name":"_e.b-2fc","args":{"k":2}}}]},"finishReason":"STOP"}]}`
	tr, _, err := out.TranslateResponse([]byte(resp))
	if err != nil {
		t.Fatal(err)
	}
	var cr ChatResponse
	if err := json.Unmarshal(tr, &cr); err != nil {
		t.Fatal(err)
	}
	calls := cr.Choices[0].Message.ToolCalls
	if len(calls) != 2 || calls[0].Function.Name != "1a" || calls[1].Function.Name != "b/c" || calls[0].ID == calls[1].ID {
		t.Fatalf("parallel calls %+v", calls)
	}
}
