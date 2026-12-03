package protocol

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ToOpenAIMessages renders AgentIR messages into the OpenAI wire shape for a
// backend call. It preserves order, roles, tool IDs, tool calls, and
// multimodal parts that the pinned profile supports. Reasoning is passed
// through as reasoning_content when present.
func ToOpenAIMessages(msgs []Message) ([]OpenAIChatMessage, error) {
	out := make([]OpenAIChatMessage, 0, len(msgs))
	for i, m := range msgs {
		om := OpenAIChatMessage{
			Role:             string(m.Role),
			Name:             m.Name,
			ReasoningContent: m.Reasoning,
			ToolCallID:       m.ToolCallID,
		}
		content, err := openAIContent(m)
		if err != nil {
			return nil, fmt.Errorf("messages[%d]: %w", i, err)
		}
		om.Content = content
		for _, tc := range m.ToolCalls {
			args := string(tc.Arguments)
			if strings.TrimSpace(args) == "" {
				args = "{}"
			}
			om.ToolCalls = append(om.ToolCalls, OpenAIToolCall{
				ID: tc.ID, Type: "function",
				Function: OpenAIFunctionCall{Name: tc.Name, Arguments: args},
			})
		}
		out = append(out, om)
	}
	return out, nil
}

func openAIContent(m Message) (json.RawMessage, error) {
	if len(m.Content) == 0 {
		return nil, nil
	}
	// Tool messages are rendered as a string; a structured list is not
	// accepted by most OpenAI-compatible backends for role=tool.
	if m.Role == RoleTool {
		return json.Marshal(m.Text())
	}
	allText := true
	for _, b := range m.Content {
		if b.Type != ContentText && b.Type != ContentRefusal {
			allText = false
			break
		}
	}
	if allText && len(m.Content) == 1 {
		t := m.Content[0].Text
		if m.Content[0].Type == ContentRefusal {
			t = m.Content[0].Refusal
		}
		return json.Marshal(t)
	}
	if allText {
		return json.Marshal(m.Text())
	}
	parts := make([]map[string]any, 0, len(m.Content))
	for _, b := range m.Content {
		switch b.Type {
		case ContentText:
			parts = append(parts, map[string]any{"type": "text", "text": b.Text})
		case ContentRefusal:
			parts = append(parts, map[string]any{"type": "text", "text": b.Refusal})
		case ContentImage:
			img := map[string]any{"url": b.ImageURL}
			if b.ImageDetail != "" {
				img["detail"] = b.ImageDetail
			}
			parts = append(parts, map[string]any{"type": "image_url", "image_url": img})
		case ContentInputAudio:
			parts = append(parts, map[string]any{"type": "input_audio", "input_audio": map[string]string{"data": b.AudioData, "format": b.AudioFormat}})
		default:
			return nil, &CapabilityError{Feature: "content_block", Detail: string(b.Type)}
		}
	}
	return json.Marshal(parts)
}

// OpenAIResponseToAgentIR converts a backend non-streaming response.
func OpenAIResponseToAgentIR(r *OpenAIChatResponse) (*Response, error) {
	if len(r.Choices) != 1 {
		return nil, fmt.Errorf("backend returned %d choices; Phase 1 requires 1", len(r.Choices))
	}
	ch := r.Choices[0]
	msg := Message{Role: RoleAssistant}
	if ch.Message.Content != nil && *ch.Message.Content != "" {
		msg.Content = append(msg.Content, ContentBlock{Type: ContentText, Text: *ch.Message.Content})
	}
	msg.Reasoning = ch.Message.ReasoningContent
	for _, tc := range ch.Message.ToolCalls {
		args := strings.TrimSpace(tc.Function.Arguments)
		if args == "" {
			args = "{}"
		}
		raw := json.RawMessage(args)
		if !json.Valid(raw) {
			// Preserve exact bytes; validation will classify them.
			raw = json.RawMessage(args)
		}
		msg.ToolCalls = append(msg.ToolCalls, ToolCall{ID: tc.ID, Name: tc.Function.Name, Arguments: raw})
	}
	finish := FinishStop
	if ch.FinishReason != nil {
		switch *ch.FinishReason {
		case "stop":
			finish = FinishStop
		case "length":
			finish = FinishLength
		case "tool_calls":
			finish = FinishToolCalls
		case "content_filter":
			finish = FinishContent
		default:
			finish = FinishReason(*ch.FinishReason)
		}
	}
	return &Response{
		ID: r.ID, Model: r.Model, Message: msg, Finish: finish,
		Usage: UsageFromOpenAI(r.Usage),
	}, nil
}

// AgentIRToOpenAIChatResponse renders a canonical response for the client.
func AgentIRToOpenAIChatResponse(r *Response) OpenAIChatResponse {
	content := ""
	if t := r.Message.Text(); t != "" {
		content = t
	}
	var contentPtr *string
	if content != "" {
		contentPtr = &content
	}
	msg := OpenAIMessage{Role: "assistant", Content: contentPtr, ReasoningContent: r.Message.Reasoning}
	for _, tc := range r.Message.ToolCalls {
		msg.ToolCalls = append(msg.ToolCalls, OpenAIToolCall{
			ID: tc.ID, Type: "function",
			Function: OpenAIFunctionCall{Name: tc.Name, Arguments: string(tc.Arguments)},
		})
	}
	reason := string(r.Finish)
	return OpenAIChatResponse{
		ID: r.ID, Object: "chat.completion", Created: r.CreatedAt.Unix(), Model: r.Model,
		Choices: []OpenAIChoice{{Index: 0, Message: msg, FinishReason: &reason}},
		Usage:   usageToOpenAI(r.Usage),
	}
}
