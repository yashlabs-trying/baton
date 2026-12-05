package compat

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ===================================================================== Cohere v2

// cohereEngine implements Cohere's v2 Chat API (https://docs.cohere.com/v2/reference/chat).
// The message format is close to OpenAI's; the differences are parameter names,
// response shape, finish reasons and the streaming event vocabulary.
type cohereEngine struct{}

func init() { registerEngine(cohereEngine{}); registerEngine(ollamaEngine{}) }

func (cohereEngine) Protocol() Protocol             { return ProtoCohereV2Chat }
func (cohereEngine) DefaultPath(stream bool) string { return "/v2/chat" }
func (cohereEngine) ProtocolHeaders() []Header      { return nil }

type cohMsg struct {
	Role       string     `json:"role"`
	Content    any        `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

func (cohereEngine) EncodeRequest(dst []byte, req *ChatRequest, p *Provider, model string) ([]byte, error) {
	if err := rejectUnsupported(req, ProtoCohereV2Chat); err != nil {
		return nil, err
	}
	body := map[string]any{"model": model, "stream": req.Stream}
	msgs := make([]cohMsg, 0, len(req.Messages))
	for i := range req.Messages {
		m := &req.Messages[i]
		role := m.Role
		if role == "developer" {
			role = "system"
		}
		cm := cohMsg{Role: role, ToolCallID: m.ToolCallID}
		if t, ok := req.textToken(m.Content); ok && (t != "" || role != "assistant") {
			cm.Content = t
		}
		for _, tc := range m.ToolCalls {
			cm.ToolCalls = append(cm.ToolCalls, ToolCall{ID: tc.ID, Type: "function", Function: tc.Function})
		}
		msgs = append(msgs, cm)
	}
	body["messages"] = msgs
	if req.Temperature != nil {
		body["temperature"] = *req.Temperature
	}
	if req.TopP != nil {
		body["p"] = *req.TopP
	}
	if mt := maxTokens(req); mt != nil {
		body["max_tokens"] = *mt
	}
	if s := stopList(req.Stop); len(s) > 0 {
		body["stop_sequences"] = s
	}
	if req.Seed != nil {
		body["seed"] = *req.Seed
	}
	if req.FrequencyPenalty != nil {
		body["frequency_penalty"] = *req.FrequencyPenalty
	}
	if req.PresencePenalty != nil {
		body["presence_penalty"] = *req.PresencePenalty
	}
	tc, err := parseToolChoice(req.ToolChoice)
	if err != nil {
		return nil, err
	}
	if len(req.Tools) > 0 && tc.Mode != "none" {
		body["tools"] = req.Tools
	}
	switch tc.Mode { // Cohere v2 only knows REQUIRED / NONE; "auto" is the default
	case "required", "function":
		body["tool_choice"] = "REQUIRED"
	case "none":
		body["tool_choice"] = "NONE"
	}
	if mode, schema, err := responseFormat(req.ResponseFormat); err != nil {
		return nil, err
	} else if mode != "" {
		rf := map[string]any{"type": "json_object"}
		if mode == "json_schema" {
			rf["schema"] = json.RawMessage(schema)
		}
		body["response_format"] = rf
	}
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return append(dst, b...), nil
}

type cohUsage struct {
	Tokens *struct {
		InputTokens  float64 `json:"input_tokens"`
		OutputTokens float64 `json:"output_tokens"`
	} `json:"tokens"`
	BilledUnits *struct {
		InputTokens  float64 `json:"input_tokens"`
		OutputTokens float64 `json:"output_tokens"`
	} `json:"billed_units"`
}

func (u *cohUsage) toUsage() *Usage {
	if u == nil {
		return nil
	}
	var in, out float64
	if u.Tokens != nil {
		in, out = u.Tokens.InputTokens, u.Tokens.OutputTokens
	} else if u.BilledUnits != nil {
		in, out = u.BilledUnits.InputTokens, u.BilledUnits.OutputTokens
	}
	return &Usage{PromptTokens: int(in), CompletionTokens: int(out), TotalTokens: int(in + out)}
}

func (cohereEngine) DecodeResponse(body []byte, p *Provider, model string) (*ChatResponse, error) {
	var r struct {
		ID           string `json:"id"`
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
			ToolPlan  string     `json:"tool_plan"`
			ToolCalls []ToolCall `json:"tool_calls"`
		} `json:"message"`
		Usage *cohUsage `json:"usage"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, err
	}
	msg := ResponseMessage{Role: "assistant", ReasoningContent: r.Message.ToolPlan}
	var text strings.Builder
	for _, c := range r.Message.Content {
		if c.Type == "text" {
			text.WriteString(c.Text)
		}
	}
	if len(r.Message.Content) > 0 {
		msg.Content = strPtr(text.String())
	}
	for _, tc := range r.Message.ToolCalls {
		tc.Type = "function"
		msg.ToolCalls = append(msg.ToolCalls, tc)
	}
	return &ChatResponse{ID: r.ID, Object: "chat.completion", Model: model,
		Choices: []Choice{{Message: msg, FinishReason: mapFinish(r.FinishReason, len(msg.ToolCalls) > 0)}},
		Usage:   r.Usage.toUsage()}, nil
}

func (cohereEngine) NewStreamDecoder(p *Provider, model string) StreamDecoder {
	return &cohStream{model: model}
}

type cohStream struct {
	model, id string
	nTools    int
	finish    string
	usage     *Usage
	done      bool
}

func (*cohStream) Framing() Framing { return FrameSSE } // readSSE also accepts bare JSON lines

func (s *cohStream) chunk(d Delta, f *string) *ChatChunk {
	return &ChatChunk{ID: s.id, Object: "chat.completion.chunk", Model: s.model, Choices: []ChunkChoice{{Delta: d, FinishReason: f}}}
}

func (s *cohStream) OnEvent(ev Event, emit func(*ChatChunk) error) error {
	var e struct {
		Type  string `json:"type"`
		ID    string `json:"id"`
		Delta struct {
			Message struct {
				Content   json.RawMessage `json:"content"`
				ToolPlan  string          `json:"tool_plan"`
				ToolCalls json.RawMessage `json:"tool_calls"`
			} `json:"message"`
			FinishReason string    `json:"finish_reason"`
			Usage        *cohUsage `json:"usage"`
		} `json:"delta"`
	}
	if err := json.Unmarshal(ev.Data, &e); err != nil {
		return err
	}
	switch e.Type {
	case "message-start":
		s.id = e.ID
		return emit(s.chunk(Delta{Role: "assistant", Content: strPtr("")}, nil))
	case "content-delta":
		var c struct {
			Text string `json:"text"`
		}
		_ = json.Unmarshal(e.Delta.Message.Content, &c)
		return emit(s.chunk(Delta{Content: strPtr(c.Text)}, nil))
	case "tool-plan-delta":
		return emit(s.chunk(Delta{ReasoningContent: e.Delta.Message.ToolPlan}, nil))
	case "tool-call-start":
		var tc ToolCall
		_ = json.Unmarshal(e.Delta.Message.ToolCalls, &tc)
		idx := s.nTools
		s.nTools++
		return emit(s.chunk(Delta{ToolCalls: []ToolCallDelta{{Index: idx, ID: tc.ID, Type: "function",
			Function: FunctionCallDelta{Name: tc.Function.Name, Arguments: tc.Function.Arguments}}}}, nil))
	case "tool-call-delta":
		var tc ToolCall
		_ = json.Unmarshal(e.Delta.Message.ToolCalls, &tc)
		return emit(s.chunk(Delta{ToolCalls: []ToolCallDelta{{Index: s.nTools - 1,
			Function: FunctionCallDelta{Arguments: tc.Function.Arguments}}}}, nil))
	case "message-end":
		s.finish = e.Delta.FinishReason
		s.usage = e.Delta.Usage.toUsage()
		return s.Finish(emit)
	}
	return nil
}

func (s *cohStream) Finish(emit func(*ChatChunk) error) error {
	if s.done {
		return nil
	}
	s.done = true
	f := mapFinish(s.finish, s.nTools > 0)
	if err := emit(s.chunk(Delta{}, &f)); err != nil {
		return err
	}
	if s.usage != nil {
		return emit(&ChatChunk{ID: s.id, Object: "chat.completion.chunk", Model: s.model, Choices: []ChunkChoice{}, Usage: s.usage})
	}
	return nil
}

// ===================================================================== Ollama

// ollamaEngine implements Ollama's native /api/chat
// (https://github.com/ollama/ollama/blob/main/docs/api.md#generate-a-chat-completion).
// Unlike LiteLLM 1.83.14 it keeps assistant tool_calls and tool_name in the history,
// which multi-turn agents need.
type ollamaEngine struct{}

func (ollamaEngine) Protocol() Protocol             { return ProtoOllamaChat }
func (ollamaEngine) DefaultPath(stream bool) string { return "/api/chat" }
func (ollamaEngine) ProtocolHeaders() []Header      { return nil }

type olToolCall struct {
	Function struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	} `json:"function"`
}
type olMsg struct {
	Role      string       `json:"role"`
	Content   string       `json:"content"`
	Images    []string     `json:"images,omitempty"`
	ToolCalls []olToolCall `json:"tool_calls,omitempty"`
	ToolName  string       `json:"tool_name,omitempty"`
	Thinking  string       `json:"thinking,omitempty"`
}

func (ollamaEngine) EncodeRequest(dst []byte, req *ChatRequest, p *Provider, model string) ([]byte, error) {
	if err := rejectUnsupported(req, ProtoOllamaChat); err != nil {
		return nil, err
	}
	names := toolNames(req.Messages)
	msgs := make([]olMsg, 0, len(req.Messages))
	for i := range req.Messages {
		m := &req.Messages[i]
		role := m.Role
		if role == "developer" {
			role = "system"
		}
		om := olMsg{Role: role}
		om.Content, _ = req.textToken(m.Content)
		if len(m.Content) > 0 && m.Content[0] == '[' {
			var parts []ContentPart
			_ = json.Unmarshal(m.Content, &parts)
			for _, pt := range parts {
				if pt.Type == "image_url" && pt.ImageURL != nil {
					if _, data, ok := strings.Cut(pt.ImageURL.URL, "base64,"); ok {
						om.Images = append(om.Images, data)
					} else {
						return nil, fmt.Errorf("%w: Ollama needs base64 images", ErrUnsupported)
					}
				}
			}
		}
		for _, tc := range m.ToolCalls {
			var t olToolCall
			t.Function.Name, t.Function.Arguments = tc.Function.Name, argsObject(tc.Function.Arguments)
			om.ToolCalls = append(om.ToolCalls, t)
		}
		if role == "tool" {
			om.ToolName = names[m.ToolCallID]
		}
		msgs = append(msgs, om)
	}
	body := map[string]any{"model": model, "messages": msgs, "stream": req.Stream}
	opts := map[string]any{}
	if req.Temperature != nil {
		opts["temperature"] = *req.Temperature
	}
	if req.TopP != nil {
		opts["top_p"] = *req.TopP
	}
	if mt := maxTokens(req); mt != nil {
		opts["num_predict"] = *mt
	}
	if s := stopList(req.Stop); len(s) > 0 {
		opts["stop"] = s
	}
	if req.Seed != nil {
		opts["seed"] = *req.Seed
	}
	if req.FrequencyPenalty != nil {
		opts["frequency_penalty"] = *req.FrequencyPenalty
	}
	if req.PresencePenalty != nil {
		opts["presence_penalty"] = *req.PresencePenalty
	}
	if len(opts) > 0 {
		body["options"] = opts
	}
	tc, err := parseToolChoice(req.ToolChoice)
	if err != nil {
		return nil, err
	}
	if len(req.Tools) > 0 && tc.Mode != "none" {
		body["tools"] = req.Tools
	}
	if mode, schema, err := responseFormat(req.ResponseFormat); err != nil {
		return nil, err
	} else if mode == "json_schema" {
		// Ollama accepts a JSON schema directly in "format".
		body["format"] = json.RawMessage(schema)
	} else if mode == "json_object" {
		body["format"] = "json"
	}
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return append(dst, b...), nil
}

type olResp struct {
	Model     string `json:"model"`
	CreatedAt string `json:"created_at"`
	Message   struct {
		Content   string       `json:"content"`
		Thinking  string       `json:"thinking"`
		ToolCalls []olToolCall `json:"tool_calls"`
	} `json:"message"`
	Done            bool   `json:"done"`
	DoneReason      string `json:"done_reason"`
	PromptEvalCount int    `json:"prompt_eval_count"`
	EvalCount       int    `json:"eval_count"`
}

func (ollamaEngine) DecodeResponse(body []byte, p *Provider, model string) (*ChatResponse, error) {
	var r olResp
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, err
	}
	msg := ResponseMessage{Role: "assistant", Content: strPtr(r.Message.Content), ReasoningContent: r.Message.Thinking}
	seed := r.Model + "|" + r.CreatedAt
	for i, tc := range r.Message.ToolCalls {
		msg.ToolCalls = append(msg.ToolCalls, ToolCall{ID: deterministicToolCallID(seed, i), Type: "function",
			Function: FunctionCall{Name: tc.Function.Name, Arguments: compactJSON(tc.Function.Arguments)}})
	}
	return &ChatResponse{Object: "chat.completion", Model: model,
		Choices: []Choice{{Message: msg, FinishReason: mapFinish(r.DoneReason, len(msg.ToolCalls) > 0)}},
		Usage:   &Usage{PromptTokens: r.PromptEvalCount, CompletionTokens: r.EvalCount, TotalTokens: r.PromptEvalCount + r.EvalCount}}, nil
}

func (ollamaEngine) NewStreamDecoder(p *Provider, model string) StreamDecoder {
	return &olStream{model: model}
}

type olStream struct {
	model   string
	started bool
	nTools  int
	finish  string
	usage   *Usage
	seed    string
}

func (*olStream) Framing() Framing { return FrameNDJSON }

func (s *olStream) chunk(d Delta, f *string) *ChatChunk {
	return &ChatChunk{Object: "chat.completion.chunk", Model: s.model, Choices: []ChunkChoice{{Delta: d, FinishReason: f}}}
}

func (s *olStream) OnEvent(ev Event, emit func(*ChatChunk) error) error {
	var r olResp
	if err := json.Unmarshal(ev.Data, &r); err != nil {
		return err
	}
	if !s.started {
		s.started = true
		s.seed = r.Model + "|" + r.CreatedAt
		if err := emit(s.chunk(Delta{Role: "assistant", Content: strPtr("")}, nil)); err != nil {
			return err
		}
	}
	if r.Message.Thinking != "" {
		if err := emit(s.chunk(Delta{ReasoningContent: r.Message.Thinking}, nil)); err != nil {
			return err
		}
	}
	if r.Message.Content != "" {
		if err := emit(s.chunk(Delta{Content: strPtr(r.Message.Content)}, nil)); err != nil {
			return err
		}
	}
	for _, tc := range r.Message.ToolCalls {
		idx := s.nTools
		s.nTools++
		if err := emit(s.chunk(Delta{ToolCalls: []ToolCallDelta{{Index: idx, ID: deterministicToolCallID(s.seed, idx), Type: "function",
			Function: FunctionCallDelta{Name: tc.Function.Name, Arguments: compactJSON(tc.Function.Arguments)}}}}, nil)); err != nil {
			return err
		}
	}
	if r.Done {
		s.finish = r.DoneReason
		s.usage = &Usage{PromptTokens: r.PromptEvalCount, CompletionTokens: r.EvalCount, TotalTokens: r.PromptEvalCount + r.EvalCount}
	}
	return nil
}

func (s *olStream) Finish(emit func(*ChatChunk) error) error {
	// tool_calls finish even when the tool call arrived before the done chunk
	// (LiteLLM reports "stop" in that case).
	f := mapFinish(s.finish, s.nTools > 0)
	if err := emit(s.chunk(Delta{}, &f)); err != nil {
		return err
	}
	if s.usage != nil {
		return emit(&ChatChunk{Object: "chat.completion.chunk", Model: s.model, Choices: []ChunkChoice{}, Usage: s.usage})
	}
	return nil
}
