package parser

import (
	"strings"
	"testing"
)

type parseResult struct {
	text  string
	calls []ToolEvent
	// argsStreamed is per call index.
	argsStreamed map[int]string
}

func parseAll(t *testing.T, input string, chunk int) parseResult {
	t.Helper()
	p := NewHermesParser(Limits{})
	res := parseResult{argsStreamed: map[int]string{}}
	emit := func(ev ToolEvent) error {
		switch ev.Kind {
		case TextDelta:
			res.text += ev.Text
		case ToolArgsDelta:
			res.argsStreamed[ev.Index] += ev.ArgumentsDelta
		case ToolEnd:
			res.calls = append(res.calls, ev)
		}
		return nil
	}
	b := []byte(input)
	if chunk <= 0 {
		chunk = len(b)
	}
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

func mustCalls(t *testing.T, r parseResult) []ToolEvent {
	t.Helper()
	if len(r.calls) == 0 {
		t.Fatalf("no calls parsed (text=%q)", r.text)
	}
	return r.calls
}

func TestHermesBasic(t *testing.T) {
	in := `hello <tool_call>{"name": "edit", "arguments": {"path": "a.go", "content": "x"}}</tool_call> world`
	r := parseAll(t, in, 0)
	if r.text != "hello  world" {
		t.Fatalf("text=%q", r.text)
	}
	calls := mustCalls(t, r)
	if len(calls) != 1 {
		t.Fatalf("calls=%d", len(calls))
	}
	c := calls[0]
	if !c.Complete || !c.ClosedTag || c.Name != "edit" {
		t.Fatalf("call=%+v", c)
	}
	if string(c.Arguments) != `{"path": "a.go", "content": "x"}` {
		t.Fatalf("args=%q", c.Arguments)
	}
	if r.argsStreamed[0] != string(c.Arguments) {
		t.Fatalf("streamed args mismatch: %q vs %q", r.argsStreamed[0], c.Arguments)
	}
}

func TestHermesMultipleParallel(t *testing.T) {
	in := `<tool_call>{"name":"a","arguments":{"x":1}}</tool_call><tool_call>{"name":"b","arguments":{"y":[1,2]}}</tool_call>`
	r := parseAll(t, in, 3)
	calls := mustCalls(t, r)
	if len(calls) != 2 || calls[0].Name != "a" || calls[1].Name != "b" {
		t.Fatalf("calls=%+v", calls)
	}
	if calls[1].Index != 1 {
		t.Fatalf("index=%d", calls[1].Index)
	}
}

func TestHermesEndTagInsideString(t *testing.T) {
	in := `<tool_call>{"name":"write","arguments":{"content":"x </tool_call> y"}}</tool_call>` + `after`
	r := parseAll(t, in, 1)
	calls := mustCalls(t, r)
	if len(calls) != 1 || !calls[0].Complete {
		t.Fatalf("calls=%+v", calls)
	}
	if !strings.Contains(string(calls[0].Arguments), "</tool_call>") {
		t.Fatalf("args=%q", calls[0].Arguments)
	}
	if r.text != "after" {
		t.Fatalf("text=%q", r.text)
	}
}

func TestHermesFragmentationEveryBoundary(t *testing.T) {
	cases := []string{
		`pre <tool_call>{"name":"a","arguments":{"x":1}}</tool_call> mid <tool_call>{"name":"b","arguments":{}}</tool_call> post`,
		`<tool_call>{"name":"a","arguments":{"s":"h\u00e9llo 😀","n":-1.5e3,"b":[true,false,null]}}</tool_call>`,
		`<tool_call>{"name":"a","arguments":{"nested":{"k":"v","arr":[{"z":1}]}}}</tool_call>`,
	}
	for _, in := range cases {
		for chunk := 1; chunk <= len(in) && chunk <= 7; chunk++ {
			r := parseAll(t, in, chunk)
			if len(r.calls) == 0 {
				t.Fatalf("chunk %d: no calls for %q", chunk, in)
			}
			for i, c := range r.calls {
				if !c.Complete {
					t.Fatalf("chunk %d call %d incomplete: %+v", chunk, i, c)
				}
				if r.argsStreamed[i] != string(c.Arguments) {
					t.Fatalf("chunk %d call %d args stream mismatch: %q vs %q", chunk, i, r.argsStreamed[i], c.Arguments)
				}
			}
		}
	}
}

func TestHermesTruncated(t *testing.T) {
	in := `<tool_call>{"name":"edit","arguments":{"path":"a",`
	r := parseAll(t, in, 2)
	calls := mustCalls(t, r)
	if calls[0].Complete {
		t.Fatalf("truncated call marked complete: %+v", calls[0])
	}
	if calls[0].ParseError == nil {
		t.Fatal("expected parse error")
	}
}

func TestHermesUnclosedTagCompleteJSON(t *testing.T) {
	in := `<tool_call>{"name":"a","arguments":{"x":1}}`
	r := parseAll(t, in, 0)
	calls := mustCalls(t, r)
	if !calls[0].Complete || calls[0].ClosedTag {
		t.Fatalf("call=%+v", calls[0])
	}
}

func TestHermesMalformedEnvelopes(t *testing.T) {
	cases := []struct {
		in   string
		code string
	}{
		{`<tool_call>{"name":"a","name":"b","arguments":{}}</tool_call>`, "duplicate_key"},
		{`<tool_call>{"name":"a"}</tool_call>`, "missing_arguments"},
		{`<tool_call>{"arguments":{"x":1}}</tool_call>`, "missing_name"},
		{`<tool_call>{"name":"a","arguments":{},"extra":1}</tool_call>`, "unexpected_envelope_key"},
		{`<tool_call>{"name":123,"arguments":{}}</tool_call>`, "name_not_string"},
		{`<tool_call>{"name":"a","arguments":{'x':1}}</tool_call>`, "unexpected_token"},
		{`<tool_call>{"name":"a","arguments":{"x":1,}}</tool_call>`, "trailing_comma"},
	}
	for _, c := range cases {
		r := parseAll(t, c.in, 1)
		calls := mustCalls(t, r)
		if calls[0].Complete {
			t.Fatalf("%s: marked complete", c.code)
		}
		if calls[0].ParseError == nil {
			t.Fatalf("%s: expected parse error", c.code)
		}
		if c.code == "duplicate_key" || c.code == "missing_arguments" || c.code == "missing_name" ||
			c.code == "unexpected_envelope_key" || c.code == "name_not_string" {
			if !strings.Contains(calls[0].ParseError.Code, c.code) {
				t.Fatalf("%s: got %+v", c.code, calls[0].ParseError)
			}
		}
	}
}

func TestHermesDoubleEncodedArguments(t *testing.T) {
	in := `<tool_call>{"name":"a","arguments":"{\"x\":1}"}</tool_call>`
	r := parseAll(t, in, 0)
	calls := mustCalls(t, r)
	if !calls[0].Complete || string(calls[0].Arguments) != `"{\"x\":1}"` {
		t.Fatalf("call=%+v", calls[0])
	}
}

func TestHermesParametersSynonym(t *testing.T) {
	in := `<tool_call>{"name":"a","parameters":{"x":1}}</tool_call>`
	r := parseAll(t, in, 0)
	calls := mustCalls(t, r)
	if !calls[0].Complete || string(calls[0].Arguments) != `{"x":1}` {
		t.Fatalf("call=%+v", calls[0])
	}
}

func TestHermesNestedMarkers(t *testing.T) {
	in := `x<tool_call>{"name":"a","arguments":{"v":"<tool_call>{bad}</tool_call>"}}</tool_call>y`
	r := parseAll(t, in, 1)
	calls := mustCalls(t, r)
	if len(calls) != 1 || !calls[0].Complete {
		t.Fatalf("calls=%+v", calls)
	}
	if r.text != "xy" {
		t.Fatalf("text=%q", r.text)
	}
}

func TestHermesLimits(t *testing.T) {
	p := NewHermesParser(Limits{MaxToolCalls: 1})
	emit := func(ToolEvent) error { return nil }
	if err := p.Write([]byte(`<tool_call>{"name":"a","arguments":{}}</tool_call><tool_call>{"name":"b","arguments":{}}</tool_call>`), emit); err == nil {
		t.Fatal("expected tool call limit error")
	}
}

func TestPartialTextHold(t *testing.T) {
	p := NewHermesParser(Limits{})
	var text string
	emit := func(ev ToolEvent) error {
		if ev.Kind == TextDelta {
			text += ev.Text
		}
		return nil
	}
	for _, chunk := range []string{"a<tool", "_call", ">{\"name\":\"x\",\"arguments\":{}}</tool_call>", " tail"} {
		if err := p.Write([]byte(chunk), emit); err != nil {
			t.Fatal(err)
		}
	}
	if err := p.Finish(emit); err != nil {
		t.Fatal(err)
	}
	if text != "a tail" {
		t.Fatalf("text=%q", text)
	}
}
