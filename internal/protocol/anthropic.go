package protocol

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

// Anthropic Messages wire types (minimum supported surface).
type AnthropicRequest struct {
	Model         string               `json:"model"`
	MaxTokens     int                  `json:"max_tokens"`
	Messages      []AnthropicMessage   `json:"messages"`
	System        json.RawMessage      `json:"system,omitempty"`
	Tools         []AnthropicTool      `json:"tools,omitempty"`
	ToolChoice    *AnthropicToolChoice `json:"tool_choice,omitempty"`
	Temperature   *float64             `json:"temperature,omitempty"`
	TopP          *float64             `json:"top_p,omitempty"`
	TopK          *int                 `json:"top_k,omitempty"`
	StopSequences []string             `json:"stop_sequences,omitempty"`
	Stream        bool                 `json:"stream,omitempty"`
	Metadata      map[string]any       `json:"metadata,omitempty"`
	Thinking      json.RawMessage      `json:"thinking,omitempty"`
}

type AnthropicMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

type AnthropicTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"input_schema"`
}

type AnthropicToolChoice struct {
	Type                   string `json:"type"` // auto|any|tool|none
	Name                   string `json:"name,omitempty"`
	DisableParallelToolUse bool   `json:"disable_parallel_tool_use,omitempty"`
}

type AnthropicContentBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text,omitempty"`
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Content   json.RawMessage `json:"content,omitempty"`
	IsError   bool            `json:"is_error,omitempty"`
	Thinking  string          `json:"thinking,omitempty"`
	Signature string          `json:"signature,omitempty"`
	Source    *struct {
		Type      string `json:"type"`
		MediaType string `json:"media_type"`
		Data      string `json:"data"`
		URL       string `json:"url"`
	} `json:"source,omitempty"`
}

func DecodeAnthropicRequest(body []byte) (*AnthropicRequest, error) {
	dec := json.NewDecoder(strings.NewReader(string(body)))
	dec.DisallowUnknownFields()
	var r AnthropicRequest
	if err := dec.Decode(&r); err != nil {
		return nil, fmt.Errorf("invalid Anthropic request: %w", err)
	}
	if r.Model == "" || len(r.Messages) == 0 || r.MaxTokens <= 0 {
		return nil, fmt.Errorf("model, messages and max_tokens are required")
	}
	return &r, nil
}

func (r *AnthropicRequest) ToAgentIR() (*Request, error) {
	if len(r.Thinking) > 0 {
		return nil, &CapabilityError{Feature: "anthropic.thinking", Detail: "thinking blocks/signatures cannot be preserved"}
	}
	out := &Request{
		Protocol: ProtocolAnthropic, Model: r.Model, Stream: r.Stream,
		Sampling: Sampling{MaxTokens: &r.MaxTokens, Temperature: r.Temperature, TopP: r.TopP, TopK: r.TopK, Stop: r.StopSequences},
	}
	if len(r.System) > 0 {
		text, err := anthropicText(r.System)
		if err != nil {
			return nil, fmt.Errorf("system: %w", err)
		}
		if strings.TrimSpace(text) != "" {
			out.Messages = append(out.Messages, Message{Role: RoleSystem, Content: []ContentBlock{{Type: ContentText, Text: text}}})
		}
	}
	for i, m := range r.Messages {
		msgs, err := anthropicMessageToIR(m)
		if err != nil {
			return nil, fmt.Errorf("messages[%d]: %w", i, err)
		}
		out.Messages = append(out.Messages, msgs...)
	}
	for i, t := range r.Tools {
		if t.Name == "" || len(t.InputSchema) == 0 {
			return nil, fmt.Errorf("tools[%d]: name and input_schema are required", i)
		}
		out.Tools = append(out.Tools, Tool{Name: t.Name, Description: t.Description, Parameters: t.InputSchema})
	}
	if r.ToolChoice != nil {
		switch r.ToolChoice.Type {
		case "auto":
			out.ToolChoice = &ToolChoice{Mode: ToolChoiceAuto}
		case "any":
			out.ToolChoice = &ToolChoice{Mode: ToolChoiceRequired}
		case "tool":
			if r.ToolChoice.Name == "" {
				return nil, fmt.Errorf("tool_choice.name is required")
			}
			out.ToolChoice = &ToolChoice{Mode: ToolChoiceNamed, Name: r.ToolChoice.Name}
		case "none":
			out.ToolChoice = &ToolChoice{Mode: ToolChoiceNone}
		default:
			return nil, &CapabilityError{Feature: "anthropic.tool_choice", Detail: r.ToolChoice.Type}
		}
		if r.ToolChoice.DisableParallelToolUse {
			f := false
			out.ParallelToolCalls = &f
		}
	}
	if len(out.Tools) > 0 && out.ToolChoice == nil {
		out.ToolChoice = &ToolChoice{Mode: ToolChoiceAuto}
	}
	return out, nil
}

func anthropicMessageToIR(m AnthropicMessage) ([]Message, error) {
	var text string
	if len(m.Content) > 0 && m.Content[0] == '"' {
		if err := json.Unmarshal(m.Content, &text); err != nil {
			return nil, err
		}
		role := Role(m.Role)
		if role != RoleUser && role != RoleAssistant {
			return nil, fmt.Errorf("unsupported role %q", m.Role)
		}
		return []Message{{Role: role, Content: []ContentBlock{{Type: ContentText, Text: text}}}}, nil
	}
	var blocks []AnthropicContentBlock
	if err := json.Unmarshal(m.Content, &blocks); err != nil {
		return nil, fmt.Errorf("content must be a string or block array: %w", err)
	}
	role := Role(m.Role)
	if role != RoleUser && role != RoleAssistant {
		return nil, fmt.Errorf("unsupported role %q", m.Role)
	}
	var out []Message
	var pending []ContentBlock
	flush := func() {
		if len(pending) > 0 {
			out = append(out, Message{Role: role, Content: pending})
			pending = nil
		}
	}
	for _, b := range blocks {
		switch b.Type {
		case "text":
			pending = append(pending, ContentBlock{Type: ContentText, Text: b.Text})
		case "image":
			if role != RoleUser || b.Source == nil {
				return nil, fmt.Errorf("image block requires user role and source")
			}
			url := b.Source.URL
			if b.Source.Type == "base64" {
				url = "data:" + b.Source.MediaType + ";base64," + b.Source.Data
			}
			if url == "" {
				return nil, fmt.Errorf("unsupported image source")
			}
			pending = append(pending, ContentBlock{Type: ContentImage, ImageURL: url})
		case "tool_use":
			if role != RoleAssistant || b.ID == "" || b.Name == "" {
				return nil, fmt.Errorf("tool_use requires assistant role, id and name")
			}
			args := b.Input
			if len(args) == 0 {
				args = json.RawMessage(`{}`)
			}
			flush()
			out = append(out, Message{Role: RoleAssistant, ToolCalls: []ToolCall{{ID: b.ID, Name: b.Name, Arguments: args}}})
		case "tool_result":
			if b.ToolUseID == "" {
				return nil, fmt.Errorf("tool_result requires tool_use_id")
			}
			content, err := anthropicText(b.Content)
			if err != nil {
				return nil, err
			}
			flush()
			out = append(out, Message{Role: RoleTool, ToolCallID: b.ToolUseID, Content: []ContentBlock{{Type: ContentText, Text: content}}})
		case "thinking", "redacted_thinking":
			return nil, &CapabilityError{Feature: "anthropic.thinking_history", Detail: "signature fields cannot be preserved"}
		default:
			return nil, &CapabilityError{Feature: "anthropic.content_block", Detail: b.Type}
		}
	}
	flush()
	return out, nil
}

func anthropicText(raw json.RawMessage) (string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil
	}
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return "", err
		}
		return s, nil
	}
	var blocks []AnthropicContentBlock
	if err := json.Unmarshal(raw, &blocks); err != nil {
		return "", err
	}
	var b strings.Builder
	for _, x := range blocks {
		switch x.Type {
		case "text":
			b.WriteString(x.Text)
		case "image":
			return "", &CapabilityError{Feature: "anthropic.image_in_text", Detail: "image blocks are only supported in user content"}
		default:
			return "", &CapabilityError{Feature: "anthropic.content_block", Detail: x.Type}
		}
	}
	return b.String(), nil
}

// ImageDataURL is exported for tests/adapters.
func ImageDataURL(mediaType, data string) string {
	return "data:" + mediaType + ";base64," + data
}

var _ = base64.StdEncoding
