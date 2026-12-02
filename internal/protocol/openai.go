package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/yashlabs-opensource/baton/internal/parser"
)

// OpenAI Chat Completions wire types. These are intentionally close to the
// published schema so that agent clients need no translation on the client
// side. Unknown top-level fields are rejected by DecodeOpenAIChatRequest:
// silently ignoring a semantic the gateway cannot honor is forbidden.

type OpenAIChatRequest struct {
	Model               string                `json:"model"`
	Messages            []OpenAIChatMessage   `json:"messages"`
	Tools               []OpenAITool          `json:"tools,omitempty"`
	ToolChoice          json.RawMessage       `json:"tool_choice,omitempty"`
	ParallelToolCalls   *bool                 `json:"parallel_tool_calls,omitempty"`
	Temperature         *float64              `json:"temperature,omitempty"`
	TopP                *float64              `json:"top_p,omitempty"`
	TopK                *int                  `json:"top_k,omitempty"`
	MinP                *float64              `json:"min_p,omitempty"`
	MaxTokens           *int                  `json:"max_tokens,omitempty"`
	MaxCompletionTokens *int                  `json:"max_completion_tokens,omitempty"`
	MinTokens           *int                  `json:"min_tokens,omitempty"`
	Stop                json.RawMessage       `json:"stop,omitempty"`
	Seed                *int64                `json:"seed,omitempty"`
	PresencePenalty     *float64              `json:"presence_penalty,omitempty"`
	FrequencyPenalty    *float64              `json:"frequency_penalty,omitempty"`
	RepetitionPenalty   *float64              `json:"repetition_penalty,omitempty"`
	N                   *int                  `json:"n,omitempty"`
	Stream              bool                  `json:"stream,omitempty"`
	StreamOptions       *OpenAIStreamOptions  `json:"stream_options,omitempty"`
	Logprobs            *bool                 `json:"logprobs,omitempty"`
	TopLogprobs         *int                  `json:"top_logprobs,omitempty"`
	ResponseFormat      *OpenAIResponseFormat `json:"response_format,omitempty"`
	Metadata            map[string]string     `json:"metadata,omitempty"`
	User                string                `json:"user,omitempty"`
	ServiceTier         string                `json:"service_tier,omitempty"`
	Store               *bool                 `json:"store,omitempty"`
	ReasoningEffort     string                `json:"reasoning_effort,omitempty"`
}

type OpenAIStreamOptions struct {
	IncludeUsage bool `json:"include_usage,omitempty"`
}

type OpenAIChatMessage struct {
	Role             string           `json:"role"`
	Content          json.RawMessage  `json:"content,omitempty"`
	Name             string           `json:"name,omitempty"`
	ToolCalls        []OpenAIToolCall `json:"tool_calls,omitempty"`
	ToolCallID       string           `json:"tool_call_id,omitempty"`
	ReasoningContent string           `json:"reasoning_content,omitempty"`
	Refusal          string           `json:"refusal,omitempty"`
}

type OpenAIToolCall struct {
	ID       string             `json:"id,omitempty"`
	Type     string             `json:"type,omitempty"`
	Index    *int               `json:"index,omitempty"`
	Function OpenAIFunctionCall `json:"function"`
}

type OpenAIFunctionCall struct {
	Name      string `json:"name,omitempty"`
	Arguments string `json:"arguments"`
}

type OpenAITool struct {
	Type     string            `json:"type"`
	Function OpenAIFunctionDef `json:"function"`
}

type OpenAIFunctionDef struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
	Strict      bool            `json:"strict,omitempty"`
}

type OpenAIResponseFormat struct {
	Type       string            `json:"type"`
	JSONSchema *OpenAIJSONSchema `json:"json_schema,omitempty"`
}

type OpenAIJSONSchema struct {
	Name        string          `json:"name,omitempty"`
	Description string          `json:"description,omitempty"`
	Schema      json.RawMessage `json:"schema,omitempty"`
	Strict      bool            `json:"strict,omitempty"`
}

type OpenAIChatResponse struct {
	ID                string         `json:"id"`
	Object            string         `json:"object"`
	Created           int64          `json:"created"`
	Model             string         `json:"model"`
	Choices           []OpenAIChoice `json:"choices"`
	Usage             *OpenAIUsage   `json:"usage,omitempty"`
	SystemFingerprint string         `json:"system_fingerprint,omitempty"`
}

type OpenAIChoice struct {
	Index        int             `json:"index"`
	Message      OpenAIMessage   `json:"message"`
	FinishReason *string         `json:"finish_reason"`
	Logprobs     json.RawMessage `json:"logprobs,omitempty"`
}

type OpenAIMessage struct {
	Role             string           `json:"role"`
	Content          *string          `json:"content"`
	ReasoningContent string           `json:"reasoning_content,omitempty"`
	Refusal          string           `json:"refusal,omitempty"`
	ToolCalls        []OpenAIToolCall `json:"tool_calls,omitempty"`
}

type OpenAIUsage struct {
	PromptTokens            int                           `json:"prompt_tokens"`
	CompletionTokens        int                           `json:"completion_tokens"`
	TotalTokens             int                           `json:"total_tokens"`
	PromptTokensDetails     *OpenAIPromptTokenDetails     `json:"prompt_tokens_details,omitempty"`
	CompletionTokensDetails *OpenAICompletionTokenDetails `json:"completion_tokens_details,omitempty"`
}

type OpenAIPromptTokenDetails struct {
	CachedTokens int `json:"cached_tokens"`
}

type OpenAICompletionTokenDetails struct {
	ReasoningTokens int `json:"reasoning_tokens,omitempty"`
}

type OpenAIChatChunk struct {
	ID                string              `json:"id"`
	Object            string              `json:"object"`
	Created           int64               `json:"created"`
	Model             string              `json:"model"`
	Choices           []OpenAIChunkChoice `json:"choices"`
	Usage             *OpenAIUsage        `json:"usage,omitempty"`
	SystemFingerprint string              `json:"system_fingerprint,omitempty"`
}

type OpenAIChunkChoice struct {
	Index        int             `json:"index"`
	Delta        OpenAIDelta     `json:"delta"`
	FinishReason *string         `json:"finish_reason"`
	Logprobs     json.RawMessage `json:"logprobs,omitempty"`
}

type OpenAIDelta struct {
	Role             string           `json:"role,omitempty"`
	Content          *string          `json:"content,omitempty"`
	ReasoningContent string           `json:"reasoning_content,omitempty"`
	Refusal          string           `json:"refusal,omitempty"`
	ToolCalls        []OpenAIToolCall `json:"tool_calls,omitempty"`
}

// OpenAIErrorEnvelope is the OpenAI-compatible error shape.
type OpenAIErrorEnvelope struct {
	Error OpenAIError `json:"error"`
}

type OpenAIError struct {
	Message string          `json:"message"`
	Type    string          `json:"type"`
	Param   string          `json:"param,omitempty"`
	Code    string          `json:"code,omitempty"`
	Details json.RawMessage `json:"details,omitempty"`
}

// DecodeOpenAIChatRequest decodes a request with strict top-level and message
// field handling. Known unsupported semantics are rejected with typed errors.
func DecodeOpenAIChatRequest(body []byte) (*OpenAIChatRequest, error) {
	// Reject duplicate JSON keys and invalid JSON before the schema decoder,
	// which would otherwise resolve duplicates last-wins.
	sc := parser.NewScanner(parser.Limits{MaxDepth: 128, MaxBytes: len(body) + 1})
	if err := sc.Feed(body, func(parser.Event) error { return nil }); err != nil {
		return nil, fmt.Errorf("invalid OpenAI chat request: %w", err)
	}
	if err := sc.Finish(); err != nil {
		return nil, fmt.Errorf("invalid OpenAI chat request: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var req OpenAIChatRequest
	if err := dec.Decode(&req); err != nil {
		return nil, fmt.Errorf("invalid OpenAI chat request: %w", err)
	}
	if dec.More() {
		return nil, errors.New("invalid OpenAI chat request: trailing data after JSON object")
	}
	if strings.TrimSpace(req.Model) == "" {
		return nil, errors.New("model is required")
	}
	if len(req.Messages) == 0 {
		return nil, errors.New("messages is required")
	}
	return &req, nil
}

// ToAgentIR converts a decoded OpenAI request into AgentIR. It returns a
// CapabilityError when a requested semantic cannot be preserved.
func (r *OpenAIChatRequest) ToAgentIR() (*Request, error) {
	out := &Request{
		Protocol: ProtocolOpenAIChat,
		Model:    r.Model,
		Stream:   r.Stream,
		Sampling: Sampling{
			Temperature:       r.Temperature,
			TopP:              r.TopP,
			TopK:              r.TopK,
			MinP:              r.MinP,
			Seed:              r.Seed,
			PresencePenalty:   r.PresencePenalty,
			FrequencyPenalty:  r.FrequencyPenalty,
			RepetitionPenalty: r.RepetitionPenalty,
			Logprobs:          r.Logprobs,
			TopLogprobs:       r.TopLogprobs,
		},
		Metadata: r.Metadata,
	}
	stop, err := decodeStop(r.Stop)
	if err != nil {
		return nil, err
	}
	out.Sampling.Stop = stop
	if r.MaxCompletionTokens != nil {
		out.Sampling.MaxTokens = r.MaxCompletionTokens
	} else {
		out.Sampling.MaxTokens = r.MaxTokens
	}
	out.Sampling.MinTokens = r.MinTokens
	if r.N != nil && *r.N > 1 {
		return nil, &CapabilityError{Feature: "n>1", Detail: "multiple choices are not supported in Phase 1"}
	}
	if r.StreamOptions != nil {
		out.StreamOptions.IncludeUsage = r.StreamOptions.IncludeUsage
	}
	if r.ServiceTier != "" && r.ServiceTier != "auto" && r.ServiceTier != "default" {
		return nil, &CapabilityError{Feature: "service_tier", Detail: r.ServiceTier}
	}
	if r.Store != nil && *r.Store {
		return nil, &CapabilityError{Feature: "store", Detail: "server-side response storage is not implemented"}
	}
	if r.ReasoningEffort != "" {
		return nil, &CapabilityError{Feature: "reasoning_effort", Detail: "not supported by the pinned Phase 1 model profile"}
	}

	for i, m := range r.Messages {
		msg, err := m.toAgentIR()
		if err != nil {
			return nil, fmt.Errorf("messages[%d]: %w", i, err)
		}
		out.Messages = append(out.Messages, msg)
	}

	for i, t := range r.Tools {
		if t.Type != "" && t.Type != "function" {
			return nil, &CapabilityError{Feature: "tool.type", Detail: t.Type}
		}
		if strings.TrimSpace(t.Function.Name) == "" {
			return nil, fmt.Errorf("tools[%d].function.name is required", i)
		}
		params := t.Function.Parameters
		if len(params) == 0 {
			params = json.RawMessage(`{"type":"object","properties":{}}`)
		}
		out.Tools = append(out.Tools, Tool{
			Name:        t.Function.Name,
			Description: t.Function.Description,
			Parameters:  params,
			Strict:      t.Function.Strict,
		})
	}

	if len(r.ToolChoice) > 0 {
		tc, err := decodeToolChoice(r.ToolChoice)
		if err != nil {
			return nil, err
		}
		out.ToolChoice = tc
	}
	if out.ToolChoice == nil && len(out.Tools) > 0 {
		out.ToolChoice = &ToolChoice{Mode: ToolChoiceAuto}
	}
	if out.ToolChoice != nil && out.ToolChoice.Mode == ToolChoiceNone && len(out.Tools) > 0 {
		// Keep tools in the IR so the prompt can preserve them if the backend
		// requires a single rendering path; enforcement happens before rendering.
	}
	out.ParallelToolCalls = r.ParallelToolCalls

	if r.ResponseFormat != nil {
		rf, err := r.ResponseFormat.toAgentIR()
		if err != nil {
			return nil, err
		}
		out.ResponseFormat = rf
	}
	if r.User != "" {
		if out.Metadata == nil {
			out.Metadata = map[string]string{}
		}
		if _, ok := out.Metadata["openai_user"]; !ok {
			out.Metadata["openai_user"] = r.User
		}
	}
	return out, nil
}

func (m *OpenAIChatMessage) toAgentIR() (Message, error) {
	msg := Message{Role: Role(m.Role), Name: m.Name, Reasoning: m.ReasoningContent}
	switch Role(m.Role) {
	case RoleSystem, RoleDeveloper, RoleUser, RoleAssistant, RoleTool:
	default:
		return msg, fmt.Errorf("unsupported role %q", m.Role)
	}
	blocks, err := decodeOpenAIContent(m.Content)
	if err != nil {
		return msg, err
	}
	msg.Content = blocks
	for _, tc := range m.ToolCalls {
		if tc.Function.Name == "" {
			return msg, errors.New("assistant tool_call.function.name is required")
		}
		args := tc.Function.Arguments
		if strings.TrimSpace(args) == "" {
			args = "{}"
		}
		if !json.Valid([]byte(args)) {
			return msg, errors.New("assistant tool_call.function.arguments is not valid JSON")
		}
		var compact bytes.Buffer
		if err := json.Compact(&compact, []byte(args)); err != nil {
			return msg, errors.New("assistant tool_call.function.arguments is not valid JSON")
		}
		msg.ToolCalls = append(msg.ToolCalls, ToolCall{
			ID:        tc.ID,
			Name:      tc.Function.Name,
			Arguments: json.RawMessage(compact.Bytes()),
		})
	}
	if m.Role == string(RoleTool) {
		if m.ToolCallID == "" {
			return msg, errors.New("tool message requires tool_call_id")
		}
		msg.ToolCallID = m.ToolCallID
	}
	return msg, nil
}

func decodeOpenAIContent(raw json.RawMessage) ([]ContentBlock, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, err
		}
		if s == "" {
			return nil, nil
		}
		return []ContentBlock{{Type: ContentText, Text: s}}, nil
	}
	var parts []struct {
		Type     string `json:"type"`
		Text     string `json:"text"`
		Refusal  string `json:"refusal"`
		ImageURL *struct {
			URL    string `json:"url"`
			Detail string `json:"detail"`
		} `json:"image_url"`
		InputAudio *struct {
			Data   string `json:"data"`
			Format string `json:"format"`
		} `json:"input_audio"`
	}
	if err := json.Unmarshal(raw, &parts); err != nil {
		return nil, fmt.Errorf("content must be a string or an array of content parts: %w", err)
	}
	out := make([]ContentBlock, 0, len(parts))
	for _, p := range parts {
		switch p.Type {
		case "text", "input_text", "output_text":
			out = append(out, ContentBlock{Type: ContentText, Text: p.Text})
		case "refusal":
			out = append(out, ContentBlock{Type: ContentRefusal, Refusal: p.Refusal})
		case "image_url":
			if p.ImageURL == nil || p.ImageURL.URL == "" {
				return nil, errors.New("image_url part requires image_url.url")
			}
			out = append(out, ContentBlock{Type: ContentImage, ImageURL: p.ImageURL.URL, ImageDetail: p.ImageURL.Detail})
		case "input_audio":
			if p.InputAudio == nil || p.InputAudio.Data == "" {
				return nil, errors.New("input_audio part requires input_audio.data")
			}
			out = append(out, ContentBlock{Type: ContentInputAudio, AudioData: p.InputAudio.Data, AudioFormat: p.InputAudio.Format})
		default:
			return nil, &CapabilityError{Feature: "content_part.type", Detail: p.Type}
		}
	}
	return out, nil
}

func decodeStop(raw json.RawMessage) ([]string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		if s == "" {
			return nil, nil
		}
		return []string{s}, nil
	}
	var list []string
	if err := json.Unmarshal(raw, &list); err == nil {
		return list, nil
	}
	return nil, errors.New("stop must be a string or an array of strings")
}

func decodeToolChoice(raw json.RawMessage) (*ToolChoice, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		switch s {
		case "auto", "none", "required":
			return &ToolChoice{Mode: ToolChoiceMode(s)}, nil
		default:
			return nil, &CapabilityError{Feature: "tool_choice", Detail: s}
		}
	}
	var obj struct {
		Type     string `json:"type"`
		Function struct {
			Name string `json:"name"`
		} `json:"function"`
	}
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, fmt.Errorf("invalid tool_choice: %w", err)
	}
	if obj.Type != "function" || obj.Function.Name == "" {
		return nil, &CapabilityError{Feature: "tool_choice", Detail: string(raw)}
	}
	return &ToolChoice{Mode: ToolChoiceNamed, Name: obj.Function.Name}, nil
}

func (r *OpenAIResponseFormat) toAgentIR() (*ResponseFormat, error) {
	switch r.Type {
	case "", "text":
		return nil, nil
	case "json_object":
		return &ResponseFormat{Mode: ResponseFormatJSONObject}, nil
	case "json_schema":
		if r.JSONSchema == nil || len(r.JSONSchema.Schema) == 0 {
			return nil, errors.New("response_format.json_schema.schema is required")
		}
		return &ResponseFormat{
			Mode:        ResponseFormatJSONSchema,
			Name:        r.JSONSchema.Name,
			Description: r.JSONSchema.Description,
			Schema:      r.JSONSchema.Schema,
			Strict:      r.JSONSchema.Strict,
		}, nil
	default:
		return nil, &CapabilityError{Feature: "response_format.type", Detail: r.Type}
	}
}

// ToOpenAIWire converts AgentIR tools back to the OpenAI request shape for a
// backend call. It preserves order and is the only preferred serialization for
// the backend adapter.
func (r *Request) OpenAITools() []OpenAITool {
	if len(r.Tools) == 0 {
		return nil
	}
	out := make([]OpenAITool, 0, len(r.Tools))
	for _, t := range r.Tools {
		out = append(out, OpenAITool{
			Type: "function",
			Function: OpenAIFunctionDef{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  t.Parameters,
				Strict:      t.Strict,
			},
		})
	}
	return out
}

// OpenAIToolChoiceJSON renders the canonical choice for the backend.
func (r *Request) OpenAIToolChoiceJSON() json.RawMessage {
	if r.ToolChoice == nil {
		return nil
	}
	switch r.ToolChoice.Mode {
	case ToolChoiceAuto, ToolChoiceNone, ToolChoiceRequired:
		b, _ := json.Marshal(string(r.ToolChoice.Mode))
		return b
	case ToolChoiceNamed:
		b, _ := json.Marshal(map[string]any{
			"type":     "function",
			"function": map[string]string{"name": r.ToolChoice.Name},
		})
		return b
	}
	return nil
}

// UsageFromOpenAI converts backend usage into canonical usage.
func UsageFromOpenAI(u *OpenAIUsage) Usage {
	if u == nil {
		return Usage{}
	}
	out := Usage{
		Source:           "backend",
		PromptTokens:     u.PromptTokens,
		CompletionTokens: u.CompletionTokens,
		TotalTokens:      u.TotalTokens,
	}
	if u.PromptTokensDetails != nil {
		out.CachedTokens = u.PromptTokensDetails.CachedTokens
		out.CacheObserved = true
	}
	if u.CompletionTokensDetails != nil {
		out.ReasoningTokens = u.CompletionTokensDetails.ReasoningTokens
	}
	return out
}
