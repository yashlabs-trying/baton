package protocol

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func p13Decode(t testing.TB, body []byte) (*OpenAIChatRequest, error, *OpenAIChatRequest, error) {
	t.Helper()
	got, gerr := DecodeOpenAIChatRequest(body)
	want, werr := decodeOpenAIChatRequestReference(body)
	return got, gerr, want, werr
}

func p13Compare(t testing.TB, body []byte) {
	t.Helper()
	got, gerr, want, werr := p13Decode(t, body)
	if (gerr == nil) != (werr == nil) {
		t.Fatalf("accept mismatch for %q: new=%v ref=%v", truncate(body), gerr, werr)
	}
	if gerr != nil {
		return
	}
	if raw := got.RawMessages(); raw != nil {
		var a, b any
		if err := json.Unmarshal(raw, &a); err != nil {
			t.Fatalf("raw messages span not JSON: %v", err)
		}
		mb, _ := json.Marshal(want.Messages)
		_ = json.Unmarshal(mb, &b)
		_ = b
	}
	got.rawMessages = nil
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("decode mismatch for %q\nnew=%+v\nref=%+v", truncate(body), got, want)
	}
	// IR equality, which is what the gateway consumes.
	gi, gerr2 := got.ToAgentIR()
	wi, werr2 := want.ToAgentIR()
	if (gerr2 == nil) != (werr2 == nil) || (gerr2 == nil && !reflect.DeepEqual(gi, wi)) {
		t.Fatalf("IR mismatch for %q: %v / %v", truncate(body), gerr2, werr2)
	}
}

func truncate(b []byte) string {
	if len(b) > 300 {
		return string(b[:300]) + "…"
	}
	return string(b)
}

func big(s string, n int) string { return strings.Repeat(s, n) }

func p13Corpus() []string {
	long := big(`line with \"quote\" \\ tab\t é ✓ \ud83d\ude00 `, 8)
	args := `{\"path\":\"C:\\\\x\",\"text\":\"` + big("abc ", 30) + `\"}`
	return []string{
		`{"model":"m","messages":[{"role":"user","content":"hi"}]}`,
		`{"model":"m","messages":[{"role":"user","content":"` + long + `"}]}`,
		`{"model":"m","messages":[{"role":"system","content":"` + long + `"},{"role":"user","content":[{"type":"text","text":"` + long + `"}]}]}`,
		`{"model":"m","messages":[{"role":"assistant","content":null,"tool_calls":[{"id":"a","type":"function","function":{"name":"f","arguments":"` + args + `"}},{"id":"b","type":"function","function":{"name":"g","arguments":"` + args + `"}}]},{"role":"tool","tool_call_id":"a","content":"` + long + `"}]}`,
		// null element before a lifted message must not shift indices
		`{"model":"m","messages":[null,{"role":"user","content":"` + long + `"}]}`,
		// fold aliases: last-wins under case-insensitive matching
		`{"model":"m","messages":[{"role":"user","content":"` + long + `","Content":"short"}]}`,
		`{"model":"m","messages":[{"role":"user","Content":"short","content":"` + long + `"}]}`,
		`{"model":"m","messages":[{"role":"user","content":"` + long + `","conteNT":"` + long + `x"}]}`,
		`{"model":"m","messages":[{"role":"assistant","tool_calls":[{"id":"a","type":"function","function":{"name":"f","arguments":"` + args + `","Arguments":"{}"}}]}]}`,
		`{"model":"m","messages":[{"role":"assistant","tool_calls":[{"id":"a","type":"function","function":{"name":"f","arguments":"` + args + `"},"Function":{"name":"g","arguments":"{}"}}]}]}`,
		`{"model":"m","Messages":[{"role":"user","content":"a"}],"messages":[{"role":"user","content":"` + long + `"}]}`,
		`{"model":"m","messages":[{"role":"user","content":"` + long + `"}],"meſſages":[{"role":"user","content":"x"}]}`,
		// invalid argument JSON inside a lifted string: same IR error
		`{"model":"m","messages":[{"role":"assistant","tool_calls":[{"id":"a","type":"function","function":{"name":"f","arguments":"` + big("{", 80) + `"}}]}]}`,
		// rejected: unknown field, duplicate key, trailing data, bad UTF-8 escape
		`{"model":"m","messages":[{"role":"user","content":"` + long + `","bogus":1}]}`,
		`{"model":"m","messages":[{"role":"user","content":"` + long + `","content":"x"}]}`,
		`{"model":"m","messages":[{"role":"user","content":"` + long + `"}]} {}`,
		`{"model":"m","messages":[{"role":"user","content":"` + long + `\ud800"}]}`,
		`{"model":"","messages":[{"role":"user","content":"` + long + `"}]}`,
		`{"model":"m","messages":[]}`,
		// arguments of the wrong type
		`{"model":"m","messages":[{"role":"assistant","tool_calls":[{"id":"a","type":"function","function":{"name":"f","arguments":{"x":"` + long + `"}}}]}]}`,
		`[{"messages":[{"content":"` + long + `"}]}]`,
	}
}

func TestSinglePassDecodeMatchesReference(t *testing.T) {
	lifted := 0
	for i, c := range p13Corpus() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			sp, err := scanChatRequest([]byte(c))
			if err == nil && !sp.foldAlias {
				lifted += len(sp.lifted)
			}
			p13Compare(t, []byte(c))
		})
	}
	if lifted < 8 {
		t.Fatalf("fast path barely exercised: %d lifted strings", lifted)
	}
}

func TestRawMessagesSpanIsExact(t *testing.T) {
	body := []byte(`{"model":"m","messages" : [ {"role":"user","content":"hi"} ] ,"stream":false}`)
	req, err := DecodeOpenAIChatRequest(body)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(req.RawMessages()); got != `[ {"role":"user","content":"hi"} ]` {
		t.Fatalf("span %q", got)
	}
	if cap(req.RawMessages()) != len(req.RawMessages()) {
		t.Fatal("raw messages must be capacity-limited")
	}
}

func FuzzSinglePassDecodeMatchesReference(f *testing.F) {
	for _, c := range p13Corpus() {
		f.Add([]byte(c))
	}
	f.Fuzz(func(t *testing.T, body []byte) {
		p13Compare(t, body)
	})
}

// FuzzCompactRejectsExactlyInvalid backs removing the json.Valid call that
// preceded json.Compact for tool-call arguments.
func FuzzCompactRejectsExactlyInvalid(f *testing.F) {
	for _, s := range []string{`{}`, `{"a":1}`, `1 2`, `{"a":1}x`, ` [1, 2 ] `, `"\ud800"`, "{\"a\":\"\xff\"}", `{`, ``} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		var buf bytes.Buffer
		if (json.Compact(&buf, b) == nil) != json.Valid(b) {
			t.Fatalf("Compact/Valid disagree on %q", b)
		}
	})
}

// FuzzSinglePassStructured puts fuzz-chosen raw bytes exactly where the
// single-pass decoder lifts strings, padded past bigStringMin, so the splice
// path (not just the fallback) is exercised on hostile literals.
func FuzzSinglePassStructured(f *testing.F) {
	f.Add(`hello \"x\" \\ é`, `{\"a\":[1,2]}`, `"role":"user"`, uint8(0))
	f.Add(`\ud800`, `{`, `"Content":"x"`, uint8(1))
	f.Add("\xff", `null`, `"name":"n"`, uint8(2))
	f.Fuzz(func(t *testing.T, content, args, extra string, shape uint8) {
		pad := big("p", 70)
		c := `"` + pad + content + `"`
		a := `"` + pad + args + `"`
		var body string
		switch shape % 4 {
		case 0:
			body = `{"model":"m","messages":[{"role":"user","content":` + c + `,` + extra + `}]}`
		case 1:
			body = `{"model":"m","messages":[{"role":"assistant","content":` + c + `,"tool_calls":[{"id":"i","type":"function","function":{"name":"f","arguments":` + a + `,` + extra + `}}]}]}`
		case 2:
			body = `{"model":"m","messages":[null,{"role":"tool","tool_call_id":"i","content":` + c + `},{` + extra + `}]}`
		default:
			body = `{"model":"m",` + extra + `,"messages":[{"role":"assistant","tool_calls":[{"id":"i","type":"function","function":{"name":"f","arguments":` + a + `}},{"id":"j","type":"function","function":{"name":"g","arguments":` + a + `}}]}]}`
		}
		p13Compare(t, []byte(body))
	})
}
