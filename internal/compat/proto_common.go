package compat

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Shared helpers used by every cross-protocol engine. These are the pieces
// LiteLLM re-implements per provider; Baton implements them once.

// toolNames maps tool_call_id -> function name from assistant history, needed
// by protocols whose tool results are keyed by name (Gemini, Ollama).
func toolNames(msgs []Message) map[string]string {
	m := map[string]string{}
	for _, msg := range msgs {
		for _, tc := range msg.ToolCalls {
			if tc.ID != "" {
				m[tc.ID] = tc.Function.Name
			}
		}
	}
	return m
}

// stopList normalises "stop": string | []string.
func stopList(raw json.RawMessage) []string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if raw[0] == '"' {
		var s string
		if json.Unmarshal(raw, &s) == nil && s != "" {
			return []string{s}
		}
		return nil
	}
	var l []string
	_ = json.Unmarshal(raw, &l)
	return l
}

// toolChoice is the canonical decoded form of OpenAI tool_choice.
type toolChoice struct {
	Mode string // "", auto, none, required, function
	Name string
}

func parseToolChoice(raw json.RawMessage) (toolChoice, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return toolChoice{}, nil
	}
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return toolChoice{}, err
		}
		switch s {
		case "auto", "none", "required":
			return toolChoice{Mode: s}, nil
		}
		return toolChoice{}, fmt.Errorf("%w: tool_choice %q", ErrUnsupported, s)
	}
	var o struct {
		Type     string `json:"type"`
		Function struct {
			Name string `json:"name"`
		} `json:"function"`
	}
	if err := json.Unmarshal(raw, &o); err != nil {
		return toolChoice{}, err
	}
	return toolChoice{Mode: "function", Name: o.Function.Name}, nil
}

func maxTokens(req *ChatRequest) *int {
	if req.MaxTokens != nil {
		return req.MaxTokens
	}
	return req.MaxCompletionTokens
}

// argsObject parses tool-call arguments (a JSON string) into a raw object;
// invalid / empty arguments become {} like LiteLLM.
func argsObject(args string) json.RawMessage {
	b := bytes.TrimSpace([]byte(args))
	if len(b) == 0 || !json.Valid(b) {
		return json.RawMessage(`{}`)
	}
	return json.RawMessage(b)
}

// schemaOrEmpty returns the tool parameter schema or a minimal object schema.
func schemaOrEmpty(raw json.RawMessage) json.RawMessage {
	if len(bytes.TrimSpace(raw)) == 0 {
		return json.RawMessage(`{"type":"object","properties":{}}`)
	}
	return raw
}

// textOf returns message text; second value false when content is absent/null.
func textOf(m *Message) (string, bool) { return ContentText(m.Content) }

// rejectUnsupported implements capability-aware validation for features a
// protocol engine cannot express. It is explicit instead of silently dropping.
func rejectUnsupported(req *ChatRequest, proto Protocol) error {
	if req.N != nil && *req.N > 1 && proto != ProtoGeminiGenerateContent {
		return fmt.Errorf("%w: n>1 on %s", ErrUnsupported, proto)
	}
	if len(req.ResponseFormat) > 0 {
		switch proto {
		case ProtoAnthropicMessages, ProtoBedrockConverse:
			// Neither protocol has a response_format field. Reject rather than
			// silently ignore a structured-output request.
			return fmt.Errorf("%w: response_format on %s", ErrUnsupported, proto)
		}
	}
	return nil
}

// responseFormat decodes the OpenAI response_format member into the two modes
// the engines implement. Unknown modes are rejected by the caller.
func responseFormat(raw json.RawMessage) (mode string, schema json.RawMessage, err error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return "", nil, nil
	}
	var rf struct {
		Type       string `json:"type"`
		JSONSchema *struct {
			Name   string          `json:"name"`
			Schema json.RawMessage `json:"schema"`
		} `json:"json_schema"`
	}
	if err := json.Unmarshal(raw, &rf); err != nil {
		return "", nil, fmt.Errorf("%w: response_format: %v", ErrUnsupported, err)
	}
	switch rf.Type {
	case "", "text":
		return "", nil, nil
	case "json_object":
		return "json_object", nil, nil
	case "json_schema":
		if rf.JSONSchema == nil || len(bytes.TrimSpace(rf.JSONSchema.Schema)) == 0 {
			return "", nil, fmt.Errorf("%w: response_format.json_schema.schema", ErrUnsupported)
		}
		return "json_schema", rf.JSONSchema.Schema, nil
	default:
		return "", nil, fmt.Errorf("%w: response_format.type %q", ErrUnsupported, rf.Type)
	}
}
