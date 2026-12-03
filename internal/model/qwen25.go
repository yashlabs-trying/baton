package model

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/yashlabs-opensource/baton/internal/parser"
)

// qwen25Renderer reproduces the pinned Qwen2.5 ChatML template. The template
// digest is verified at profile load; this implementation is validated
// byte-for-byte against transformers' apply_chat_template by
// tools/reference/template_equiv.py.
type qwen25Renderer struct {
	profile *Profile
}

func (r *qwen25Renderer) Name() string { return "qwen2.5-chatml" }

const qwenDefaultSystem = "You are Qwen, created by Alibaba Cloud. You are a helpful assistant."

func (r *qwen25Renderer) RenderRequest(msgs []ChatMessage, tools []ToolSpec, addGenerationPrompt bool) (string, error) {
	var b strings.Builder
	firstIsSystem := len(msgs) > 0 && msgs[0].Role == "system"
	if firstIsSystem {
		if strings.ContainsAny(msgs[0].Content, "") {
			// control is added below; content is inserted verbatim
		}
	}
	if len(tools) > 0 {
		b.WriteString("<|im_start|>system\n")
		if firstIsSystem {
			b.WriteString(msgs[0].Content)
		} else {
			b.WriteString(qwenDefaultSystem)
		}
		b.WriteString("\n\n# Tools\n\nYou may call one or more functions to assist with the user query.\n\nYou are provided with function signatures within <tools></tools> XML tags:\n<tools>")
		for _, t := range tools {
			b.WriteString("\n")
			encoded, err := r.encodeTool(t)
			if err != nil {
				return "", err
			}
			b.WriteString(encoded)
		}
		b.WriteString("\n</tools>\n\nFor each function call, return a json object with function name and arguments within <tool_call></tool_call> XML tags:\n<tool_call>\n{\"name\": <function-name>, \"arguments\": <args-json-object>}\n</tool_call><|im_end|>\n")
	} else {
		b.WriteString("<|im_start|>system\n")
		if firstIsSystem {
			b.WriteString(msgs[0].Content)
		} else {
			b.WriteString(qwenDefaultSystem)
		}
		b.WriteString("<|im_end|>\n")
	}

	for i, m := range msgs {
		switch m.Role {
		case "user":
			b.WriteString("<|im_start|>user\n")
			b.WriteString(m.Content)
			b.WriteString("<|im_end|>\n")
		case "system":
			if i == 0 {
				continue
			}
			b.WriteString("<|im_start|>system\n")
			b.WriteString(m.Content)
			b.WriteString("<|im_end|>\n")
		case "assistant":
			if len(m.ToolCalls) == 0 {
				b.WriteString("<|im_start|>assistant\n")
				b.WriteString(m.Content)
				b.WriteString("<|im_end|>\n")
				continue
			}
			b.WriteString("<|im_start|>assistant")
			if m.Content != "" {
				b.WriteString("\n")
				b.WriteString(m.Content)
			}
			for _, tc := range m.ToolCalls {
				args, err := r.encodeArguments(tc.Arguments)
				if err != nil {
					return "", fmt.Errorf("assistant tool call %q: %w", tc.Name, err)
				}
				b.WriteString("\n<tool_call>\n{\"name\": \"")
				b.WriteString(tc.Name)
				b.WriteString("\", \"arguments\": ")
				b.WriteString(args)
				b.WriteString("}\n</tool_call>")
			}
			b.WriteString("<|im_end|>\n")
		case "tool":
			// Consecutive tool messages are grouped into one user turn.
			if i == 0 || msgs[i-1].Role != "tool" {
				b.WriteString("<|im_start|>user")
			}
			b.WriteString("\n<tool_response>\n")
			b.WriteString(m.Content)
			b.WriteString("\n</tool_response>")
			if i == len(msgs)-1 || msgs[i+1].Role != "tool" {
				b.WriteString("<|im_end|>\n")
			}
		default:
			return "", fmt.Errorf("qwen2.5 renderer cannot represent role %q", m.Role)
		}
	}
	if addGenerationPrompt {
		b.WriteString("<|im_start|>assistant\n")
	}
	return b.String(), nil
}

func (r *qwen25Renderer) encodeTool(t ToolSpec) (string, error) {
	params := t.Parameters
	if len(params) == 0 {
		params = []byte(`{"type":"object","properties":{}}`)
	}
	pv, err := parser.DecodeStrict(params, 128)
	if err != nil {
		return "", fmt.Errorf("tool %q parameters: %w", t.Name, err)
	}
	fn := Obj{{Key: "name", Value: t.Name}}
	if t.Description != "" {
		fn = append(fn, KV{Key: "description", Value: t.Description})
	}
	fn = append(fn, KV{Key: "parameters", Value: FromValue(pv)})
	if t.Strict {
		fn = append(fn, KV{Key: "strict", Value: true})
	}
	toolObj := Obj{{Key: "type", Value: "function"}, {Key: "function", Value: fn}}
	b, err := PyJSON(toolObj)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (r *qwen25Renderer) encodeArguments(raw []byte) (string, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return "{}", nil
	}
	if !json.Valid([]byte(trimmed)) {
		return "", fmt.Errorf("arguments are not valid JSON")
	}
	v, err := parser.DecodeStrict([]byte(trimmed), 128)
	if err != nil {
		return "", err
	}
	if v.Kind == parser.VString {
		// Double-encoded arguments: mirror the Python reference, which would
		// receive a string and serialize it as a JSON string.
	}
	if r.profile.HistoryToolArguments == "encoded" {
		var compact bytes.Buffer
		if err := json.Compact(&compact, []byte(trimmed)); err != nil {
			return "", err
		}
		b, err := json.Marshal(compact.String())
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
	b, err := PyJSON(FromValue(v))
	if err != nil {
		return "", err
	}
	return string(b), nil
}
