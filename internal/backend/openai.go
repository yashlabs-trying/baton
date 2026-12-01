package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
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
	client  *http.Client
	caps    Capabilities
	name    string
	// modelOverride forces a backend model name while the client-facing model
	// remains whatever the client requested.
	modelOverride    string
	model            string
	maxResponseBytes int64
	retries          int
	retryBackoff     time.Duration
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
}

func NewOpenAIBackend(opt OpenAIOptions) (*OpenAIBackend, error) {
	if strings.TrimSpace(opt.BaseURL) == "" {
		return nil, errors.New("backend base URL is required")
	}
	if opt.Timeout <= 0 {
		opt.Timeout = 10 * time.Minute
	}
	if opt.MaxResponseBytes <= 0 {
		opt.MaxResponseBytes = 32 << 20
	}
	if opt.Retries < 0 {
		opt.Retries = 0
	}
	if opt.Retries > 5 {
		opt.Retries = 5
	}
	if opt.RetryBackoff <= 0 {
		opt.RetryBackoff = 200 * time.Millisecond
	}
	tr := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 3 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		Proxy:                 http.ProxyFromEnvironment,
		MaxIdleConns:          64,
		MaxIdleConnsPerHost:   32,
		IdleConnTimeout:       90 * time.Second,
		ResponseHeaderTimeout: opt.Timeout,
		ExpectContinueTimeout: time.Second,
		ForceAttemptHTTP2:     true,
	}
	return &OpenAIBackend{
		baseURL:          strings.TrimRight(opt.BaseURL, "/"),
		apiKey:           opt.APIKey,
		client:           &http.Client{Transport: tr},
		caps:             opt.Caps,
		name:             opt.Name,
		modelOverride:    opt.ModelOverride,
		model:            opt.Model,
		maxResponseBytes: opt.MaxResponseBytes,
		retries:          opt.Retries,
		retryBackoff:     opt.RetryBackoff,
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
		b.auth(req)
		resp, err := b.client.Do(req)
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

func (b *OpenAIBackend) auth(req *http.Request) {
	if b.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+b.apiKey)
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
	msgs, err := protocol.ToOpenAIMessages(req.Messages)
	if err != nil {
		return nil, err
	}
	body := map[string]any{
		"model":    b.modelName(req),
		"messages": msgs,
	}
	if len(req.Tools) > 0 {
		body["tools"] = req.OpenAITools()
		if tc := req.OpenAIToolChoiceJSON(); len(tc) > 0 {
			body["tool_choice"] = json.RawMessage(tc)
		}
		if req.ParallelToolCalls != nil {
			body["parallel_tool_calls"] = *req.ParallelToolCalls
		}
	}
	s := req.Sampling
	put := func(k string, v any) { body[k] = v }
	if s.Temperature != nil {
		put("temperature", *s.Temperature)
	}
	if s.TopP != nil {
		put("top_p", *s.TopP)
	}
	if s.TopK != nil {
		put("top_k", *s.TopK)
	}
	if s.MinP != nil {
		put("min_p", *s.MinP)
	}
	if s.MaxTokens != nil {
		put("max_tokens", *s.MaxTokens)
	}
	if s.MinTokens != nil {
		put("min_tokens", *s.MinTokens)
	}
	if len(s.Stop) > 0 {
		if len(s.Stop) == 1 {
			put("stop", s.Stop[0])
		} else {
			put("stop", s.Stop)
		}
	}
	if s.Seed != nil {
		put("seed", *s.Seed)
	}
	if s.PresencePenalty != nil {
		put("presence_penalty", *s.PresencePenalty)
	}
	if s.FrequencyPenalty != nil {
		put("frequency_penalty", *s.FrequencyPenalty)
	}
	if s.RepetitionPenalty != nil {
		put("repetition_penalty", *s.RepetitionPenalty)
	}
	if req.ResponseFormat != nil && b.caps.StructuredOutput {
		rf := map[string]any{}
		switch req.ResponseFormat.Mode {
		case protocol.ResponseFormatJSONObject:
			rf["type"] = "json_object"
		case protocol.ResponseFormatJSONSchema:
			inner := map[string]any{"name": req.ResponseFormat.Name, "schema": json.RawMessage(req.ResponseFormat.Schema), "strict": req.ResponseFormat.Strict}
			if req.ResponseFormat.Description != "" {
				inner["description"] = req.ResponseFormat.Description
			}
			rf["type"] = "json_schema"
			rf["json_schema"] = inner
		}
		if len(rf) > 0 {
			body["response_format"] = rf
		}
	}
	if stream {
		body["stream"] = true
		if req.StreamOptions.IncludeUsage {
			body["stream_options"] = map[string]bool{"include_usage": true}
		}
	}
	return json.Marshal(body)
}

func (b *OpenAIBackend) post(ctx context.Context, path string, body []byte) (*http.Response, error) {
	attempts := b.retries + 1
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		resp, err := b.postOnce(ctx, path, body)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if attempt == attempts-1 || !retryablePreHeader(err) {
			return nil, err
		}
		if ctx.Err() != nil {
			return nil, err
		}
		delay := b.retryBackoff << attempt
		if be, ok := err.(*Error); ok && be.RetryAfter > 0 {
			delay = be.RetryAfter
		}
		if delay > 2*time.Second {
			delay = 2 * time.Second
		}
		t := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			t.Stop()
			return nil, &Error{Code: "canceled", Message: ctx.Err().Error(), Cause: ctx.Err()}
		case <-t.C:
		}
	}
	return nil, lastErr
}

func retryablePreHeader(err error) bool {
	var be *Error
	if !errors.As(err, &be) {
		return false
	}
	if be.Cause != nil && errors.Is(be.Cause, context.Canceled) {
		return false
	}
	return be.Retryable
}

// postOnce performs a single upstream attempt. It returns an error before any
// response body is exposed when the status is non-2xx, so callers can safely
// retry; successful responses are streamed by the caller and are never retried.
func (b *OpenAIBackend) postOnce(ctx context.Context, path string, body []byte) (*http.Response, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, b.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	b.auth(httpReq)
	resp, err := b.client.Do(httpReq)
	if err != nil {
		if ctx.Err() != nil {
			return nil, &Error{Code: "canceled", Message: ctx.Err().Error(), Cause: ctx.Err()}
		}
		return nil, &Error{Code: "backend_unreachable", Message: err.Error(), Cause: err, Retryable: true}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		msg := strings.TrimSpace(string(raw))
		code := "backend_error"
		var env protocol.OpenAIErrorEnvelope
		if json.Unmarshal(raw, &env) == nil && env.Error.Message != "" {
			msg = env.Error.Message
			if env.Error.Code != "" {
				code = env.Error.Code
			}
		}
		return nil, &Error{
			Status: resp.StatusCode, Code: code, Message: msg,
			Retryable:  resp.StatusCode == 429 || resp.StatusCode >= 500,
			RetryAfter: protocol.ParseRetryAfter(resp.Header, 0),
		}
	}
	return resp, nil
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
	raw, err := io.ReadAll(io.LimitReader(resp.Body, b.maxResponseBytes))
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
					// Index-less continuation. Slots are assigned by id on the
					// first delta; never by position within the current chunk.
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
