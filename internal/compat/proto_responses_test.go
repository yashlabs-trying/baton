package compat

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestResponsesEncodeDecodeStream(t *testing.T) {
	cat, err := NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	p, ok := cat.Registry.Get("openai_responses")
	if !ok {
		t.Fatal("openai_responses not registered")
	}
	c := New(cat.Registry, Options{TrustedIngress: true})
	body := []byte(`{"model":"gpt","messages":[{"role":"system","content":"sys"},{"role":"user","content":"hi"},{"role":"assistant","tool_calls":[{"id":"call_1","type":"function","function":{"name":"f","arguments":"{\"x\":1}"}}]},{"role":"tool","tool_call_id":"call_1","content":"done"}],"tools":[{"type":"function","function":{"name":"f","parameters":{"type":"object","properties":{"x":{"type":"integer"}},"required":["x"]}}}],"tool_choice":"auto","max_tokens":64,"stream":true}`)
	out, err := c.Prepare(p, "gpt", body, &Credentials{APIKey: "k", BaseURL: "http://127.0.0.1:9"})
	if err != nil {
		t.Fatal(err)
	}
	defer out.Release()
	if out.URL != "http://127.0.0.1:9/responses" {
		t.Fatalf("url %s", out.URL)
	}
	var m map[string]any
	if err := json.Unmarshal(out.Body, &m); err != nil {
		t.Fatal(err)
	}
	if m["max_output_tokens"] == nil || m["input"] == nil || m["tools"] == nil || m["stream"] != true {
		t.Fatalf("body %s", out.Body)
	}
	r := `{"id":"resp_1","model":"gpt","status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":"hello"}]},{"type":"function_call","call_id":"call_1","name":"f","arguments":"{\"x\":1}"}],"usage":{"input_tokens":5,"output_tokens":6,"total_tokens":11}}`
	resp, err := p.Engine().DecodeResponse([]byte(r), p, "gpt")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Choices[0].Message.Content == nil || *resp.Choices[0].Message.Content != "hello" || len(resp.Choices[0].Message.ToolCalls) != 1 || resp.Choices[0].FinishReason != "tool_calls" {
		t.Fatalf("resp %+v", resp)
	}
	if resp.Usage == nil || resp.Usage.PromptTokens != 5 {
		t.Fatalf("usage %+v", resp.Usage)
	}
	dec := p.Engine().NewStreamDecoder(p, "gpt")
	var chunks []string
	emit := func(ch *ChatChunk) error { b, _ := json.Marshal(ch); chunks = append(chunks, string(b)); return nil }
	_ = dec.OnEvent(Event{Data: []byte(`{"type":"response.output_text.delta","delta":"hi"}`)}, emit)
	_ = dec.OnEvent(Event{Data: []byte(`{"type":"response.completed","response":{"id":"r","status":"completed","usage":{"input_tokens":1,"output_tokens":2,"total_tokens":3}}}`)}, emit)
	if len(chunks) != 2 || !strings.Contains(chunks[0], "hi") || !strings.Contains(chunks[1], "finish_reason") {
		t.Fatalf("chunks %v", chunks)
	}
}
