package parser

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestRecoverRecordedAddFnFailures(t *testing.T) {
	for i := 0; i < 5; i++ {
		content := fmt.Sprintf("def existing():\n    return 1\n\ndef answer_%d():\n    return %d", i, 200+7*i)
		envelope := fmt.Sprintf(`{"name": "write_file", "arguments": {"path": "sealed_lib_%d.py", "content": '%s'}}`, i, content)
		name, args, rec, ok := RecoverToolEnvelope([]byte(envelope), 64)
		if !ok {
			t.Fatalf("case %d: recovery failed", i)
		}
		if name != "write_file" {
			t.Fatalf("case %d: name=%q", i, name)
		}
		var got struct {
			Path    string `json:"path"`
			Content string `json:"content"`
		}
		if err := json.Unmarshal(args, &got); err != nil {
			t.Fatalf("case %d: args invalid: %v", i, err)
		}
		if got.Path != fmt.Sprintf("sealed_lib_%d.py", i) || got.Content != content {
			t.Fatalf("case %d: decoded %+v", i, got)
		}
		if rec == nil || rec.Kind != "convert_python_literals" || rec.Level != R2AlternativeParse {
			t.Fatalf("case %d: record %+v", i, rec)
		}
	}
}

func TestConvertPythonLiterals(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{`{'path': 'a.txt', 'content': 'hello'}`, `{"content":"hello","path":"a.txt"}`},
		{`{"a": 'it\'s', "b": "apostrophe's"}`, `{"a":"it's","b":"apostrophe's"}`},
		{`{"a": 'quote: \" and \\ and \t\r\n'}`, `{"a":"quote: \" and \\ and \t\r\n"}`},
		{`{"a": 'héllo 🌍 你好'}`, `{"a":"héllo 🌍 你好"}`},
		{`{"a": {'b': [1, 2, {'c': 'd'}]}}`, `{"a":{"b":[1,2,{"c":"d"}]}}`},
		{`{"t": True, "f": False, "n": None}`, `{"n":null,"t":true,"f":false}`},
		{`{"x": '\u00e9 \x41'}`, `{"x":"é A"}`},
	}
	for i, c := range cases {
		out, recs, ok := ConvertPythonLiterals([]byte(c.in), 64)
		if !ok {
			t.Fatalf("case %d rejected: %s", i, c.in)
		}
		var got, want any
		if err := json.Unmarshal(out, &got); err != nil {
			t.Fatalf("case %d output invalid: %v", i, err)
		}
		if err := json.Unmarshal([]byte(c.want), &want); err != nil {
			t.Fatal(err)
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("case %d got %s want %s", i, out, c.want)
		}
		if len(recs) != 1 || recs[0].Kind != "convert_python_literals" {
			t.Fatalf("case %d records=%+v", i, recs)
		}
	}
}

func TestConvertPythonLiteralsRejectsAmbiguous(t *testing.T) {
	bad := []string{
		`{"a": 'unterminated}`,
		`{"a": 1, "a": 2}`,
		`{a: 1}`,
		`{"a": 1,}`,
		`{"a": 'bad \q escape'}`,
		`{"a": 'x'}` + ` junk`,
		`{'a': [1,]}`,
		`{"a": 0x10}`,
		`{"a": True False}`,
	}
	for i, in := range bad {
		if out, _, ok := ConvertPythonLiterals([]byte(in), 64); ok {
			t.Fatalf("case %d accepted: %s -> %s", i, in, out)
		}
	}
	deep := strings.Repeat("[", 80) + strings.Repeat("]", 80)
	if _, _, ok := ConvertPythonLiterals([]byte(deep), 64); ok {
		t.Fatal("deep input accepted")
	}
}

func TestConvertPythonLiteralsLeavesValidJSONAlone(t *testing.T) {
	if _, _, ok := ConvertPythonLiterals([]byte(`{"a":1}`), 64); ok {
		t.Fatal("valid JSON should not be converted")
	}
}

func TestRecoverToolEnvelopeRejectsIncomplete(t *testing.T) {
	bad := []string{
		`{"name": "write_file"}`,
		`{"arguments": {"path":"a"}}`,
		`{"name": "x", "arguments": {"a":'`,
		`{"name": "x", "arguments": [1,2], "extra": 1}`,
		`{"name": "x", "arguments": {"a": 1}, "arguments": {"b": 2}}`,
	}
	for i, in := range bad {
		if _, _, _, ok := RecoverToolEnvelope([]byte(in), 64); ok {
			t.Fatalf("case %d accepted", i)
		}
	}
}

func TestRecoverContentToolCall(t *testing.T) {
	valid := []byte("<tool_call>{\"name\":\"write_file\",\"arguments\":{\"path\":\"a\",\"content\":\"hi\"}}</tool_call>")
	name, args, rec, ok := RecoverContentToolCall(valid, 64)
	if !ok || name != "write_file" || rec != nil || !json.Valid(args) {
		t.Fatalf("valid: %q %q %v", name, args, rec)
	}
	single := []byte("<tool_call>\n{\"name\": \"write_file\", \"arguments\": {\"path\": \"a\", \"content\": 'hi'}}\n</tool_call>")
	name, args, rec, ok = RecoverContentToolCall(single, 64)
	if !ok || name != "write_file" || rec == nil || rec.Kind != "convert_python_literals" {
		t.Fatalf("single: %q %q %+v", name, args, rec)
	}
	for _, bad := range [][]byte{
		[]byte("Here is an example: <tool_call>{\"name\":\"x\",\"arguments\":{}}</tool_call>"),
		[]byte("<tool_call>{\"name\":\"x\",\"arguments\":{}}</tool_call> trailing"),
		[]byte("<tool_call>{\"name\":\"x\",\"arguments\":{}}</tool_call><tool_call>{\"name\":\"y\",\"arguments\":{}}</tool_call>"),
		[]byte("<tool_call>{bad}</tool_call>"),
	} {
		if _, _, _, ok := RecoverContentToolCall(bad, 64); ok {
			t.Fatalf("accepted %q", bad)
		}
	}
}
