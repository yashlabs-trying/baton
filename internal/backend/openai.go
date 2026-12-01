package backend

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// OpenAIBackend talks to an OpenAI-compatible server. vLLM and
// llama.cpp-server are configured instances with different capability flags.
type OpenAIBackend struct {
	baseURL string
	apiKey  string
	tr      *Transport
	caps    Capabilities
	name    string
	// modelOverride forces a backend model name while the client-facing model
	// remains whatever the client requested.
	modelOverride string
	model         string
}

type OpenAIOptions struct {
	Name             string
	BaseURL          string
	APIKey           string
	Timeout          time.Duration
	Caps             Capabilities
	ModelOverride    string
	Model            string
	MaxResponseBytes int64
	// Retries applies only to failures before response headers arrive. It is
	// bounded by the caller's configuration and never runs after any byte has
	// been streamed to a client.
	Retries      int
	RetryBackoff time.Duration
	// Transport optionally shares one pool/retry controller with other
	// backends. Nil creates a transport from the fields above.
	Transport *Transport
}

func NewOpenAIBackend(opt OpenAIOptions) (*OpenAIBackend, error) {
	if strings.TrimSpace(opt.BaseURL) == "" {
		return nil, errors.New("backend base URL is required")
	}
	tr := opt.Transport
	if tr == nil {
		tr = NewTransport(TransportOptions{
			Timeout: opt.Timeout, Retries: opt.Retries, RetryBackoff: opt.RetryBackoff,
			MaxResponseBytes: opt.MaxResponseBytes,
		})
	}
	return &OpenAIBackend{
		baseURL:       strings.TrimRight(opt.BaseURL, "/"),
		apiKey:        opt.APIKey,
		tr:            tr,
		caps:          opt.Caps,
		name:          opt.Name,
		modelOverride: opt.ModelOverride,
		model:         opt.Model,
	}, nil
}

func (b *OpenAIBackend) Name() string               { return b.name }
func (b *OpenAIBackend) Capabilities() Capabilities { return b.caps }

func (b *OpenAIBackend) Health(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for _, path := range []string{"/health", "/v1/models"} {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.baseURL+path, nil)
		if err != nil {
			return err
		}
		b.auth(req.Header)
		resp, err := b.tr.Client().Do(req)
		if err != nil {
			continue
		}
		io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return nil
		}
	}
	return &Error{Code: "backend_unhealthy", Message: "no health endpoint responded successfully"}
}

func (b *OpenAIBackend) auth(h http.Header) {
	if b.apiKey != "" {
		h.Set("Authorization", "Bearer "+b.apiKey)
	}
}

func (b *OpenAIBackend) modelName(req *protocol.Request) string {
	if b.modelOverride != "" {
		return b.modelOverride
	}
	return req.Model
}

func (b *OpenAIBackend) buildChatBody(req *protocol.Request, stream bool) ([]byte, error) {
	// Same-protocol fast path: the strict front door has already validated the
	// bytes, and no model rewrite is needed. This avoids a large re-encode.
	if len(req.RawBody) > 0 && b.modelOverride == "" && req.Model == b.model && req.Stream == stream {
		return req.RawBody, nil
	}
	return protocol.BuildOpenAIChatBody(req, stream, b.modelName(req), b.caps.StructuredOutput)
}

func (b *OpenAIBackend) post(ctx context.Context, path string, body []byte) (*http.Response, error) {
	h := make(http.Header, 2)
	h.Set("Content-Type", "application/json")
	b.auth(h)
	return b.tr.Post(ctx, b.baseURL+path, h, body)
}

func (b *OpenAIBackend) Chat(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
	body, err := b.buildChatBody(req, false)
	if err != nil {
		return nil, err
	}
	resp, err := b.post(ctx, "/v1/chat/completions", body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, b.tr.MaxResponseBytes()))
	if err != nil {
		return nil, &Error{Code: "backend_read_error", Message: err.Error(), Cause: err, Retryable: false}
	}
	var wire protocol.OpenAIChatResponse
	if err := json.Unmarshal(raw, &wire); err != nil {
		return nil, &Error{Code: "backend_bad_json", Message: err.Error(), Cause: err}
	}
	out, err := protocol.OpenAIResponseToAgentIR(&wire)
	if err != nil {
		return nil, err
	}
	if out.Usage.Source == "" {
		out.Usage.Source = "unknown"
	}
	return out, nil
}

func (b *OpenAIBackend) ChatStream(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
	body, err := b.buildChatBody(req, true)
	if err != nil {
		return nil, "", err
	}
	resp, err := b.post(ctx, "/v1/chat/completions", body)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	dec := protocol.NewSSEDecoder(resp.Body, 8<<20)
	var usage protocol.Usage
	finish := protocol.FinishStop
	started := map[int]bool{}
	toolIDs := map[int]string{}
	slotByID := map[string]int{}
	nextSlot := 0
	lastSlot := -1
	sawTerminal := false
	for {
		payload, err := dec.Next()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, "", &Error{Code: "backend_stream_error", Message: err.Error(), Cause: err, Retryable: false}
		}
		if protocol.IsDone(payload) {
			sawTerminal = true
			break
		}
		if se := protocol.ParseJSONError(payload); se != nil {
			return nil, "", &Error{Code: se.Code, Message: se.Message, Retryable: false}
		}
		var chunk protocol.OpenAIChatChunk
		if err := json.Unmarshal(payload, &chunk); err != nil {
			return nil, "", &Error{Code: "backend_bad_chunk", Message: err.Error(), Cause: err}
		}
		if chunk.Usage != nil {
			usage = protocol.UsageFromOpenAI(chunk.Usage)
			if err := emit(protocol.StreamEvent{Type: protocol.EventUsage, Usage: &usage}); err != nil {
				return nil, "", err
			}
		}
		for _, ch := range chunk.Choices {
			d := ch.Delta
			if d.Content != nil && *d.Content != "" {
				if err := emit(protocol.StreamEvent{Type: protocol.EventContentDelta, Content: *d.Content}); err != nil {
					return nil, "", err
				}
			}
			if d.ReasoningContent != "" {
				if err := emit(protocol.StreamEvent{Type: protocol.EventReasoningDelta, Reasoning: d.ReasoningContent}); err != nil {
					return nil, "", err
				}
			}
			for _, tc := range d.ToolCalls {
				idx := -1
				switch {
				case tc.Index != nil:
					idx = *tc.Index
					if tc.ID != "" {
						slotByID[tc.ID] = idx
					}
				case tc.ID != "":
					if existing, ok := slotByID[tc.ID]; ok {
						idx = existing
					} else {
						idx = nextSlot
						nextSlot++
						slotByID[tc.ID] = idx
					}
				case lastSlot >= 0:
					idx = lastSlot
				default:
					idx = nextSlot
					nextSlot++
				}
				if idx >= nextSlot {
					nextSlot = idx + 1
				}
				lastSlot = idx
				if !started[idx] {
					started[idx] = true
					id := tc.ID
					if id == "" {
						id = toolIDs[idx]
					}
					if id == "" {
						id = fmt.Sprintf("call_%d", idx)
					}
					toolIDs[idx] = id
					if tc.ID != "" {
						slotByID[tc.ID] = idx
					}
					if err := emit(protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: idx, ID: id, Name: tc.Function.Name}}); err != nil {
						return nil, "", err
					}
				}
				if tc.Function.Arguments != "" {
					if err := emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: idx, ID: toolIDs[idx], ArgumentsDelta: tc.Function.Arguments}}); err != nil {
						return nil, "", err
					}
				}
			}
			if ch.FinishReason != nil && *ch.FinishReason != "" {
				finish = protocol.FinishReason(*ch.FinishReason)
				sawTerminal = true
				if err := emit(protocol.StreamEvent{Type: protocol.EventFinish, Finish: finish}); err != nil {
					return nil, "", err
				}
			}
		}
	}
	if !sawTerminal {
		return nil, "", &Error{Code: "backend_stream_incomplete", Message: "upstream stream ended without a finish reason or [DONE]", Retryable: false}
	}
	if usage.Source == "" {
		usage.Source = "unknown"
	}
	if usage.TotalTokens == 0 {
		usage.TotalTokens = usage.PromptTokens + usage.CompletionTokens
	}
	return &usage, finish, nil
}

func (b *OpenAIBackend) RawCompletionStream(ctx context.Context, prompt string, sampling protocol.Sampling, emit func(string) error) (*protocol.Usage, protocol.FinishReason, error) {
	body := map[string]any{
		"model":  b.model,
		"prompt": prompt,
		"stream": true,
	}
	body["stream_options"] = map[string]bool{"include_usage": true}
	if sampling.Temperature != nil {
		body["temperature"] = *sampling.Temperature
	}
	if sampling.TopP != nil {
		body["top_p"] = *sampling.TopP
	}
	if sampling.TopK != nil {
		body["top_k"] = *sampling.TopK
	}
	if sampling.MinP != nil {
		body["min_p"] = *sampling.MinP
	}
	if sampling.MaxTokens != nil {
		body["max_tokens"] = *sampling.MaxTokens
	}
	if len(sampling.Stop) > 0 {
		body["stop"] = sampling.Stop
	}
	if sampling.Seed != nil {
		body["seed"] = *sampling.Seed
	}
	if sampling.RepetitionPenalty != nil {
		body["repetition_penalty"] = *sampling.RepetitionPenalty
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, "", err
	}
	resp, err := b.post(ctx, "/v1/completions", raw)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	dec := protocol.NewSSEDecoder(resp.Body, 8<<20)
	var usage protocol.Usage
	finish := protocol.FinishStop
	sawTerminal := false
	for {
		payload, err := dec.Next()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, "", &Error{Code: "backend_stream_error", Message: err.Error(), Cause: err}
		}
		if protocol.IsDone(payload) {
			sawTerminal = true
			break
		}
		if se := protocol.ParseJSONError(payload); se != nil {
			return nil, "", &Error{Code: se.Code, Message: se.Message}
		}
		var chunk struct {
			Choices []struct {
				Text         string  `json:"text"`
				FinishReason *string `json:"finish_reason"`
			} `json:"choices"`
			Usage *protocol.OpenAIUsage `json:"usage"`
		}
		if err := json.Unmarshal(payload, &chunk); err != nil {
			return nil, "", &Error{Code: "backend_bad_chunk", Message: err.Error(), Cause: err}
		}
		if chunk.Usage != nil {
			usage = protocol.UsageFromOpenAI(chunk.Usage)
		}
		for _, ch := range chunk.Choices {
			if ch.Text != "" {
				if err := emit(ch.Text); err != nil {
					return nil, "", err
				}
			}
			if ch.FinishReason != nil && *ch.FinishReason != "" {
				finish = protocol.FinishReason(*ch.FinishReason)
				sawTerminal = true
			}
		}
	}
	if !sawTerminal {
		return nil, "", &Error{Code: "backend_stream_incomplete", Message: "upstream stream ended without a finish reason or [DONE]", Retryable: false}
	}
	if usage.Source == "" {
		usage.Source = "unknown"
	}
	return &usage, finish, nil
}
