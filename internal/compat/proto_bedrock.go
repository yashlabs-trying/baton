package compat

import (
	"encoding/json"
	"fmt"
	"strings"
)

// bedrockEngine implements the Amazon Bedrock Converse / ConverseStream API
// (https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_Converse.html).
// One engine covers every model family Bedrock hosts behind Converse.
type bedrockEngine struct{}

func init() { registerEngine(bedrockEngine{}) }

func (bedrockEngine) Protocol() Protocol { return ProtoBedrockConverse }
func (bedrockEngine) DefaultPath(stream bool) string {
	if stream {
		return "/model/{model}/converse-stream"
	}
	return "/model/{model}/converse"
}
func (bedrockEngine) ProtocolHeaders() []Header { return nil }

type brBlock struct {
	Text       *string       `json:"text,omitempty"`
	ToolUse    *brToolUse    `json:"toolUse,omitempty"`
	ToolResult *brToolResult `json:"toolResult,omitempty"`
	Image      *brImage      `json:"image,omitempty"`
	Reasoning  *struct {
		ReasoningText *struct {
			Text string `json:"text"`
		} `json:"reasoningText,omitempty"`
	} `json:"reasoningContent,omitempty"`
}
type brToolUse struct {
	ToolUseID string          `json:"toolUseId"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
}
type brToolResult struct {
	ToolUseID string    `json:"toolUseId"`
	Content   []brBlock `json:"content"`
}
type brImage struct {
	Format string `json:"format"`
	Source struct {
		Bytes string `json:"bytes"`
	} `json:"source"`
}
type brMsg struct {
	Role    string    `json:"role"`
	Content []brBlock `json:"content"`
}
type brToolSpec struct {
	ToolSpec struct {
		Name        string `json:"name"`
		Description string `json:"description,omitempty"`
		InputSchema struct {
			JSON json.RawMessage `json:"json"`
		} `json:"inputSchema"`
	} `json:"toolSpec"`
}
type brReq struct {
	Messages                     []brMsg         `json:"messages"`
	System                       []brBlock       `json:"system,omitempty"`
	InferenceConfig              map[string]any  `json:"inferenceConfig,omitempty"`
	ToolConfig                   json.RawMessage `json:"toolConfig,omitempty"`
	AdditionalModelRequestFields map[string]any  `json:"additionalModelRequestFields"`
}

func contentToBrBlocks(req *ChatRequest, raw json.RawMessage) ([]brBlock, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	if raw[0] == '"' {
		s, _ := req.textToken(raw)
		if s == "" {
			return nil, nil
		}
		return []brBlock{{Text: &s}}, nil
	}
	var parts []ContentPart
	if err := json.Unmarshal(raw, &parts); err != nil {
		return nil, err
	}
	var out []brBlock
	for _, p := range parts {
		switch p.Type {
		case "text":
			t := p.Text
			out = append(out, brBlock{Text: &t})
		case "image_url":
			if p.ImageURL == nil || !strings.HasPrefix(p.ImageURL.URL, "data:image/") {
				return nil, fmt.Errorf("%w: Bedrock Converse needs inline (data:) images", ErrUnsupported)
			}
			meta, data, _ := strings.Cut(p.ImageURL.URL[len("data:image/"):], ",")
			img := &brImage{Format: strings.TrimSuffix(meta, ";base64")}
			img.Source.Bytes = data
			out = append(out, brBlock{Image: img})
		}
	}
	return out, nil
}

func (bedrockEngine) EncodeRequest(dst []byte, req *ChatRequest, p *Provider, model string) ([]byte, error) {
	if err := rejectUnsupported(req, ProtoBedrockConverse); err != nil {
		return nil, err
	}
	br := brReq{AdditionalModelRequestFields: map[string]any{}}
	push := func(role string, blocks []brBlock) {
		if len(blocks) == 0 {
			return
		}
		if n := len(br.Messages); n > 0 && br.Messages[n-1].Role == role {
			br.Messages[n-1].Content = append(br.Messages[n-1].Content, blocks...)
			return
		}
		br.Messages = append(br.Messages, brMsg{Role: role, Content: blocks})
	}
	for i := range req.Messages {
		m := &req.Messages[i]
		switch m.Role {
		case "system", "developer":
			if t, ok := req.textToken(m.Content); ok && t != "" {
				br.System = append(br.System, brBlock{Text: &t})
			}
		case "user":
			b, err := contentToBrBlocks(req, m.Content)
			if err != nil {
				return nil, err
			}
			push("user", b)
		case "assistant":
			b, err := contentToBrBlocks(req, m.Content)
			if err != nil {
				return nil, err
			}
			for _, tc := range m.ToolCalls {
				b = append(b, brBlock{ToolUse: &brToolUse{ToolUseID: tc.ID, Name: tc.Function.Name, Input: argsObject(tc.Function.Arguments)}})
			}
			push("assistant", b)
		case "tool":
			t, _ := req.textToken(m.Content)
			push("user", []brBlock{{ToolResult: &brToolResult{ToolUseID: m.ToolCallID, Content: []brBlock{{Text: &t}}}}})
		default:
			return nil, fmt.Errorf("%w: role %q", ErrUnsupported, m.Role)
		}
	}
	ic := map[string]any{}
	if mt := maxTokens(req); mt != nil {
		ic["maxTokens"] = *mt
	}
	if req.Temperature != nil {
		ic["temperature"] = *req.Temperature
	}
	if req.TopP != nil {
		ic["topP"] = *req.TopP
	}
	if s := stopList(req.Stop); len(s) > 0 {
		ic["stopSequences"] = s
	}
	if len(ic) > 0 {
		br.InferenceConfig = ic
	}
	tc, err := parseToolChoice(req.ToolChoice)
	if err != nil {
		return nil, err
	}
	if len(req.Tools) > 0 && tc.Mode != "none" {
		specs := make([]brToolSpec, 0, len(req.Tools))
		for _, t := range req.Tools {
			var s brToolSpec
			s.ToolSpec.Name, s.ToolSpec.Description = t.Function.Name, t.Function.Description
			s.ToolSpec.InputSchema.JSON = schemaOrEmpty(t.Function.Parameters)
			specs = append(specs, s)
		}
		cfg := map[string]any{"tools": specs}
		switch tc.Mode {
		case "", "auto":
			cfg["toolChoice"] = map[string]any{"auto": map[string]any{}}
		case "required":
			cfg["toolChoice"] = map[string]any{"any": map[string]any{}}
		case "function":
			cfg["toolChoice"] = map[string]any{"tool": map[string]any{"name": tc.Name}}
		}
		br.ToolConfig, _ = json.Marshal(cfg)
	}
	b, err := json.Marshal(br)
	if err != nil {
		return nil, err
	}
	return append(dst, b...), nil
}

type brUsage struct {
	InputTokens           int `json:"inputTokens"`
	OutputTokens          int `json:"outputTokens"`
	TotalTokens           int `json:"totalTokens"`
	CacheReadInputTokens  int `json:"cacheReadInputTokens"`
	CacheWriteInputTokens int `json:"cacheWriteInputTokens"`
}

func (u brUsage) toUsage() *Usage {
	pt := u.InputTokens + u.CacheReadInputTokens + u.CacheWriteInputTokens
	us := &Usage{PromptTokens: pt, CompletionTokens: u.OutputTokens, TotalTokens: pt + u.OutputTokens}
	if u.CacheReadInputTokens > 0 || u.CacheWriteInputTokens > 0 {
		us.PromptTokensDetails = &PromptDetails{CachedTokens: u.CacheReadInputTokens, CacheCreationTokens: u.CacheWriteInputTokens}
	}
	return us
}

func (bedrockEngine) DecodeResponse(body []byte, p *Provider, model string) (*ChatResponse, error) {
	var r struct {
		Output struct {
			Message brMsg `json:"message"`
		} `json:"output"`
		StopReason string  `json:"stopReason"`
		Usage      brUsage `json:"usage"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, err
	}
	msg := ResponseMessage{Role: "assistant"}
	var text, reasoning strings.Builder
	hasText := false
	for _, b := range r.Output.Message.Content {
		switch {
		case b.Text != nil:
			text.WriteString(*b.Text)
			hasText = true
		case b.ToolUse != nil:
			msg.ToolCalls = append(msg.ToolCalls, ToolCall{ID: b.ToolUse.ToolUseID, Type: "function",
				Function: FunctionCall{Name: b.ToolUse.Name, Arguments: compactJSON(b.ToolUse.Input)}})
		case b.Reasoning != nil && b.Reasoning.ReasoningText != nil:
			reasoning.WriteString(b.Reasoning.ReasoningText.Text)
		}
	}
	if hasText {
		msg.Content = strPtr(text.String())
	}
	msg.ReasoningContent = reasoning.String()
	return &ChatResponse{Object: "chat.completion", Model: model,
		Choices: []Choice{{Message: msg, FinishReason: mapFinish(r.StopReason, len(msg.ToolCalls) > 0)}},
		Usage:   r.Usage.toUsage()}, nil
}

func (bedrockEngine) NewStreamDecoder(p *Provider, model string) StreamDecoder {
	return &brStream{model: model, blockTool: map[int]int{}}
}

type brStream struct {
	model     string
	blockTool map[int]int
	nTools    int
	finish    string
	usage     *Usage
	done      bool
}

func (*brStream) Framing() Framing { return FrameAWSEventStream }

func (s *brStream) chunk(d Delta, f *string) *ChatChunk {
	return &ChatChunk{Object: "chat.completion.chunk", Model: s.model, Choices: []ChunkChoice{{Delta: d, FinishReason: f}}}
}

func (s *brStream) OnEvent(ev Event, emit func(*ChatChunk) error) error {
	var e struct {
		ContentBlockIndex int `json:"contentBlockIndex"`
		Start             *struct {
			ToolUse *struct {
				ToolUseID string `json:"toolUseId"`
				Name      string `json:"name"`
			} `json:"toolUse"`
		} `json:"start"`
		Delta *struct {
			Text    *string `json:"text"`
			ToolUse *struct {
				Input string `json:"input"`
			} `json:"toolUse"`
			Reasoning *struct {
				Text string `json:"text"`
			} `json:"reasoningContent"`
		} `json:"delta"`
		StopReason string   `json:"stopReason"`
		Usage      *brUsage `json:"usage"`
	}
	if err := json.Unmarshal(ev.Data, &e); err != nil {
		return err
	}
	switch ev.Name {
	case "messageStart":
		return emit(s.chunk(Delta{Role: "assistant", Content: strPtr("")}, nil))
	case "contentBlockStart":
		if e.Start != nil && e.Start.ToolUse != nil {
			idx := s.nTools
			s.blockTool[e.ContentBlockIndex] = idx
			s.nTools++
			return emit(s.chunk(Delta{ToolCalls: []ToolCallDelta{{Index: idx, ID: e.Start.ToolUse.ToolUseID, Type: "function",
				Function: FunctionCallDelta{Name: e.Start.ToolUse.Name}}}}, nil))
		}
	case "contentBlockDelta":
		if e.Delta == nil {
			return nil
		}
		switch {
		case e.Delta.Text != nil:
			return emit(s.chunk(Delta{Content: e.Delta.Text}, nil))
		case e.Delta.ToolUse != nil:
			idx, ok := s.blockTool[e.ContentBlockIndex]
			if !ok {
				return nil
			}
			return emit(s.chunk(Delta{ToolCalls: []ToolCallDelta{{Index: idx, Function: FunctionCallDelta{Arguments: e.Delta.ToolUse.Input}}}}, nil))
		case e.Delta.Reasoning != nil:
			return emit(s.chunk(Delta{ReasoningContent: e.Delta.Reasoning.Text}, nil))
		}
	case "messageStop":
		s.finish = e.StopReason
	case "metadata":
		if e.Usage != nil {
			s.usage = e.Usage.toUsage()
		}
	}
	return nil
}

func (s *brStream) Finish(emit func(*ChatChunk) error) error {
	if s.done {
		return nil
	}
	s.done = true
	f := mapFinish(s.finish, s.nTools > 0)
	if err := emit(s.chunk(Delta{}, &f)); err != nil {
		return err
	}
	if s.usage != nil {
		return emit(&ChatChunk{Object: "chat.completion.chunk", Model: s.model, Choices: []ChunkChoice{}, Usage: s.usage})
	}
	return nil
}
