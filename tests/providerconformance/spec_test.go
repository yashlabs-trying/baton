package conformance

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Spec assertions (column A of the A/B/C comparison). Each assertion encodes
// one documented requirement of the provider's public API and is applied to
// BOTH LiteLLM's captured request and Baton's request for the same input.
//
// Sources (official API references):
//   OpenAI      https://platform.openai.com/docs/api-reference/chat/create
//   Anthropic   https://docs.anthropic.com/en/api/messages
//   Gemini      https://ai.google.dev/api/generate-content
//   Bedrock     https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_Converse.html
//   Cohere v2   https://docs.cohere.com/v2/reference/chat
//   Ollama      https://github.com/ollama/ollama/blob/main/docs/api.md#chat-request-with-tools

type assertion struct {
	ID, Family, Doc string
	Check           func(body map[string]any, hdr func(string) string) error
}

func msgs(b map[string]any, key string) []map[string]any {
	var out []map[string]any
	l, _ := b[key].([]any)
	for _, x := range l {
		if m, ok := x.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

var assertions = []assertion{
	{"openai.tool_message_follows_call", "openai", "tool messages must answer a tool_call id from a preceding assistant message",
		func(b map[string]any, _ func(string) string) error {
			seen := map[string]bool{}
			for _, m := range msgs(b, "messages") {
				tcs, _ := m["tool_calls"].([]any)
				for _, tc := range tcs {
					seen[fmt.Sprint(tc.(map[string]any)["id"])] = true
				}
				if m["role"] == "tool" && !seen[fmt.Sprint(m["tool_call_id"])] {
					return fmt.Errorf("tool_call_id %v has no preceding call", m["tool_call_id"])
				}
			}
			return nil
		}},
	{"anthropic.max_tokens_required", "anthropic", "max_tokens is required",
		func(b map[string]any, _ func(string) string) error {
			if _, ok := b["max_tokens"]; !ok {
				return fmt.Errorf("missing max_tokens")
			}
			return nil
		}},
	{"anthropic.no_system_role_in_messages", "anthropic", "system prompt is a top-level parameter; messages roles are user/assistant",
		func(b map[string]any, _ func(string) string) error {
			for _, m := range msgs(b, "messages") {
				if m["role"] != "user" && m["role"] != "assistant" {
					return fmt.Errorf("role %v in messages", m["role"])
				}
			}
			return nil
		}},
	{"anthropic.tool_result_matches_tool_use", "anthropic", "each tool_result.tool_use_id refers to a tool_use in the previous assistant turn",
		func(b map[string]any, _ func(string) string) error {
			ids := map[string]bool{}
			for _, m := range msgs(b, "messages") {
				for _, blk := range msgs(m, "content") {
					switch blk["type"] {
					case "tool_use":
						ids[fmt.Sprint(blk["id"])] = true
					case "tool_result":
						if !ids[fmt.Sprint(blk["tool_use_id"])] {
							return fmt.Errorf("orphan tool_result %v", blk["tool_use_id"])
						}
					}
				}
			}
			return nil
		}},
	{"anthropic.version_header", "anthropic", "anthropic-version header is required",
		func(_ map[string]any, h func(string) string) error {
			if h("anthropic-version") == "" {
				return fmt.Errorf("missing anthropic-version")
			}
			return nil
		}},
	{"gemini.roles_user_model", "gemini", "contents[].role is 'user' or 'model'",
		func(b map[string]any, _ func(string) string) error {
			for _, c := range msgs(b, "contents") {
				if c["role"] != "user" && c["role"] != "model" {
					return fmt.Errorf("role %v", c["role"])
				}
			}
			return nil
		}},
	{"gemini.function_response_named", "gemini", "functionResponse.name must match a declared/called function",
		func(b map[string]any, _ func(string) string) error {
			called := map[string]bool{}
			for _, c := range msgs(b, "contents") {
				for _, p := range msgs(c, "parts") {
					if fc, ok := p["function_call"].(map[string]any); ok {
						called[fmt.Sprint(fc["name"])] = true
					}
					if fr, ok := p["function_response"].(map[string]any); ok && !called[fmt.Sprint(fr["name"])] {
						return fmt.Errorf("function_response for uncalled %v", fr["name"])
					}
				}
			}
			return nil
		}},
	{"bedrock.alternating_roles", "bedrock", "messages alternate user/assistant and start with user",
		func(b map[string]any, _ func(string) string) error {
			prev := ""
			for i, m := range msgs(b, "messages") {
				r := fmt.Sprint(m["role"])
				if (i == 0 && r != "user") || r == prev {
					return fmt.Errorf("role sequence broken at %d (%s)", i, r)
				}
				prev = r
			}
			return nil
		}},
	{"bedrock.sigv4_signed_headers", "bedrock", "requests are SigV4-signed over host and x-amz-date",
		func(_ map[string]any, h func(string) string) error {
			a := h("authorization")
			if !strings.HasPrefix(a, "AWS4-HMAC-SHA256 ") || !strings.Contains(a, "host;x-amz-date") {
				return fmt.Errorf("bad authorization %q", a)
			}
			return nil
		}},
	{"cohere.tool_messages_have_ids", "cohere_v2", "tool messages carry tool_call_id",
		func(b map[string]any, _ func(string) string) error {
			for _, m := range msgs(b, "messages") {
				if m["role"] == "tool" && m["tool_call_id"] == nil {
					return fmt.Errorf("tool message without tool_call_id")
				}
			}
			return nil
		}},
	{"ollama.history_keeps_tool_calls", "ollama", "assistant messages that called tools keep tool_calls, and tool results name the tool (tool_name), so the model sees the call it is answering",
		func(b map[string]any, _ func(string) string) error {
			ms := msgs(b, "messages")
			for i, m := range ms {
				if m["role"] == "tool" {
					if i == 0 || lenAny(ms[i-1]["tool_calls"]) == 0 {
						return fmt.Errorf("tool result at %d not preceded by an assistant tool_calls message", i)
					}
					if m["tool_name"] == nil {
						return fmt.Errorf("tool result at %d has no tool_name", i)
					}
				}
			}
			return nil
		}},
}

func lenAny(v any) int {
	l, _ := v.([]any)
	return len(l)
}

func TestSpecAssertions(t *testing.T) {
	cases, err := loadCases("litellm_traces.json")
	if err != nil {
		t.Fatal(err)
	}
	type tally struct{ litFail, batFail, total int }
	tot := map[string]*tally{}
	for i := range cases {
		c := &cases[i]
		if len(c.HTTPRequests) == 0 {
			continue
		}
		if _, _, err := reg.Resolve(c.Model); err != nil {
			continue
		}
		lit := c.HTTPRequests[0]
		var lb map[string]any
		if json.Unmarshal([]byte(lit.BodyRaw), &lb) != nil {
			continue
		}
		_, out, err := prepare(c)
		if err != nil {
			t.Fatal(err)
		}
		var bb map[string]any
		_ = json.Unmarshal(out.Body, &bb)
		for _, a := range assertions {
			if a.Family != lit.Family {
				continue
			}
			if tot[a.ID] == nil {
				tot[a.ID] = &tally{}
			}
			tot[a.ID].total++
			le := safeCheck(a, lb, func(h string) string { return lit.Headers[h] })
			be := safeCheck(a, bb, func(h string) string { return out.Header.Get(h) })
			if le != nil {
				tot[a.ID].litFail++
			}
			if be != nil {
				tot[a.ID].batFail++
				t.Errorf("%s %s: Baton violates %s: %v", c.Provider, c.CaseID, a.ID, be)
			}
			st := "match"
			var dev []string
			if le != nil {
				st = "litellm_failed_baton_ok"
				dev = []string{"LiteLLM violates spec: " + le.Error()}
			}
			if be != nil {
				st = "mismatch"
			}
			record(Result{Suite: "spec:" + a.ID, Provider: c.Provider, CaseID: c.CaseID, Scenario: c.Scenario, Stream: c.Stream, Status: st, Deviations: dev})
		}
		out.Release()
	}
	for id, x := range tot {
		t.Logf("%-40s checked=%d litellm_violations=%d baton_violations=%d", id, x.total, x.litFail, x.batFail)
	}
}

func safeCheck(a assertion, b map[string]any, h func(string) string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("malformed: %v", r)
		}
	}()
	return a.Check(b, h)
}

