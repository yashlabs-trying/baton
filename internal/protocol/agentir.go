// Package protocol defines Baton's canonical agent inference representation
// (AgentIR) and the wire protocols it translates to and from.
//
// AgentIR is the single internal form for an inference request. Protocol
// adapters must preserve message order, roles, content blocks, tool
// definitions, tool-call IDs, tool results, parallel calls, reasoning fields,
// multimodal content, generation parameters, stop conditions, usage, and
// streaming lifecycle semantics. Anything an adapter cannot represent must
// produce a typed capability error rather than silent degradation.
package protocol

import (
	"encoding/json"
	"time"
)

// Protocol identifies an agent-facing wire protocol.
type Protocol string

const (
	ProtocolOpenAIChat      Protocol = "openai.chat_completions"
	ProtocolOpenAIResponses Protocol = "openai.responses"
	ProtocolAnthropic       Protocol = "anthropic.messages"
)

// Role is a canonical conversation role.
type Role string

const (
	RoleSystem    Role = "system"
	RoleDeveloper Role = "developer"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// ContentType enumerates canonical content block kinds.
type ContentType string

const (
	ContentText       ContentType = "text"
	ContentImage      ContentType = "image_url"
	ContentInputAudio ContentType = "input_audio"
	ContentRefusal    ContentType = "refusal"
	ContentToolCall   ContentType = "tool_call"
	ContentToolResult ContentType = "tool_result"
)

// ContentBlock is one ordered element of a message. Type determines which
// fields are populated. Unknown protocol blocks are preserved in Extension.
type ContentBlock struct {
	Type ContentType `json:"type"`

	Text    string `json:"text,omitempty"`
	Refusal string `json:"refusal,omitempty"`

	ImageURL    string `json:"image_url,omitempty"`
	ImageDetail string `json:"image_detail,omitempty"`

	AudioData   string `json:"audio_data,omitempty"`
	AudioFormat string `json:"audio_format,omitempty"`

	ToolCallID string          `json:"tool_call_id,omitempty"`
	ToolCall   *ToolCall       `json:"tool_call,omitempty"`
	ToolResult json.RawMessage `json:"tool_result,omitempty"`

	Extension map[string]json.RawMessage `json:"extension,omitempty"`
}

// ToolCall is a canonical model-requested tool invocation. Arguments is the
// exact JSON text supplied or derived from the model; Baton never invents
// argument values.
type ToolCall struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

// ToolResult carries the result of executing a tool call.
type ToolResult struct {
	ToolCallID string          `json:"tool_call_id"`
	Name       string          `json:"name,omitempty"`
	Content    json.RawMessage `json:"content,omitempty"`
	IsError    bool            `json:"is_error,omitempty"`
}

// Message is one canonical conversation turn.
type Message struct {
	Role       Role           `json:"role"`
	Content    []ContentBlock `json:"content,omitempty"`
	Name       string         `json:"name,omitempty"`
	ToolCallID string         `json:"tool_call_id,omitempty"`
	ToolCalls  []ToolCall     `json:"tool_calls,omitempty"`

	// Reasoning preserves backend-specific reasoning text. It is only
	// populated when the selected backend exposes it.
	Reasoning string `json:"reasoning,omitempty"`

	// Extension preserves protocol-specific fields that AgentIR does not
	// model semantically but must round-trip when possible.
	Extension map[string]json.RawMessage `json:"extension,omitempty"`
}

// Text returns the concatenated text blocks of a message.
func (m Message) Text() string {
	out := ""
	for _, b := range m.Content {
		if b.Type == ContentText || b.Type == ContentRefusal {
			out += b.Text + b.Refusal
		}
	}
	return out
}

// Tool describes a callable function exposed to the model.
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
	Strict      bool            `json:"strict,omitempty"`
	// Extension preserves provider-specific tool fields.
	Extension map[string]json.RawMessage `json:"extension,omitempty"`
}

// ToolChoiceMode is the canonical tool selection mode.
type ToolChoiceMode string

const (
	ToolChoiceAuto     ToolChoiceMode = "auto"
	ToolChoiceNone     ToolChoiceMode = "none"
	ToolChoiceRequired ToolChoiceMode = "required"
	ToolChoiceNamed    ToolChoiceMode = "named"
)

// ToolChoice expresses tool selection intent.
type ToolChoice struct {
	Mode ToolChoiceMode `json:"mode"`
	Name string         `json:"name,omitempty"`
}

// ResponseFormatMode enumerates supported output format requests.
type ResponseFormatMode string

const (
	ResponseFormatText       ResponseFormatMode = "text"
	ResponseFormatJSONObject ResponseFormatMode = "json_object"
	ResponseFormatJSONSchema ResponseFormatMode = "json_schema"
)

// ResponseFormat is a canonical output-format constraint.
type ResponseFormat struct {
	Mode        ResponseFormatMode `json:"mode"`
	Name        string             `json:"name,omitempty"`
	Description string             `json:"description,omitempty"`
	Schema      json.RawMessage    `json:"schema,omitempty"`
	Strict      bool               `json:"strict,omitempty"`
}

// Sampling holds generation parameters. Pointer fields distinguish "unset"
// (use backend/model defaults) from explicit zero values.
type Sampling struct {
	Temperature       *float64 `json:"temperature,omitempty"`
	TopP              *float64 `json:"top_p,omitempty"`
	TopK              *int     `json:"top_k,omitempty"`
	MinP              *float64 `json:"min_p,omitempty"`
	MaxTokens         *int     `json:"max_tokens,omitempty"`
	MinTokens         *int     `json:"min_tokens,omitempty"`
	Stop              []string `json:"stop,omitempty"`
	Seed              *int64   `json:"seed,omitempty"`
	PresencePenalty   *float64 `json:"presence_penalty,omitempty"`
	FrequencyPenalty  *float64 `json:"frequency_penalty,omitempty"`
	RepetitionPenalty *float64 `json:"repetition_penalty,omitempty"`
	Logprobs          *bool    `json:"logprobs,omitempty"`
	TopLogprobs       *int     `json:"top_logprobs,omitempty"`
}

// StreamOptions captures streaming lifecycle requests.
type StreamOptions struct {
	IncludeUsage bool `json:"include_usage,omitempty"`
}

// Request is the canonical AgentIR request.
type Request struct {
	ID       string    `json:"id"`
	Protocol Protocol  `json:"protocol"`
	Model    string    `json:"model"`
	Messages []Message `json:"messages,omitempty"`

	Tools []Tool `json:"tools,omitempty"`
	// OriginalTools is the immutable authorized tool catalog when a model-facing
	// shortlist is applied. Validation always uses this set; Tools is the
	// derived model-facing representation.
	OriginalTools     []Tool      `json:"-"`
	ToolChoice        *ToolChoice `json:"tool_choice,omitempty"`
	ParallelToolCalls *bool       `json:"parallel_tool_calls,omitempty"`

	ResponseFormat *ResponseFormat `json:"response_format,omitempty"`
	Sampling       Sampling        `json:"sampling"`

	Stream        bool          `json:"stream,omitempty"`
	StreamOptions StreamOptions `json:"stream_options,omitempty"`

	// Metadata is client-supplied and non-semantic. Sensitive values must not
	// be persisted by default.
	Metadata map[string]string `json:"metadata,omitempty"`

	// Extensions preserves unmodelled protocol fields.
	Extensions map[string]json.RawMessage `json:"extensions,omitempty"`

	// RawBody is the original OpenAI Chat request bytes. It may be forwarded
	// unchanged only when the backend model matches, avoiding a redundant
	// decode/encode on large bodies. It is never persisted or logged.
	RawBody []byte `json:"-"`
}

// Usage is canonical token accounting. CachedTokens is only set when the
// backend reports it; zero must not be interpreted as "no cache" unless
// CacheObserved is true.
type Usage struct {
	PromptTokens     int  `json:"prompt_tokens"`
	CompletionTokens int  `json:"completion_tokens"`
	TotalTokens      int  `json:"total_tokens"`
	ReasoningTokens  int  `json:"reasoning_tokens,omitempty"`
	CachedTokens     int  `json:"cached_tokens,omitempty"`
	CacheObserved    bool `json:"cache_observed,omitempty"`
	// Source is backend, tokenizer, or unknown. It is internal evidence and is
	// not emitted on the OpenAI wire.
	Source string `json:"source,omitempty"`
}

// FinishReason is a canonical stop cause.
type FinishReason string

const (
	FinishStop      FinishReason = "stop"
	FinishLength    FinishReason = "length"
	FinishToolCalls FinishReason = "tool_calls"
	FinishContent   FinishReason = "content_filter"
	FinishError     FinishReason = "error"
)

// Response is a canonical non-streaming completion.
type Response struct {
	ID        string       `json:"id"`
	Model     string       `json:"model"`
	CreatedAt time.Time    `json:"created_at"`
	Message   Message      `json:"message"`
	Finish    FinishReason `json:"finish_reason"`
	Usage     Usage        `json:"usage"`
}

// CapabilityError reports a semantic the current adapter or backend cannot
// represent. Callers must surface it rather than degrade silently.
type CapabilityError struct {
	Feature string `json:"feature"`
	Detail  string `json:"detail"`
}

func (e *CapabilityError) Error() string {
	if e.Detail == "" {
		return "unsupported capability: " + e.Feature
	}
	return "unsupported capability: " + e.Feature + ": " + e.Detail
}
