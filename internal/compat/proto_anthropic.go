package compat

import (
	"encoding/json"
	"fmt"
	"strings"
)

// anthropicEngine implements the Anthropic Messages API
// (https://docs.anthropic.com/en/api/messages). One implementation serves
// every host of the protocol (Anthropic, and via base URL/auth: Bedrock-invoke,
// Vertex, Azure Foundry, MiniMax's /anthropic endpoint, ...).
type anthropicEngine struct{}

func init() { registerEngine(anthropicEngine{}) }

const anthropicDefaultMaxTokens = 4096

func (anthropicEngine) Protocol() Protocol             { return ProtoAnthropicMessages }
func (anthropicEngine) DefaultPath(stream bool) string { return "/v1/messages" }
func (anthropicEngine) ProtocolHeaders() []Header {
	return []Header{{"anthropic-version", "2023-06-01"}}
}

type antBlock struct {
	Type      string          `json:"type"`
	Text      *string         `json:"text,omitempty"`
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Content   json.RawMessage `json:"content,omitempty"`
	Source    *antSource      `json:"source,omitempty"`
	Thinking  string          `json:"thinking,omitempty"`
	Signature string          `json:"signature,omitempty"`
}

type antSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type,omitempty"`
	Data      string `json:"data,omitempty"`
	URL       string `json:"url,omitempty"`
}

type antMsg struct {
	Role    string     `json:"role"`
	Content []antBlock `json:"content"`
}

type antTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"input_schema"`
	Type        string          `json:"type,omitempty"`
}

type antReq struct {
	Model         string          `json:"model"`
	Messages      []antMsg        `json:"messages"`
	System        []antBlock      `json:"system,omitempty"`
	MaxTokens     int             `json:"max_tokens"`
	Temperature   *float64        `json:"temperature,omitempty"`
	TopP          *float64        `json:"top_p,omitempty"`
	StopSequences []string        `json:"stop_sequences,omitempty"`
	Tools         []antTool       `json:"tools,omitempty"`
	ToolChoice    json.RawMessage `json:"tool_choice,omitempty"`
	Stream        bool            `json:"stream,omitempty"`
	Metadata      *antMetadata    `json:"metadata,omitempty"`
}

type antMetadata struct {
	UserID string `json:"user_id"`
}

func textBlock(s string) antBlock { return antBlock{Type: "text", Text: &s} }

func contentToAntBlocks(req *ChatRequest, raw json.RawMessage) []antBlock {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if raw[0] == '"' {
		s, _ := req.textToken(raw)
		if s == "" {
			return nil
		}
		return []antBlock{textBlock(s)}
	}
	var parts []ContentPart
	if json.Unmarshal(raw, &parts) != nil {
		return nil
	}
	out := make([]antBlock, 0, len(parts))
	for _, p := range parts {
		switch p.Type {
		case "text":
			out = append(out, textBlock(p.Text))
		case "image_url":
			if p.ImageURL == nil {
				continue
			}
			u := p.ImageURL.URL
			if strings.HasPrefix(u, "data:") {
				// data:<media>;base64,<data>
				meta, data, _ := strings.Cut(u[5:], ",")
				media := strings.TrimSuffix(meta, ";base64")
				out = append(out, antBlock{Type: "image", Source: &antSource{Type: "base64", MediaType: media, Data: data}})
			} else {
				out = append(out, antBlock{Type: "image", Source: &antSource{Type: "url", URL: u}})
			}
		}
	}
	return out
}

func (anthropicEngine) EncodeRequest(dst []byte, req *ChatRequest, p *Provider, model string) ([]byte, error) {
	if err := rejectUnsupported(req, ProtoAnthropicMessages); err != nil {
		return nil, err
	}
	ar := antReq{Model: model, Temperature: req.Temperature, TopP: req.TopP, Stream: req.Stream,
		StopSequences: stopList(req.Stop)}
	if mt := maxTokens(req); mt != nil {
		ar.MaxTokens = *mt
	} else {
		ar.MaxTokens = anthropicDefaultMaxTokens
	}
	if req.User != "" {
		ar.Metadata = &antMetadata{UserID: req.User}
	}
	push := func(role string, blocks []antBlock) {
		if len(blocks) == 0 {
			return
		}
		if n := len(ar.Messages); n > 0 && ar.Messages[n-1].Role == role {
			ar.Messages[n-1].Content = append(ar.Messages[n-1].Content, blocks...)
			return
		}
		ar.Messages = append(ar.Messages, antMsg{Role: role, Content: blocks})
	}
	for i := range req.Messages {
		m := &req.Messages[i]
		switch m.Role {
		case "system", "developer":
			if t, ok := req.textToken(m.Content); ok && t != "" {
				ar.System = append(ar.System, textBlock(t))
			}
		case "user":
			push("user", contentToAntBlocks(req, m.Content))
		case "assistant":
			blocks := contentToAntBlocks(req, m.Content)
			for _, tc := range m.ToolCalls {
				blocks = append(blocks, antBlock{Type: "tool_use", ID: tc.ID, Name: tc.Function.Name,
					Input: argsObject(tc.Function.Arguments)})
			}
			push("assistant", blocks)
		case "tool":
			c := m.Content
			if t, ok := req.textToken(m.Content); ok {
				c, _ = json.Marshal(t)
			}
			push("user", []antBlock{{Type: "tool_result", ToolUseID: m.ToolCallID, Content: c}})
		default:
			return nil, fmt.Errorf("%w: role %q", ErrUnsupported, m.Role)
		}
	}
	tc, err := parseToolChoice(req.ToolChoice)
	if err != nil {
		return nil, err
	}
	if tc.Mode != "none" {
		for _, t := range req.Tools {
			ar.Tools = append(ar.Tools, antTool{Name: t.Function.Name, Description: t.Function.Description,
				InputSchema: schemaOrEmpty(t.Function.Parameters), Type: "custom"})
		}
	}
	if len(ar.Tools) > 0 {
		choice := map[string]any{}
		switch tc.Mode {
		case "", "auto":
			choice["type"] = "auto"
		case "required":
			choice["type"] = "any"
		case "function":
			choice["type"], choice["name"] = "tool", tc.Name
		}
		if req.ParallelToolCalls != nil && !*req.ParallelToolCalls {
			choice["disable_parallel_tool_use"] = true
		}
		ar.ToolChoice, _ = json.Marshal(choice)
	}
	b, err := json.Marshal(ar)
	if err != nil {
		return nil, err
	}
	return append(dst, b...), nil
}

type antResp struct {
	ID         string     `json:"id"`
	Model      string     `json:"model"`
	Content    []antBlock `json:"content"`
	StopReason string     `json:"stop_reason"`
	Usage      antUsage   `json:"usage"`
}

type antUsage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
}

// usage: prompt_tokens includes cached reads and cache writes (LiteLLM
// convention, keeps cost accounting consistent with OpenAI's definition).
func (u antUsage) toUsage(output int) *Usage {
	pt := u.InputTokens + u.CacheReadInputTokens + u.CacheCreationInputTokens
	us := &Usage{PromptTokens: pt, CompletionTokens: output, TotalTokens: pt + output}
	if u.CacheReadInputTokens > 0 || u.CacheCreationInputTokens > 0 {
		us.PromptTokensDetails = &PromptDetails{CachedTokens: u.CacheReadInputTokens, CacheCreationTokens: u.CacheCreationInputTokens}
	}
	return us
}

func (anthropicEngine) DecodeResponse(body []byte, p *Provider, model string) (*ChatResponse, error) {
	var r antResp
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, err
	}
	msg := ResponseMessage{Role: "assistant"}
	var text, reasoning strings.Builder
	hasText := false
	for _, b := range r.Content {
		switch b.Type {
		case "text":
			if b.Text != nil {
				text.WriteString(*b.Text)
				hasText = true
			}
		case "thinking":
			reasoning.WriteString(b.Thinking)
		case "tool_use":
			msg.ToolCalls = append(msg.ToolCalls, ToolCall{ID: b.ID, Type: "function",
				Function: FunctionCall{Name: b.Name, Arguments: compactJSON(b.Input)}})
		}
	}
	if hasText {
		msg.Content = strPtr(text.String())
	}
	msg.ReasoningContent = reasoning.String()
	return &ChatResponse{ID: r.ID, Object: "chat.completion", Model: r.Model,
		Choices: []Choice{{Index: 0, Message: msg, FinishReason: mapFinish(r.StopReason, len(msg.ToolCalls) > 0)}},
		Usage:   r.Usage.toUsage(r.Usage.OutputTokens)}, nil
}

func (anthropicEngine) NewStreamDecoder(p *Provider, model string) StreamDecoder {
	return &antStream{model: model, blockTool: map[int]int{}}
}

type antStream struct {
	id, model  string
	usage      antUsage
	blockTool  map[int]int // anthropic content block index -> OpenAI tool index
	nTools     int
	finish     string
	sentFinish bool
}

func (*antStream) Framing() Framing { return FrameSSE }

func (s *antStream) chunk(d Delta, finish *string) *ChatChunk {
	return &ChatChunk{ID: s.id, Object: "chat.completion.chunk", Model: s.model,
		Choices: []ChunkChoice{{Index: 0, Delta: d, FinishReason: finish}}}
}

func (s *antStream) OnEvent(ev Event, emit func(*ChatChunk) error) error {
	var e struct {
		Type    string `json:"type"`
		Index   int    `json:"index"`
		Message *struct {
			ID    string   `json:"id"`
			Model string   `json:"model"`
			Usage antUsage `json:"usage"`
		} `json:"message"`
		ContentBlock *antBlock `json:"content_block"`
		Delta        *struct {
			Type        string `json:"type"`
			Text        string `json:"text"`
			PartialJSON string `json:"partial_json"`
			Thinking    string `json:"thinking"`
			StopReason  string `json:"stop_reason"`
		} `json:"delta"`
		Usage *struct {
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
		Error *struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(ev.Data, &e); err != nil {
		return err
	}
	switch e.Type {
	case "message_start":
		if e.Message != nil {
			s.id = e.Message.ID
			if e.Message.Model != "" {
				s.model = e.Message.Model
			}
			s.usage = e.Message.Usage
		}
		return emit(s.chunk(Delta{Role: "assistant", Content: strPtr("")}, nil))
	case "content_block_start":
		if e.ContentBlock != nil && e.ContentBlock.Type == "tool_use" {
			idx := s.nTools
			s.blockTool[e.Index] = idx
			s.nTools++
			return emit(s.chunk(Delta{ToolCalls: []ToolCallDelta{{Index: idx, ID: e.ContentBlock.ID, Type: "function",
				Function: FunctionCallDelta{Name: e.ContentBlock.Name, Arguments: ""}}}}, nil))
		}
	case "content_block_delta":
		if e.Delta == nil {
			return nil
		}
		switch e.Delta.Type {
		case "text_delta":
			return emit(s.chunk(Delta{Content: strPtr(e.Delta.Text)}, nil))
		case "input_json_delta":
			idx, ok := s.blockTool[e.Index]
			if !ok {
				return nil
			}
			return emit(s.chunk(Delta{ToolCalls: []ToolCallDelta{{Index: idx, Function: FunctionCallDelta{Arguments: e.Delta.PartialJSON}}}}, nil))
		case "thinking_delta":
			return emit(s.chunk(Delta{ReasoningContent: e.Delta.Thinking}, nil))
		}
	case "message_delta":
		if e.Delta != nil && e.Delta.StopReason != "" {
			s.finish = e.Delta.StopReason
		}
		if e.Usage != nil {
			s.usage.OutputTokens = e.Usage.OutputTokens
		}
	case "message_stop":
		return s.Finish(emit)
	case "error":
		if e.Error != nil {
			st := 500
			if e.Error.Type == "overloaded_error" {
				st = 529
			}
			return &UpstreamError{Kind: ErrOverloaded, Status: st, ProviderType: e.Error.Type, Message: e.Error.Message, Retryable: true}
		}
	}
	return nil
}

func (s *antStream) Finish(emit func(*ChatChunk) error) error {
	if s.sentFinish {
		return nil
	}
	s.sentFinish = true
	f := mapFinish(s.finish, s.nTools > 0)
	if err := emit(s.chunk(Delta{}, &f)); err != nil {
		return err
	}
	return emit(&ChatChunk{ID: s.id, Object: "chat.completion.chunk", Model: s.model, Choices: []ChunkChoice{},
		Usage: s.usage.toUsage(s.usage.OutputTokens)})
}
