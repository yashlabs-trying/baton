package protocol

import (
	"strings"
	"testing"
)

func TestDecodeOpenAIChatRequestAllowList(t *testing.T) {
	body := []byte(`{"model":"m","messages":[{"role":"user","content":"x"}],"foo":"bar","other":1}`)
	if _, err := DecodeOpenAIChatRequestAllow(body, nil); err == nil {
		t.Fatal("strict decode accepted unknown fields")
	}
	if _, err := DecodeOpenAIChatRequestAllow(body, map[string]bool{"foo": true}); err == nil || !strings.Contains(err.Error(), `unknown field "other"`) {
		t.Fatalf("unexpected err: %v", err)
	}
	req, err := DecodeOpenAIChatRequestAllow(body, map[string]bool{"foo": true, "other": true})
	if err != nil || req.Model != "m" {
		t.Fatalf("allowed decode failed: %v", err)
	}
	dup := []byte(`{"model":"m","messages":[],"foo":"a","foo":"b"}`)
	if _, err := DecodeOpenAIChatRequestAllow(dup, map[string]bool{"foo": true}); err == nil {
		t.Fatal("duplicate allowed field was not rejected")
	}
}
