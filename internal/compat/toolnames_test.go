package compat

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestGeminiToolNameProperties(t *testing.T) {
	long := strings.Repeat("a/b", 40)
	cases := map[string]string{
		"read_file":   "read_file",
		"ns.tool-v2":  "ns.tool-v2",
		"1tool":       "_e.1tool",
		"tool/run":    "_e.tool-2frun",
		"a-b c":       "_e.a--b-20c",
		"_e.x":        "_e._e.x",
		"_h.y":        "_e._h.y",
		"ツール":         "_e.-e3-83-84-e3-83-bc-e3-83-ab",
		"x:y":         "_e.x-3ay",
	}
	for in, want := range cases {
		if got := geminiToolName(in); got != want {
			t.Errorf("geminiToolName(%q) = %q, want %q", in, got, want)
		}
	}
	h := geminiToolName(long)
	if !strings.HasPrefix(h, "_h.") || len(h) != 64 || !validGeminiName(h) {
		t.Fatalf("long name %q", h)
	}
	if !validGeminiName(geminiToolName(strings.Repeat("x", 65))) {
		t.Fatal("65-char name not valid after mapping")
	}
}

func FuzzGeminiToolName(f *testing.F) {
	for _, s := range []string{"read_file", "1tool", "a/b", "_e.x", "", strings.Repeat("é", 40), "a--b"} {
		f.Add(s, "other")
	}
	f.Fuzz(func(t *testing.T, a, b string) {
		pa, pb := geminiToolName(a), geminiToolName(b)
		if a != "" && !validGeminiName(pa) {
			t.Fatalf("invalid provider name %q for %q", pa, a)
		}
		if pa != geminiToolName(a) {
			t.Fatal("nondeterministic")
		}
		// Escaped (non-hash) names must decode back exactly.
		if strings.HasPrefix(pa, geminiEscPrefix) {
			if got, ok := unescapeGeminiName(pa[len(geminiEscPrefix):]); !ok || got != a {
				t.Fatalf("escape not reversible: %q -> %q -> %q", a, pa, got)
			}
		}
		if a != b && pa == pb {
			t.Fatalf("collision: %q and %q -> %q", a, b, pa)
		}
	})
}

// unescapeGeminiName is the test-side inverse of escapeGeminiName.
func unescapeGeminiName(s string) (string, bool) {
	var b []byte
	for i := 0; i < len(s); i++ {
		if s[i] != '-' {
			b = append(b, s[i])
			continue
		}
		if i+1 < len(s) && s[i+1] == '-' {
			b = append(b, '-')
			i++
			continue
		}
		if i+2 >= len(s) {
			return "", false
		}
		var v byte
		if _, err := fmt.Sscanf(s[i+1:i+3], "%02x", &v); err != nil {
			return "", false
		}
		b = append(b, v)
		i += 2
	}
	return string(b), true
}

func geminiPrepare(t *testing.T, body string) (*Outbound, map[string]any) {
	t.Helper()
	cat, err := NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	reg := cat.Registry
	p, ok := reg.Get("gemini")
	if !ok {
		t.Fatal("gemini not registered")
	}
	out, err := New(reg, Options{}).Prepare(p, "gemini-x", []byte(body), &Credentials{APIKey: "k"})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(out.Body, &got); err != nil {
		t.Fatal(err)
	}
	return out, got
}

const geminiNamesBody = `{"model":"m","messages":[
 {"role":"user","content":"go"},
 {"role":"assistant","content":null,"tool_calls":[{"id":"c1","type":"function","function":{"name":"1tool","arguments":"{}"}},{"id":"c2","type":"function","function":{"name":"read_file","arguments":"{}"}}]},
 {"role":"tool","tool_call_id":"c1","content":"ok"},
 {"role":"tool","tool_call_id":"c2","content":"ok"}],
 "tool_choice":{"type":"function","function":{"name":"tool/run"}},
 "tools":[{"type":"function","function":{"name":"1tool","parameters":{"type":"object"}}},
          {"type":"function","function":{"name":"tool/run","parameters":{"type":"object"}}},
          {"type":"function","function":{"name":"read_file","parameters":{"type":"object"}}}]}`

func TestGeminiPrepareTranslatesEveryToolIdentity(t *testing.T) {
	out, got := geminiPrepare(t, geminiNamesBody)
	b, _ := json.Marshal(got)
	s := string(b)
	for _, bad := range []string{`"name":"1tool"`, `"name":"tool/run"`, `"tool/run"]`} {
		if strings.Contains(s, bad) {
			t.Fatalf("untranslated identity %s in %s", bad, s)
		}
	}
	for _, want := range []string{`"name":"_e.1tool"`, `"name":"_e.tool-2frun"`, `"name":"read_file"`, `["_e.tool-2frun"]`} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %s in %s", want, s)
		}
	}
	if out.ToolNames.Len() != 2 {
		t.Fatalf("map len %d", out.ToolNames.Len())
	}
	// Non-stream response: provider names are mapped back; unknown names pass
	// through for the gateway's original-catalog validation.
	resp := `{"candidates":[{"content":{"role":"model","parts":[{"functionCall":{"name":"_e.tool-2frun","args":{}}},{"functionCall":{"name":"read_file","args":{}}},{"functionCall":{"name":"_e.nope","args":{}}}]},"finishReason":"STOP"}]}`
	tr, _, err := out.TranslateResponse([]byte(resp))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"name":"tool/run"`, `"name":"read_file"`, `"name":"_e.nope"`} {
		if !strings.Contains(string(tr), want) {
			t.Fatalf("missing %s in %s", want, tr)
		}
	}
}

func TestGeminiValidNamesUntouched(t *testing.T) {
	out, _ := geminiPrepare(t, `{"model":"m","messages":[{"role":"user","content":"x"}],"tools":[{"type":"function","function":{"name":"read_file","parameters":{"type":"object"}}}]}`)
	if out.ToolNames != nil {
		t.Fatal("valid catalog must not allocate a name map")
	}
}

func TestToolNameCollisionRejected(t *testing.T) {
	req := &ChatRequest{Tools: []Tool{{Function: FunctionDef{Name: "a"}}, {Function: FunctionDef{Name: "b"}}}}
	if _, err := buildToolNameMap(req, func(string) string { return "same" }); err == nil {
		t.Fatal("collision accepted")
	}
}
