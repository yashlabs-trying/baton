package parser

import (
	"bufio"
	"encoding/json"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type fixture struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Kind   string `json:"kind"`
	Raw    string `json:"raw"`
	Text   string `json:"text"`
	Why    string `json:"why"`
	Expect struct {
		Calls []struct {
			Name string          `json:"name"`
			Args json.RawMessage `json:"args"`
		} `json:"calls"`
		Complete bool `json:"complete"`
	} `json:"expect"`
}

type parsedFixture struct {
	text  string
	calls []ToolEvent
	args  map[int]string
}

func runFixture(t *testing.T, raw string, chunk int) parsedFixture {
	t.Helper()
	p := NewHermesParser(Limits{})
	res := parsedFixture{args: map[int]string{}}
	emit := func(ev ToolEvent) error {
		switch ev.Kind {
		case TextDelta:
			res.text += ev.Text
		case ToolArgsDelta:
			res.args[ev.Index] += ev.ArgumentsDelta
		case ToolEnd:
			res.calls = append(res.calls, ev)
		}
		return nil
	}
	b := []byte(raw)
	for i := 0; i < len(b); i += chunk {
		end := i + chunk
		if end > len(b) {
			end = len(b)
		}
		if err := p.Write(b[i:end], emit); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	if err := p.Finish(emit); err != nil {
		t.Fatalf("finish: %v", err)
	}
	return res
}

func loadFixtures(t *testing.T) []fixture {
	t.Helper()
	path := filepath.Join("..", "..", "tests", "fixtures", "parser", "generated.jsonl")
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("fixtures: %v", err)
	}
	defer f.Close()
	var out []fixture
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 16<<20)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var fx fixture
		if err := json.Unmarshal(line, &fx); err != nil {
			t.Fatalf("fixture decode: %v", err)
		}
		out = append(out, fx)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func jsonEqual(t *testing.T, a, b []byte) bool {
	t.Helper()
	var av, bv any
	if err := json.Unmarshal(a, &av); err != nil {
		t.Fatalf("bad expected json %q: %v", a, err)
	}
	if err := json.Unmarshal(b, &bv); err != nil {
		return false
	}
	return reflect.DeepEqual(av, bv)
}

func checkFixture(t *testing.T, fx fixture, res parsedFixture) {
	t.Helper()
	if fx.Kind == "valid" {
		if len(res.calls) != len(fx.Expect.Calls) {
			t.Fatalf("%s: got %d calls, want %d (text=%q)", fx.ID, len(res.calls), len(fx.Expect.Calls), res.text)
		}
		for i, want := range fx.Expect.Calls {
			got := res.calls[i]
			if !got.Complete {
				t.Fatalf("%s: call %d incomplete: %+v", fx.ID, i, got)
			}
			if got.Name != want.Name {
				t.Fatalf("%s: call %d name %q want %q", fx.ID, i, got.Name, want.Name)
			}
			if !jsonEqual(t, want.Args, got.Arguments) {
				t.Fatalf("%s: call %d args %s want %s", fx.ID, i, got.Arguments, want.Args)
			}
			if res.args[i] != string(got.Arguments) {
				t.Fatalf("%s: streamed args differ from final args: %q vs %q", fx.ID, res.args[i], got.Arguments)
			}
		}
		if res.text != fx.Text {
			t.Fatalf("%s: text %q want %q", fx.ID, res.text, fx.Text)
		}
		return
	}
	// invalid: at least one incomplete call or a parse error
	if len(res.calls) == 0 {
		return
	}
	for _, c := range res.calls {
		if !c.Complete || c.ParseError != nil {
			return
		}
	}
	t.Fatalf("%s: invalid fixture parsed as complete: raw=%q", fx.ID, fx.Raw)
}

func TestGeneratedFixtureCorpus(t *testing.T) {
	fxs := loadFixtures(t)
	if len(fxs) < 1000 {
		t.Fatalf("corpus has %d fixtures; need >=1000", len(fxs))
	}
	valid, invalid := 0, 0
	for _, fx := range fxs {
		if fx.Kind == "valid" {
			valid++
		} else {
			invalid++
		}
		// Whole input.
		whole := runFixture(t, fx.Raw, len(fx.Raw)+1)
		checkFixture(t, fx, whole)
		// Every small chunk size: streaming/non-streaming equivalence.
		maxChunk := len(fx.Raw)
		if maxChunk > 7 {
			maxChunk = 7
		}
		for chunk := 1; chunk <= maxChunk; chunk++ {
			got := runFixture(t, fx.Raw, chunk)
			checkFixture(t, fx, got)
			if len(got.calls) != len(whole.calls) {
				t.Fatalf("%s: chunk %d call count %d vs %d", fx.ID, chunk, len(got.calls), len(whole.calls))
			}
			for i := range got.calls {
				if got.calls[i].Name != whole.calls[i].Name ||
					string(got.calls[i].Arguments) != string(whole.calls[i].Arguments) ||
					got.calls[i].Complete != whole.calls[i].Complete {
					t.Fatalf("%s: chunk %d differs at call %d", fx.ID, chunk, i)
				}
			}
			if got.text != whole.text {
				t.Fatalf("%s: chunk %d text differs: %q vs %q", fx.ID, chunk, got.text, whole.text)
			}
		}
	}
	t.Logf("fixtures: total=%d valid=%d invalid=%d", len(fxs), valid, invalid)
	if valid < 700 || invalid < 200 {
		t.Fatalf("corpus balance too weak: valid=%d invalid=%d", valid, invalid)
	}
}

// TestRandomizedStreamingArrangements exercises >=10,000 random chunkings and
// asserts equivalence with the whole-input parse.
func TestRandomizedStreamingArrangements(t *testing.T) {
	fxs := loadFixtures(t)
	rng := rand.New(rand.NewSource(42))
	const iterations = 10000
	for i := 0; i < iterations; i++ {
		fx := fxs[rng.Intn(len(fxs))]
		whole := runFixture(t, fx.Raw, len(fx.Raw)+1)
		p := NewHermesParser(Limits{})
		res := parsedFixture{args: map[int]string{}}
		emit := func(ev ToolEvent) error {
			switch ev.Kind {
			case TextDelta:
				res.text += ev.Text
			case ToolArgsDelta:
				res.args[ev.Index] += ev.ArgumentsDelta
			case ToolEnd:
				res.calls = append(res.calls, ev)
			}
			return nil
		}
		b := []byte(fx.Raw)
		for len(b) > 0 {
			n := 1 + rng.Intn(23)
			if n > len(b) {
				n = len(b)
			}
			if err := p.Write(b[:n], emit); err != nil {
				t.Fatalf("%s: write: %v", fx.ID, err)
			}
			b = b[n:]
		}
		if err := p.Finish(emit); err != nil {
			t.Fatal(err)
		}
		if res.text != whole.text || len(res.calls) != len(whole.calls) {
			t.Fatalf("%s: arrangement mismatch", fx.ID)
		}
		for j := range res.calls {
			if res.calls[j].Name != whole.calls[j].Name ||
				string(res.calls[j].Arguments) != string(whole.calls[j].Arguments) ||
				res.calls[j].Complete != whole.calls[j].Complete {
				t.Fatalf("%s: arrangement call mismatch", fx.ID)
			}
		}
	}
}

func FuzzHermesParser(f *testing.F) {
	f.Add([]byte(`<tool_call>{"name":"a","arguments":{"x":1}}</tool_call>`))
	f.Add([]byte(`<tool_call>{"name":"a","arguments":{"s":"</tool_call>"}}</tool_call>`))
	f.Add([]byte("partial <tool_call>{\"name\":\"a\""))
	f.Add([]byte("no tools here"))
	f.Add([]byte(`<tool_call>{"a":1,"a":2}</tool_call>`))
	f.Fuzz(func(t *testing.T, data []byte) {
		p := NewHermesParser(Limits{MaxDepth: 32, MaxToolCalls: 8, MaxBytes: 1 << 20, MaxCallBytes: 1 << 16})
		emit := func(ToolEvent) error { return nil }
		// Feed in arbitrary small chunks.
		b := data
		for len(b) > 0 {
			n := 1
			if len(b) >= 3 {
				n = 1 + int(b[0])%minInt(3, len(b))
			}
			if n > len(b) {
				n = len(b)
			}
			if err := p.Write(b[:n], emit); err != nil {
				return // typed limit/parse errors are allowed
			}
			b = b[n:]
		}
		_ = p.Finish(emit)
	})
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
