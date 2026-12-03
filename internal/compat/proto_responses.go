package compat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// responsesEngine implements the OpenAI Responses wire protocol for outbound
// provider calls. It is stateless: server-managed response continuation
// ("previous_response_id") is intentionally not used unless the client supplied
// a complete history.
type responsesEngine struct{}

func init() { registerEngine(responsesEngine{}) }

func (responsesEngine) Protocol() Protocol             { return ProtoOpenAIResponses }
func (responsesEngine) DefaultPath(stream bool) string { return "/responses" }
func (responsesEngine) ProtocolHeaders() []Header      { return nil }

func (responsesEngine) EncodeRequest(dst []byte, req *ChatRequest, p *Provider, model string) ([]byte, error) {
	if err := rejectUnsupported(req, ProtoOpenAIResponses); err != nil {
		return nil, err
	}
	input := make([]any, 0, len(req.Messages))
	for i := range req.Messages {
		m := &req.Messages[i]
		switch m.Role {
		case "system", "developer", "user", "assistant":
			t, ok := req.textToken(m.Content)
			if ok && t != "" {
				input = append(input, map[string]any{"role": m.Role, "content": t})
			}
			for _, tc := range m.ToolCalls {
				input = append(input, map[string]any{"type": "function_call", "call_id": tc.ID, "name": tc.Function.Name, "arguments": tc.Function.Arguments})
			}
		case "tool":
			t, _ := req.textToken(m.Content)
			input = append(input, map[string]any{"type": "function_call_output", "call_id": m.ToolCallID, "output": t})
		default:
			return nil, fmt.Errorf("%w: role %q", ErrUnsupported, m.Role)
		}
	}
	body := map[string]any{"model": model, "input": input}
	if req.Stream {
		body["stream"] = true
	}
	if mt := maxTokens(req); mt != nil {
		body["max_output_tokens"] = *mt
	}
	if req.Temperature != nil {
		body["temperature"] = *req.Temperature
	}
	if req.TopP != nil {
		body["top_p"] = *req.TopP
	}
	if s := stopList(req.Stop); len(s) > 0 {
		body["stop"] = s
	}
	if req.Seed != nil {
		body["seed"] = *req.Seed
	}
	if len(req.Tools) > 0 {
		tools := make([]any, 0, len(req.Tools))
		for _, t := range req.Tools {
			tools = append(tools, map[string]any{"type": "function", "name": t.Function.Name, "description": t.Function.Description, "parameters": schemaOrEmpty(t.Function.Parameters), "strict": t.Function.Strict})
		}
		body["tools"] = tools
		tc, err := parseToolChoice(req.ToolChoice)
		if err != nil {
			return nil, err
		}
		switch tc.Mode {
		case "auto", "required":
			body["tool_choice"] = tc.Mode
		case "none":
			body["tool_choice"] = "none"
		case "function":
			body["tool_choice"] = map[string]any{"type": "function", "name": tc.Name}
		}
	}
	if mode, schema, err := responseFormat(req.ResponseFormat); err != nil {
		return nil, err
	} else if mode != "" {
		f := map[string]any{"type": "json_object"}
		if mode == "json_schema" {
			f = map[string]any{"type": "json_schema", "name": "output", "schema": json.RawMessage(schema), "strict": true}
		}
		body["text"] = map[string]any{"format": f}
	}
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return append(dst, b...), nil
}

type respUsage struct {
	InputTokens        int `json:"input_tokens"`
	OutputTokens       int `json:"output_tokens"`
	TotalTokens        int `json:"total_tokens"`
	InputTokensDetails *struct {
		CachedTokens int `json:"cached_tokens"`
	} `json:"input_tokens_details"`
	OutputTokensDetails *struct {
		ReasoningTokens int `json:"reasoning_tokens"`
	} `json:"output_tokens_details"`
}

func (u *respUsage) usage() *Usage {
	if u == nil {
		return nil
	}
	out := &Usage{PromptTokens: u.InputTokens, CompletionTokens: u.OutputTokens, TotalTokens: u.TotalTokens}
	if out.TotalTokens == 0 {
		out.TotalTokens = out.PromptTokens + out.CompletionTokens
	}
	if u.InputTokensDetails != nil && u.InputTokensDetails.CachedTokens > 0 {
		out.PromptTokensDetails = &PromptDetails{CachedTokens: u.InputTokensDetails.CachedTokens}
	}
	if u.OutputTokensDetails != nil && u.OutputTokensDetails.ReasoningTokens > 0 {
		out.CompletionTokensDetails = &CompletionDetails{ReasoningTokens: u.OutputTokensDetails.ReasoningTokens}
	}
	return out
}

func (responsesEngine) DecodeResponse(body []byte, p *Provider, model string) (*ChatResponse, error) {
	var r struct {
		ID         string     `json:"id"`
		Model      string     `json:"model"`
		Status     string     `json:"status"`
		Output     []respItem `json:"output"`
		Usage      *respUsage `json:"usage"`
		Incomplete *struct {
			Reason string `json:"reason"`
		} `json:"incomplete_details"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, err
	}
	msg := ResponseMessage{Role: "assistant"}
	var text strings.Builder
	for _, it := range r.Output {
		switch it.Type {
		case "message":
			for _, c := range it.Content {
				if c.Type == "output_text" {
					text.WriteString(c.Text)
				}
			}
		case "function_call":
			msg.ToolCalls = append(msg.ToolCalls, ToolCall{ID: it.CallID, Type: "function", Function: FunctionCall{Name: it.Name, Arguments: it.Arguments}})
		}
	}
	if text.Len() > 0 {
		s := text.String()
		msg.Content = &s
	}
	finish := "stop"
	if len(msg.ToolCalls) > 0 {
		finish = "tool_calls"
	}
	if r.Status == "incomplete" {
		finish = "length"
	}
	if r.Error != nil {
		return nil, &UpstreamError{Kind: ErrServer, Status: 500, Message: r.Error.Message}
	}
	return &ChatResponse{ID: r.ID, Object: "chat.completion", Model: model, Choices: []Choice{{Message: msg, FinishReason: finish}}, Usage: r.Usage.usage()}, nil
}

type respItem struct {
	Type      string                        `json:"type"`
	CallID    string                        `json:"call_id"`
	Name      string                        `json:"name"`
	Arguments string                        `json:"arguments"`
	Content   []struct{ Type, Text string } `json:"content"`
}

func (responsesEngine) NewStreamDecoder(p *Provider, model string) StreamDecoder {
	return &responsesStream{}
}

type responsesStream struct{}

func (*responsesStream) Framing() Framing { return FrameSSE }
func (*responsesStream) OnEvent(ev Event, emit func(*ChatChunk) error) error {
	d := bytes.TrimSpace(ev.Data)
	if len(d) == 0 {
		return nil
	}
	var e struct {
		Type     string `json:"type"`
		Delta    string `json:"delta"`
		Response *struct {
			ID, Model, Status string
			Usage             *respUsage `json:"usage"`
		} `json:"response"`
		Item  *respItem `json:"item"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(d, &e) != nil {
		return nil
	}
	switch e.Type {
	case "response.output_text.delta":
		if e.Delta != "" {
			return emit(&ChatChunk{Choices: []ChunkChoice{{Delta: Delta{Content: strPtr(e.Delta)}}}})
		}
	case "response.function_call_arguments.delta":
		if e.Delta != "" {
			return emit(&ChatChunk{Choices: []ChunkChoice{{Delta: Delta{ToolCalls: []ToolCallDelta{{Index: 0, Function: FunctionCallDelta{Arguments: e.Delta}}}}}}})
		}
	case "response.output_item.added":
		if e.Item != nil && e.Item.Type == "function_call" {
			return emit(&ChatChunk{Choices: []ChunkChoice{{Delta: Delta{ToolCalls: []ToolCallDelta{{Index: 0, ID: e.Item.CallID, Function: FunctionCallDelta{Name: e.Item.Name}}}}}}})
		}
	case "response.completed", "response.incomplete":
		reason := "stop"
		if e.Response != nil && e.Response.Status == "incomplete" {
			reason = "length"
		}
		return emit(&ChatChunk{Choices: []ChunkChoice{{Delta: Delta{}, FinishReason: &reason}}, Usage: func() *Usage {
			if e.Response != nil {
				return e.Response.Usage.usage()
			}
			return nil
		}()})
	case "error", "response.failed":
		msg := "responses stream failed"
		if e.Error != nil {
			msg = e.Error.Message
		}
		return &UpstreamError{Kind: ErrServer, Status: 500, Message: msg}
	}
	return nil
}
func (*responsesStream) Finish(emit func(*ChatChunk) error) error { return nil }
