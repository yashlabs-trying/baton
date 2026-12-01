package model

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestHistoryToolArgumentsObjectVsEncoded(t *testing.T) {
	reg, err := LoadRegistry(filepath.Join("..", "..", "profiles", "models"))
	if err != nil {
		t.Fatal(err)
	}
	base, ok := reg.Get("qwen2.5-0.5b-instruct")
	if !ok {
		t.Fatal("profile not found")
	}
	msgs := []ChatMessage{
		{Role: "user", Content: "write it"},
		{Role: "assistant", ToolCalls: []RenderedToolCall{{Name: "write_file", Arguments: []byte(`{"path":"a.py","content":"x"}`)}}},
		{Role: "tool", Content: "OK"},
	}
	tools := []ToolSpec{{Name: "write_file", Parameters: []byte(`{"type":"object","properties":{"path":{"type":"string"},"content":{"type":"string"}}}`)}}

	obj := *base
	obj.HistoryToolArguments = "object"
	ro, err := NewRenderer(&obj)
	if err != nil {
		t.Fatal(err)
	}
	objPrompt, err := ro.RenderRequest(msgs, tools, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(objPrompt, `"arguments": {"path": "a.py", "content": "x"}`) {
		t.Fatalf("object history not rendered as object:\n%s", objPrompt)
	}

	enc := *base
	enc.HistoryToolArguments = "encoded"
	re, err := NewRenderer(&enc)
	if err != nil {
		t.Fatal(err)
	}
	encPrompt, err := re.RenderRequest(msgs, tools, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(encPrompt, `"arguments": "{\"path\":\"a.py\",\"content\":\"x\"}"`) {
		t.Fatalf("encoded history not rendered as a string:\n%s", encPrompt)
	}
	if objPrompt == encPrompt {
		t.Fatal("history encoding option had no effect")
	}
}
