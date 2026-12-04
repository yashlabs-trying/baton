package backend

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

func TestAliasedModelSplicesRawBody(t *testing.T) {
	b, err := NewOpenAIBackend(OpenAIOptions{Name: "vllm", BaseURL: "http://127.0.0.1:1", Model: "served", ModelOverride: "upstream-name",
		Caps: Capabilities{StructuredOutput: true}})
	if err != nil {
		t.Fatal(err)
	}
	raw := []byte(`{"model":"client-name", "messages":[{"role":"user","content":"xé \"q\""}],"logprobs":true,"temperature":0}`)
	req := &protocol.Request{Model: "client-name", RawBody: raw, Messages: []protocol.Message{{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "x"}}}}}
	out, err := b.buildChatBody(req, false)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte(`{"model":"upstream-name","messages":[{"role":"user","content":"xé \"q\""}],"logprobs":true,"temperature":0}`)
	if !bytes.Equal(out, want) {
		t.Fatalf("got  %s\nwant %s", out, want)
	}
	// stream mismatch must rebuild (the raw bytes would carry the wrong stream flag)
	out2, err := b.buildChatBody(req, true)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if json.Unmarshal(out2, &m) != nil || m["stream"] != true || m["model"] != "upstream-name" {
		t.Fatalf("rebuild path: %s", out2)
	}
	// backends without structured_output keep the rebuild path
	b2, _ := NewOpenAIBackend(OpenAIOptions{Name: "x", BaseURL: "http://127.0.0.1:1", Model: "served", ModelOverride: "upstream-name"})
	out3, _ := b2.buildChatBody(req, false)
	if bytes.Contains(out3, []byte("logprobs")) {
		t.Fatalf("no-structured-output backend must rebuild: %s", out3)
	}
}
