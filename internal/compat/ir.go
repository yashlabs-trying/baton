// Package compat is Baton's native provider-compatibility engine (prototype).
//
// The canonical intermediate representation is the OpenAI Chat Completions
// schema — the same lingua franca LiteLLM uses — but Baton only materialises it
// when a request actually has to cross protocols. Same-protocol traffic stays
// as raw bytes (see fastpath.go).
package compat

import (
	"bytes"
	"encoding/json"
	"strings"
)

// ChatRequest is the subset of the OpenAI chat request that cross-protocol
// engines need to understand. Every top-level key that is not modelled here is
// preserved verbatim in Extra so nothing is silently lost.
type ChatRequest struct {
	Model               string          `json:"model"`
	Messages            []Message       `json:"messages"`
	Tools               []Tool          `json:"tools,omitempty"`
	ToolChoice          json.RawMessage `json:"tool_choice,omitempty"`
	Temperature         *float64        `json:"temperature,omitempty"`
	TopP                *float64        `json:"top_p,omitempty"`
	MaxTokens           *int            `json:"max_tokens,omitempty"`
	MaxCompletionTokens *int            `json:"max_completion_tokens,omitempty"`
	Stop                json.RawMessage `json:"stop,omitempty"`
	Stream              bool            `json:"stream,omitempty"`
	StreamOptions       *StreamOptions  `json:"stream_options,omitempty"`
	ResponseFormat      json.RawMessage `json:"response_format,omitempty"`
	Seed                *int64          `json:"seed,omitempty"`
	N                   *int            `json:"n,omitempty"`
	User                string          `json:"user,omitempty"`
	PresencePenalty     *float64        `json:"presence_penalty,omitempty"`
	FrequencyPenalty    *float64        `json:"frequency_penalty,omitempty"`
	ParallelToolCalls   *bool           `json:"parallel_tool_calls,omitempty"`
	ReasoningEffort     string          `json:"reasoning_effort,omitempty"`

	Extra map[string]json.RawMessage `json:"-"`

	raw *rawStore // zero-copy string contents for cross-protocol encoding (fastdecode.go)

	// schemaPolicy and schemaChanges carry the provider schema-translation
	// policy into EncodeRequest and the recorded changes back out.
	schemaPolicy    geminiPolicy
	openapiNullable bool
	schemaChanges   []SchemaChange
	// toolNames is the provider tool-name bijection set by EncodeRequest when
	// the target protocol restricts tool names (nil = identity).
	toolNames *ToolNameMap
}

type StreamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

type Message struct {
	Role       string          `json:"role"`
	Content    json.RawMessage `json:"content,omitempty"` // string | []ContentPart | null
	Name       string          `json:"name,omitempty"`
	ToolCalls  []ToolCall      `json:"tool_calls,omitempty"`
	ToolCallID string          `json:"tool_call_id,omitempty"`
}

type ContentPart struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	ImageURL *struct {
		URL    string `json:"url"`
		Detail string `json:"detail,omitempty"`
	} `json:"image_url,omitempty"`
}

type ToolCall struct {
	Index    *int         `json:"index,omitempty"`
	ID       string       `json:"id,omitempty"`
	Type     string       `json:"type,omitempty"`
	Function FunctionCall `json:"function"`
}

type FunctionCall struct {
	Name      string `json:"name,omitempty"`
	Arguments string `json:"arguments"`
}

type Tool struct {
	Type     string      `json:"type"`
	Function FunctionDef `json:"function"`
}

type FunctionDef struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
	Strict      *bool           `json:"strict,omitempty"`
}

var knownRequestKeys = map[string]struct{}{
	"model": {}, "messages": {}, "tools": {}, "tool_choice": {}, "temperature": {}, "top_p": {},
	"max_tokens": {}, "max_completion_tokens": {}, "stop": {}, "stream": {}, "stream_options": {},
	"response_format": {}, "seed": {}, "n": {}, "user": {}, "presence_penalty": {},
	"frequency_penalty": {}, "parallel_tool_calls": {}, "reasoning_effort": {},
}

// UnmarshalJSON decodes the modelled fields and keeps every other top-level key.
func (r *ChatRequest) UnmarshalJSON(b []byte) error {
	type plain ChatRequest
	if err := json.Unmarshal(b, (*plain)(r)); err != nil {
		return err
	}
	return ScanTopLevel(b, func(k KeySpan) bool {
		if _, ok := knownRequestKeys[k.Key]; !ok {
			if r.Extra == nil {
				r.Extra = make(map[string]json.RawMessage, 2)
			}
			r.Extra[strings.Clone(k.Key)] = append(json.RawMessage(nil), b[k.ValStart:k.ValEnd]...)
		}
		return true
	})
}

// ContentText returns the text of a message content (string or concatenated text parts).
func ContentText(raw json.RawMessage) (string, bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return "", false
	}
	if raw[0] == '"' {
		var s string
		if json.Unmarshal(raw, &s) == nil {
			return s, true
		}
		return "", false
	}
	var parts []ContentPart
	if json.Unmarshal(raw, &parts) != nil {
		return "", false
	}
	var buf bytes.Buffer
	for _, p := range parts {
		if p.Type == "text" {
			buf.WriteString(p.Text)
		}
	}
	return buf.String(), true
}

// ---------------------------------------------------------------- responses

type ChatResponse struct {
	ID                string   `json:"id"`
	Object            string   `json:"object"`
	Created           int64    `json:"created"`
	Model             string   `json:"model"`
	Choices           []Choice `json:"choices"`
	Usage             *Usage   `json:"usage,omitempty"`
	SystemFingerprint string   `json:"system_fingerprint,omitempty"`
}

type Choice struct {
	Index        int             `json:"index"`
	Message      ResponseMessage `json:"message"`
	FinishReason string          `json:"finish_reason"`
}

type ResponseMessage struct {
	Role             string     `json:"role"`
	Content          *string    `json:"content"`
	ToolCalls        []ToolCall `json:"tool_calls,omitempty"`
	ReasoningContent string     `json:"reasoning_content,omitempty"`
}

type Usage struct {
	PromptTokens            int                `json:"prompt_tokens"`
	CompletionTokens        int                `json:"completion_tokens"`
	TotalTokens             int                `json:"total_tokens"`
	PromptTokensDetails     *PromptDetails     `json:"prompt_tokens_details,omitempty"`
	CompletionTokensDetails *CompletionDetails `json:"completion_tokens_details,omitempty"`
}

type PromptDetails struct {
	CachedTokens        int `json:"cached_tokens"`
	CacheCreationTokens int `json:"cache_creation_tokens,omitempty"`
}

type CompletionDetails struct {
	ReasoningTokens int `json:"reasoning_tokens"`
}

// ---------------------------------------------------------------- stream chunks

type ChatChunk struct {
	ID      string        `json:"id"`
	Object  string        `json:"object"`
	Created int64         `json:"created"`
	Model   string        `json:"model"`
	Choices []ChunkChoice `json:"choices"`
	Usage   *Usage        `json:"usage,omitempty"`
}

type ChunkChoice struct {
	Index        int     `json:"index"`
	Delta        Delta   `json:"delta"`
	FinishReason *string `json:"finish_reason"`
}

type Delta struct {
	Role             string          `json:"role,omitempty"`
	Content          *string         `json:"content,omitempty"`
	ReasoningContent string          `json:"reasoning_content,omitempty"`
	ToolCalls        []ToolCallDelta `json:"tool_calls,omitempty"`
}

type ToolCallDelta struct {
	Index    int               `json:"index"`
	ID       string            `json:"id,omitempty"`
	Type     string            `json:"type,omitempty"`
	Function FunctionCallDelta `json:"function"`
}

type FunctionCallDelta struct {
	Name      string `json:"name,omitempty"`
	Arguments string `json:"arguments"`
}

func strPtr(s string) *string { return &s }
