package compat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// geminiEngine implements Google's generateContent protocol
// (https://ai.google.dev/api/generate-content). AI Studio and Vertex share it;
// only base URL and auth differ.
type geminiEngine struct{}

func init() { registerEngine(geminiEngine{}) }

func (geminiEngine) Protocol() Protocol { return ProtoGeminiGenerateContent }
func (geminiEngine) DefaultPath(stream bool) string {
	if stream {
		return "/models/{model}:streamGenerateContent"
	}
	return "/models/{model}:generateContent"
}
func (geminiEngine) ProtocolHeaders() []Header { return nil }

type gemPart struct {
	Text             *string          `json:"text,omitempty"`
	Thought          bool             `json:"thought,omitempty"`
	FunctionCall     *gemFunctionCall `json:"function_call,omitempty"`
	FunctionCallC    *gemFunctionCall `json:"functionCall,omitempty"` // responses use camelCase
	FunctionResponse *gemFuncResp     `json:"function_response,omitempty"`
	InlineData       *gemInline       `json:"inline_data,omitempty"`
	FileData         *gemFile         `json:"file_data,omitempty"`
}

type gemFunctionCall struct {
	Name string          `json:"name"`
	Args json.RawMessage `json:"args"`
}
type gemFuncResp struct {
	Name     string          `json:"name"`
	Response json.RawMessage `json:"response"`
}
type gemInline struct {
	MimeType string `json:"mime_type"`
	Data     string `json:"data"`
}
type gemFile struct {
	MimeType string `json:"mime_type,omitempty"`
	FileURI  string `json:"file_uri"`
}
type gemContent struct {
	Role  string    `json:"role,omitempty"`
	Parts []gemPart `json:"parts"`
}
type gemFuncDecl struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
}
type gemTool struct {
	FunctionDeclarations []gemFuncDecl `json:"function_declarations"`
}
type gemReq struct {
	Contents          []gemContent    `json:"contents"`
	SystemInstruction *gemContent     `json:"system_instruction,omitempty"`
	Tools             []gemTool       `json:"tools,omitempty"`
	ToolConfig        json.RawMessage `json:"toolConfig,omitempty"`
	GenerationConfig  map[string]any  `json:"generationConfig,omitempty"`
}

// cleanSchema removes JSON-Schema keywords the Gemini API rejects. Trigger-gated:
// the schema is only decoded when one of the keywords is present.
func cleanSchema(raw json.RawMessage) json.RawMessage {
	if !bytes.Contains(raw, []byte(`"additionalProperties"`)) && !bytes.Contains(raw, []byte(`"$schema"`)) {
		return raw
	}
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return raw
	}
	var walk func(any)
	walk = func(x any) {
		switch t := x.(type) {
		case map[string]any:
			delete(t, "additionalProperties")
			delete(t, "$schema")
			for _, c := range t {
				walk(c)
			}
		case []any:
			for _, c := range t {
				walk(c)
			}
		}
	}
	walk(v)
	b, _ := json.Marshal(v)
	return b
}

func contentToGemParts(req *ChatRequest, raw json.RawMessage) []gemPart {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if raw[0] == '"' {
		s, _ := req.textToken(raw)
		return []gemPart{{Text: &s}}
	}
	var parts []ContentPart
	if json.Unmarshal(raw, &parts) != nil {
		return nil
	}
	out := make([]gemPart, 0, len(parts))
	for _, p := range parts {
		switch p.Type {
		case "text":
			t := p.Text
			out = append(out, gemPart{Text: &t})
		case "image_url":
			if p.ImageURL == nil {
				continue
			}
			u := p.ImageURL.URL
			if strings.HasPrefix(u, "data:") {
				meta, data, _ := strings.Cut(u[5:], ",")
				out = append(out, gemPart{InlineData: &gemInline{MimeType: strings.TrimSuffix(meta, ";base64"), Data: data}})
			} else {
				out = append(out, gemPart{FileData: &gemFile{FileURI: u}})
			}
		}
	}
	return out
}

func (geminiEngine) EncodeRequest(dst []byte, req *ChatRequest, p *Provider, model string) ([]byte, error) {
	gr := gemReq{}
	names := toolNames(req.Messages)
	push := func(role string, parts []gemPart) {
		if len(parts) == 0 {
			return
		}
		if n := len(gr.Contents); n > 0 && gr.Contents[n-1].Role == role {
			gr.Contents[n-1].Parts = append(gr.Contents[n-1].Parts, parts...)
			return
		}
		gr.Contents = append(gr.Contents, gemContent{Role: role, Parts: parts})
	}
	for i := range req.Messages {
		m := &req.Messages[i]
		switch m.Role {
		case "system", "developer":
			if t, ok := req.textToken(m.Content); ok && t != "" {
				if gr.SystemInstruction == nil {
					gr.SystemInstruction = &gemContent{}
				}
				gr.SystemInstruction.Parts = append(gr.SystemInstruction.Parts, gemPart{Text: &t})
			}
		case "user":
			push("user", contentToGemParts(req, m.Content))
		case "assistant":
			parts := []gemPart{}
			if t, ok := req.textToken(m.Content); ok && t != "" {
				parts = append(parts, gemPart{Text: &t})
			}
			for _, tc := range m.ToolCalls {
				parts = append(parts, gemPart{FunctionCall: &gemFunctionCall{Name: tc.Function.Name, Args: argsObject(tc.Function.Arguments)}})
			}
			push("model", parts)
		case "tool":
			t, _ := req.textToken(m.Content)
			resp, _ := json.Marshal(map[string]string{"content": t})
			name := names[m.ToolCallID]
			if name == "" {
				name = m.Name
			}
			push("user", []gemPart{{FunctionResponse: &gemFuncResp{Name: name, Response: resp}}})
		default:
			return nil, fmt.Errorf("%w: role %q", ErrUnsupported, m.Role)
		}
	}
	tc, err := parseToolChoice(req.ToolChoice)
	if err != nil {
		return nil, err
	}
	if len(req.Tools) > 0 {
		decls := make([]gemFuncDecl, 0, len(req.Tools))
		for _, t := range req.Tools {
			decls = append(decls, gemFuncDecl{Name: t.Function.Name, Description: t.Function.Description,
				Parameters: cleanSchema(t.Function.Parameters)})
		}
		gr.Tools = []gemTool{{FunctionDeclarations: decls}}
		fc := map[string]any{}
		switch tc.Mode {
		case "", "auto":
			fc["mode"] = "AUTO"
		case "none":
			fc["mode"] = "NONE"
		case "required":
			fc["mode"] = "ANY"
		case "function":
			fc["mode"], fc["allowed_function_names"] = "ANY", []string{tc.Name}
		}
		gr.ToolConfig, _ = json.Marshal(map[string]any{"functionCallingConfig": fc})
	}
	gc := map[string]any{}
	if req.Temperature != nil {
		gc["temperature"] = *req.Temperature
	}
	if req.TopP != nil {
		gc["top_p"] = *req.TopP
	}
	if mt := maxTokens(req); mt != nil {
		gc["max_output_tokens"] = *mt
	}
	if s := stopList(req.Stop); len(s) > 0 {
		gc["stop_sequences"] = s
	}
	if req.N != nil {
		gc["candidate_count"] = *req.N
	}
	if req.Seed != nil {
		gc["seed"] = *req.Seed
	}
	if req.PresencePenalty != nil {
		gc["presence_penalty"] = *req.PresencePenalty
	}
	if req.FrequencyPenalty != nil {
		gc["frequency_penalty"] = *req.FrequencyPenalty
	}
	if mode, schema, err := responseFormat(req.ResponseFormat); err != nil {
		return nil, err
	} else if mode != "" {
		gc["response_mime_type"] = "application/json"
		if mode == "json_schema" {
			gc["response_schema"] = json.RawMessage(schema)
		}
	}
	if len(gc) > 0 {
		gr.GenerationConfig = gc
	}
	b, err := json.Marshal(gr)
	if err != nil {
		return nil, err
	}
	return append(dst, b...), nil
}

type gemResp struct {
	Candidates []struct {
		Content      gemContent `json:"content"`
		FinishReason string     `json:"finishReason"`
		Index        int        `json:"index"`
	} `json:"candidates"`
	UsageMetadata *struct {
		PromptTokenCount        int `json:"promptTokenCount"`
		CandidatesTokenCount    int `json:"candidatesTokenCount"`
		ThoughtsTokenCount      int `json:"thoughtsTokenCount"`
		TotalTokenCount         int `json:"totalTokenCount"`
		CachedContentTokenCount int `json:"cachedContentTokenCount"`
	} `json:"usageMetadata"`
	ModelVersion string `json:"modelVersion"`
	ResponseID   string `json:"responseId"`
}

func (r *gemResp) usage() *Usage {
	if r.UsageMetadata == nil {
		return nil
	}
	u := r.UsageMetadata
	ct := u.CandidatesTokenCount + u.ThoughtsTokenCount
	total := u.TotalTokenCount
	if total == 0 {
		total = u.PromptTokenCount + ct
	}
	us := &Usage{PromptTokens: u.PromptTokenCount, CompletionTokens: ct, TotalTokens: total}
	if u.CachedContentTokenCount > 0 {
		us.PromptTokensDetails = &PromptDetails{CachedTokens: u.CachedContentTokenCount}
	}
	if u.ThoughtsTokenCount > 0 {
		us.CompletionTokensDetails = &CompletionDetails{ReasoningTokens: u.ThoughtsTokenCount}
	}
	return us
}

func gemCall(p *gemPart) *gemFunctionCall {
	if p.FunctionCall != nil {
		return p.FunctionCall
	}
	return p.FunctionCallC
}

func (geminiEngine) DecodeResponse(body []byte, p *Provider, model string) (*ChatResponse, error) {
	var r gemResp
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, err
	}
	out := &ChatResponse{ID: r.ResponseID, Object: "chat.completion", Model: model, Usage: r.usage()}
	seed := r.ResponseID + "|" + model
	for ci, c := range r.Candidates {
		msg := ResponseMessage{Role: "assistant"}
		var text, reasoning strings.Builder
		hasText := false
		for i := range c.Content.Parts {
			part := &c.Content.Parts[i]
			if fc := gemCall(part); fc != nil {
				msg.ToolCalls = append(msg.ToolCalls, ToolCall{ID: deterministicToolCallID(seed, len(msg.ToolCalls)+ci*1000),
					Type: "function", Function: FunctionCall{Name: fc.Name, Arguments: compactJSON(fc.Args)}})
				continue
			}
			if part.Text != nil {
				if part.Thought {
					reasoning.WriteString(*part.Text)
				} else {
					text.WriteString(*part.Text)
					hasText = true
				}
			}
		}
		if hasText {
			msg.Content = strPtr(text.String())
		}
		msg.ReasoningContent = reasoning.String()
		out.Choices = append(out.Choices, Choice{Index: c.Index, Message: msg,
			FinishReason: mapFinish(c.FinishReason, len(msg.ToolCalls) > 0)})
	}
	return out, nil
}

func (geminiEngine) NewStreamDecoder(p *Provider, model string) StreamDecoder {
	return &gemStream{model: model}
}

type gemStream struct {
	model, id string
	started   bool
	nTools    int
	finish    string
	usage     *Usage
}

func (*gemStream) Framing() Framing { return FrameSSE }

func (s *gemStream) chunk(d Delta, finish *string) *ChatChunk {
	return &ChatChunk{ID: s.id, Object: "chat.completion.chunk", Model: s.model,
		Choices: []ChunkChoice{{Index: 0, Delta: d, FinishReason: finish}}}
}

func (s *gemStream) OnEvent(ev Event, emit func(*ChatChunk) error) error {
	var r gemResp
	if err := json.Unmarshal(ev.Data, &r); err != nil {
		return err
	}
	if s.id == "" {
		s.id = r.ResponseID
	}
	if !s.started {
		s.started = true
		if err := emit(s.chunk(Delta{Role: "assistant", Content: strPtr("")}, nil)); err != nil {
			return err
		}
	}
	if u := r.usage(); u != nil {
		s.usage = u
	}
	for _, c := range r.Candidates {
		if c.FinishReason != "" {
			s.finish = c.FinishReason
		}
		for i := range c.Content.Parts {
			part := &c.Content.Parts[i]
			if fc := gemCall(part); fc != nil {
				idx := s.nTools
				s.nTools++
				if err := emit(s.chunk(Delta{ToolCalls: []ToolCallDelta{{Index: idx,
					ID: deterministicToolCallID(s.id+"|"+s.model, idx), Type: "function",
					Function: FunctionCallDelta{Name: fc.Name, Arguments: compactJSON(fc.Args)}}}}, nil)); err != nil {
					return err
				}
				continue
			}
			if part.Text != nil && *part.Text != "" {
				d := Delta{}
				if part.Thought {
					d.ReasoningContent = *part.Text
				} else {
					d.Content = strPtr(*part.Text)
				}
				if err := emit(s.chunk(d, nil)); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (s *gemStream) Finish(emit func(*ChatChunk) error) error {
	f := mapFinish(s.finish, s.nTools > 0)
	if err := emit(s.chunk(Delta{}, &f)); err != nil {
		return err
	}
	if s.usage != nil {
		return emit(&ChatChunk{ID: s.id, Object: "chat.completion.chunk", Model: s.model, Choices: []ChunkChoice{}, Usage: s.usage})
	}
	return nil
}
