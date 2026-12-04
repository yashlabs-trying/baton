package reliability

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// TestDoubleEscapeAdversarialCorpus pins the measured behaviour of the
// write_file.content correction on the Operation Ascension adversarial
// corpus. Every failure-signature case must be repaired to exactly the
// intended content, and the only tolerated false repair is the documented
// single-line unquoted prose mention, which the extension gate removes.
func TestDoubleEscapeAdversarialCorpus(t *testing.T) {
	b, err := os.ReadFile("testdata/escape_corpus.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		ID           string  `json:"id"`
		Path         *string `json:"path"`
		Content      string  `json:"content"`
		ShouldRepair bool    `json:"should_repair"`
		Intended     *string `json:"intended"`
	}
	if err := json.Unmarshal(b, &cases); err != nil {
		t.Fatal(err)
	}
	ts, err := BuildToolSet([]protocol.Tool{{Name: "write_file", Parameters: json.RawMessage(
		`{"type":"object","properties":{"path":{"type":"string"},"content":{"type":"string"}},"required":["path","content"]}`)}})
	if err != nil {
		t.Fatal(err)
	}
	knownResidual := map[string]bool{"prose_unquoted_escape_oneline": true}
	for _, gate := range []bool{false, true} {
		pol := DefaultPolicy()
		pol.DoubleEscape = &DoubleEscapePolicy{Tools: map[string]bool{"write_file": true}, Fields: map[string]bool{"content": true}}
		if gate {
			pol.DoubleEscape.Extensions = map[string]bool{".py": true, ".js": true, ".json": true, ".yaml": true, ".md": true}
		}
		for _, c := range cases {
			p := "file.txt"
			if c.Path != nil {
				p = *c.Path
			}
			args, _ := json.Marshal(map[string]string{"path": p, "content": c.Content})
			o := ValidateCalls([]Candidate{{Name: "write_file", Arguments: args}}, ts, pol)
			var got struct {
				Content string `json:"content"`
			}
			json.Unmarshal(o.Calls[0].Arguments, &got)
			changed := got.Content != c.Content
			switch {
			case c.ShouldRepair && (c.Intended == nil || got.Content != *c.Intended):
				t.Errorf("gate=%v %s: want repair to intended content, got %q", gate, c.ID, got.Content)
			case !c.ShouldRepair && changed && !(knownResidual[c.ID] && !gate):
				t.Errorf("gate=%v %s: FALSE REPAIR %q -> %q", gate, c.ID, c.Content, got.Content)
			}
		}
	}
}

func TestDoubleEscapeNeverTouchesValuesWithRealLineBreaks(t *testing.T) {
	p := &DoubleEscapePolicy{Tools: map[string]bool{"w": true}, Fields: map[string]bool{"c": true}}
	for _, s := range []string{"a\n\\nb", "x = 1\nprint('a\\nb')\n", "line\r\nwith \\n"} {
		args, _ := json.Marshal(map[string]string{"c": s})
		if _, _, ok := repairDoubleEscaped("w", args, p); ok {
			t.Fatalf("repaired a value that already has line breaks: %q", s)
		}
	}
}

func TestDoubleEscapeExtensionGate(t *testing.T) {
	p := &DoubleEscapePolicy{Tools: map[string]bool{"w": true}, Fields: map[string]bool{"content": true},
		Extensions: map[string]bool{".py": true}}
	ok := func(path string) bool {
		args, _ := json.Marshal(map[string]string{"path": path, "content": `def f():\n    return 1`})
		_, _, changed := repairDoubleEscaped("w", args, p)
		return changed
	}
	if !ok("src/a.py") || !ok(`src\A.PY`) {
		t.Fatal("allowed extension not repaired")
	}
	if ok("notes.txt") || ok("README") {
		t.Fatal("extension gate not applied")
	}
	args, _ := json.Marshal(map[string]string{"content": `def f():\n    return 1`})
	if _, _, changed := repairDoubleEscaped("w", args, p); changed {
		t.Fatal("missing path field must abstain when the gate is set")
	}
}

// FuzzDoubleEscapeSafety: the correction never fires on a value that already
// has a line break, never fires on a value with any non-n/t/r escape, and
// always yields arguments that still parse as JSON with the same keys.
func FuzzDoubleEscapeSafety(f *testing.F) {
	for _, s := range []string{`def f():\n    return 1`, "a\nb", `C:\new\x`, `print("a\nb")`, `x\n\t\r`, `\\n`} {
		f.Add(s)
	}
	p := &DoubleEscapePolicy{Tools: map[string]bool{"w": true}, Fields: map[string]bool{"content": true}}
	f.Fuzz(func(t *testing.T, s string) {
		args, err := json.Marshal(map[string]string{"path": "a.py", "content": s})
		if err != nil {
			return
		}
		out, _, ok := repairDoubleEscaped("w", args, p)
		if !ok {
			return
		}
		if strings.ContainsAny(s, "\n\r") || ambiguousEscapes(s) {
			t.Fatalf("repaired an ineligible value %q", s)
		}
		var m map[string]string
		if err := json.Unmarshal(out, &m); err != nil || m["path"] != "a.py" || len(m) != 2 {
			t.Fatalf("repaired args invalid: %s (%v)", out, err)
		}
	})
}
