package reliability

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

func writeFileToolSet(t *testing.T) *ToolSet {
	t.Helper()
	ts, err := BuildToolSet([]protocol.Tool{{Name: "write_file", Parameters: json.RawMessage(
		`{"type":"object","properties":{"path":{"type":"string"},"content":{"type":"string"}},"required":["path","content"],"additionalProperties":false}`)}})
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

func escapePolicy() Policy {
	p := DefaultPolicy()
	p.DoubleEscape = &DoubleEscapePolicy{Tools: map[string]bool{"write_file": true}, Fields: map[string]bool{"content": true}}
	return p
}

// The six task improvements measured live in final qualification (arms D/E)
// must survive every safety change: the exact write_file arguments the model
// produced are repaired into real line breaks.
func TestReleaseEscapeRepairKeepsLiveWins(t *testing.T) {
	var wins []struct {
		Task      string `json:"task"`
		Arguments string `json:"arguments"`
	}
	b, err := os.ReadFile("testdata/live_escape_wins.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &wins); err != nil || len(wins) != 6 {
		t.Fatalf("wins %d %v", len(wins), err)
	}
	ts, pol := writeFileToolSet(t), escapePolicy()
	for _, w := range wins {
		o := ValidateCalls([]Candidate{{Name: "write_file", Arguments: []byte(w.Arguments)}}, ts, pol)
		var got struct{ Content string }
		if err := json.Unmarshal(o.Calls[0].Arguments, &got); err != nil {
			t.Fatal(err)
		}
		if !o.AllValid || !o.Repaired || strings.Contains(got.Content, `\n`) || !strings.Contains(got.Content, "\n    return ") {
			t.Fatalf("%s: live win lost: repaired=%v content=%q", w.Task, o.Repaired, got.Content)
		}
	}
}

// Every false repair observed on the development corpora (final
// qualification expanded corpus, P1 held-out, release fresh corpus #1) must
// now be left unchanged.
func TestReleaseEscapeRepairAbstainsOnObservedFalseRepairs(t *testing.T) {
	cases := []struct{ path, content string }{
		{"x.py", `source -- the source string; may contain \n characters`},
		{"x.go", `// Strip zero or more spaces followed by \n or a single space.`},
		{"x.md", `Café ☕ — 日本語のテキスト\n is shown literally in this doc.`},
		{"x.txt", `emoji 🙂 then literal backslash-n: \n`},
		{"x.js", `/* the separator is \n, never \r\n */`},
		{"x.mjs", `case 0x0A: // \n`},
		{"x.mjs", `case 0x0A/* \n */:`},
		{"x.mjs", `if (code === 0x0A /* \n */) { return result }`},
		{"x.mjs", `} else if (ch === 0x0A /* \n */) {`},
		{"x.mjs", `if (state.src.charCodeAt(pos) !== 0x0A/* \n */) { return false }`},
		{"x.h", `///    A 128-bit vector of [4 x float]. \n`},
		{"x.h", `///    the destination. \n`},
		{"x.py", `\number  Matches the contents of the group of the same number.`},
		{"x.py", `%s</table>''' % '\n'.join(rows))`},
		{"x.go", `// | <!arch>\n             | ar file signature`},
		{"x.go", `// | __.PKGDEF...size...\n | ar header for __.PKGDEF including size.`},
		{"x.go", `// | go object <...>\n     | objabi header`},
		{"x.go", `// | <optional headers>\n  | other headers such as build id`},
		{"x.go", `// | $$B\n                 | binary format marker`},
		{"x.go", `// | u<data>\n             | unified export <data>`},
		{"x.go", `// | $$\n                  | end-of-section marker`},
	}
	ts, pol := writeFileToolSet(t), escapePolicy()
	for _, c := range cases {
		args, _ := json.Marshal(map[string]string{"path": c.path, "content": c.content})
		o := ValidateCalls([]Candidate{{Name: "write_file", Arguments: args}}, ts, pol)
		if o.Repaired {
			t.Fatalf("false repair on %q", c.content)
		}
	}
}
