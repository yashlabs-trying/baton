package protocol

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// StreamEventType enumerates canonical streaming lifecycle events.
type StreamEventType string

const (
	EventContentDelta   StreamEventType = "content_delta"
	EventReasoningDelta StreamEventType = "reasoning_delta"
	EventToolCallStart  StreamEventType = "tool_call_start"
	EventToolCallArgs   StreamEventType = "tool_call_args"
	EventToolCallEnd    StreamEventType = "tool_call_end"
	EventFinish         StreamEventType = "finish"
	EventUsage          StreamEventType = "usage"
	EventError          StreamEventType = "error"
)

// ToolCallStream is a canonical incremental tool-call event payload.
type ToolCallStream struct {
	Index          int    `json:"index"`
	ID             string `json:"id,omitempty"`
	Name           string `json:"name,omitempty"`
	ArgumentsDelta string `json:"arguments_delta,omitempty"`
	Done           bool   `json:"done,omitempty"`
}

// StreamEvent is the canonical event emitted by the reliability engine and
// consumed by protocol encoders.
type StreamEvent struct {
	Type      StreamEventType `json:"type"`
	Content   string          `json:"content,omitempty"`
	Reasoning string          `json:"reasoning,omitempty"`
	ToolCall  *ToolCallStream `json:"tool_call,omitempty"`
	Finish    FinishReason    `json:"finish,omitempty"`
	Usage     *Usage          `json:"usage,omitempty"`
	Error     *StreamError    `json:"error,omitempty"`
}

// StreamError is a typed protocol error safe to expose to clients.
type StreamError struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Param     string `json:"param,omitempty"`
	Retryable bool   `json:"retryable,omitempty"`
	// Details is machine-readable evidence (e.g. schema violations). It must
	// never contain raw secrets.
	Details json.RawMessage `json:"details,omitempty"`
}

func (e *StreamError) Error() string { return e.Code + ": " + e.Message }

// EventSink consumes canonical events. Implementations must not block
// indefinitely; callers own deadlines.
type EventSink interface {
	Emit(ctx context.Context, ev StreamEvent) error
}

// --- OpenAI SSE encoding ---

// OpenAISSEWriter renders canonical events as OpenAI Chat Completions chunks.
// Tool-call argument fragments are only written when the caller emits
// EventToolCallArgs, i.e. after the reliability engine has decided the bytes
// are deliverable.
type OpenAISSEWriter struct {
	mu           sync.Mutex
	w            http.ResponseWriter
	flusher      http.Flusher
	id           string
	model        string
	created      int64
	includeUsage bool
	started      bool
	finished     bool
	wroteUsage   bool
	writeErr     error
}

func NewOpenAISSEWriter(w http.ResponseWriter, id, model string, includeUsage bool) *OpenAISSEWriter {
	f, _ := w.(http.Flusher)
	return &OpenAISSEWriter{
		w: w, flusher: f, id: id, model: model,
		created: time.Now().Unix(), includeUsage: includeUsage,
	}
}

func (s *OpenAISSEWriter) WriteHeader() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.writeHeaderLocked()
}

func (s *OpenAISSEWriter) writeHeaderLocked() {
	if s.started {
		return
	}
	s.started = true
	h := s.w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache, no-transform")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no")
	s.w.WriteHeader(http.StatusOK)
}

func (s *OpenAISSEWriter) writeChunk(chunk OpenAIChatChunk) error {
	if s.writeErr != nil {
		return s.writeErr
	}
	b, err := json.Marshal(chunk)
	if err != nil {
		s.writeErr = err
		return err
	}
	if _, err := s.w.Write([]byte("data: ")); err != nil {
		s.writeErr = err
		return err
	}
	if _, err := s.w.Write(b); err != nil {
		s.writeErr = err
		return err
	}
	if _, err := s.w.Write([]byte("\n\n")); err != nil {
		s.writeErr = err
		return err
	}
	if s.flusher != nil {
		s.flusher.Flush()
	}
	return nil
}

// Emit implements EventSink.
func (s *OpenAISSEWriter) Emit(ctx context.Context, ev StreamEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.writeErr != nil {
		return s.writeErr
	}
	if s.finished {
		return errors.New("SSE writer already finished")
	}
	if !s.started {
		s.writeHeaderLocked()
		role := "assistant"
		if err := s.writeChunk(OpenAIChatChunk{
			ID: s.id, Object: "chat.completion.chunk", Created: s.created, Model: s.model,
			Choices: []OpenAIChunkChoice{{Index: 0, Delta: OpenAIDelta{Role: role}}},
		}); err != nil {
			return err
		}
	}
	switch ev.Type {
	case EventContentDelta:
		text := ev.Content
		return s.writeChunk(OpenAIChatChunk{
			ID: s.id, Object: "chat.completion.chunk", Created: s.created, Model: s.model,
			Choices: []OpenAIChunkChoice{{Index: 0, Delta: OpenAIDelta{Content: &text}}},
		})
	case EventReasoningDelta:
		return s.writeChunk(OpenAIChatChunk{
			ID: s.id, Object: "chat.completion.chunk", Created: s.created, Model: s.model,
			Choices: []OpenAIChunkChoice{{Index: 0, Delta: OpenAIDelta{ReasoningContent: ev.Reasoning}}},
		})
	case EventToolCallStart:
		if ev.ToolCall == nil {
			return errors.New("tool_call_start missing payload")
		}
		idx := ev.ToolCall.Index
		return s.writeChunk(OpenAIChatChunk{
			ID: s.id, Object: "chat.completion.chunk", Created: s.created, Model: s.model,
			Choices: []OpenAIChunkChoice{{Index: 0, Delta: OpenAIDelta{ToolCalls: []OpenAIToolCall{{
				Index: &idx, ID: ev.ToolCall.ID, Type: "function",
				Function: OpenAIFunctionCall{Name: ev.ToolCall.Name, Arguments: ""},
			}}}}},
		})
	case EventToolCallArgs:
		if ev.ToolCall == nil {
			return errors.New("tool_call_args missing payload")
		}
		idx := ev.ToolCall.Index
		return s.writeChunk(OpenAIChatChunk{
			ID: s.id, Object: "chat.completion.chunk", Created: s.created, Model: s.model,
			Choices: []OpenAIChunkChoice{{Index: 0, Delta: OpenAIDelta{ToolCalls: []OpenAIToolCall{{
				Index:    &idx,
				Function: OpenAIFunctionCall{Arguments: ev.ToolCall.ArgumentsDelta},
			}}}}},
		})
	case EventToolCallEnd:
		return nil
	case EventFinish:
		reason := string(ev.Finish)
		if reason == "" {
			reason = "stop"
		}
		if err := s.writeChunk(OpenAIChatChunk{
			ID: s.id, Object: "chat.completion.chunk", Created: s.created, Model: s.model,
			Choices: []OpenAIChunkChoice{{Index: 0, Delta: OpenAIDelta{}, FinishReason: &reason}},
		}); err != nil {
			return err
		}
		return nil
	case EventUsage:
		if !s.includeUsage || ev.Usage == nil {
			return nil
		}
		u := usageToOpenAI(*ev.Usage)
		s.wroteUsage = true
		return s.writeChunk(OpenAIChatChunk{
			ID: s.id, Object: "chat.completion.chunk", Created: s.created, Model: s.model,
			Choices: []OpenAIChunkChoice{}, Usage: u,
		})
	case EventError:
		if ev.Error == nil {
			return errors.New("error event missing payload")
		}
		return s.writeError(*ev.Error)
	}
	return nil
}

func (s *OpenAISSEWriter) writeError(e StreamError) error {
	b, _ := json.Marshal(OpenAIErrorEnvelope{Error: OpenAIError{
		Message: e.Message, Type: "gateway_error", Param: e.Param, Code: e.Code, Details: e.Details,
	}})
	if _, err := s.w.Write([]byte("data: ")); err != nil {
		s.writeErr = err
		return err
	}
	if _, err := s.w.Write(b); err != nil {
		s.writeErr = err
		return err
	}
	if _, err := s.w.Write([]byte("\n\n")); err != nil {
		s.writeErr = err
		return err
	}
	if s.flusher != nil {
		s.flusher.Flush()
	}
	return nil
}

// Finish writes the terminal [DONE] marker. It is idempotent.
func (s *OpenAISSEWriter) Finish(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.finished {
		return s.writeErr
	}
	s.finished = true
	if !s.started {
		s.started = true
		h := s.w.Header()
		h.Set("Content-Type", "text/event-stream")
		h.Set("Cache-Control", "no-cache, no-transform")
		h.Set("X-Accel-Buffering", "no")
		s.w.WriteHeader(http.StatusOK)
	}
	if s.writeErr != nil {
		return s.writeErr
	}
	if _, err := s.w.Write([]byte("data: [DONE]\n\n")); err != nil {
		s.writeErr = err
		return err
	}
	if s.flusher != nil {
		s.flusher.Flush()
	}
	return nil
}

func usageToOpenAI(u Usage) *OpenAIUsage {
	out := &OpenAIUsage{
		PromptTokens: u.PromptTokens, CompletionTokens: u.CompletionTokens, TotalTokens: u.TotalTokens,
	}
	if u.TotalTokens == 0 {
		out.TotalTokens = u.PromptTokens + u.CompletionTokens
	}
	if u.CacheObserved {
		out.PromptTokensDetails = &OpenAIPromptTokenDetails{CachedTokens: u.CachedTokens}
	}
	if u.ReasoningTokens > 0 {
		out.CompletionTokensDetails = &OpenAICompletionTokenDetails{ReasoningTokens: u.ReasoningTokens}
	}
	return out
}

// --- OpenAI SSE decoding ---

// SSEDecoder decodes server-sent events with a bounded line and event size.
type SSEDecoder struct {
	r          *bufio.Reader
	maxEvent   int
	eventBytes int
}

func NewSSEDecoder(r io.Reader, maxEventBytes int) *SSEDecoder {
	if maxEventBytes <= 0 {
		maxEventBytes = 1 << 20
	}
	br := bufio.NewReaderSize(r, 64*1024)
	return &SSEDecoder{r: br, maxEvent: maxEventBytes}
}

// Next returns the data payload of the next event. Comments and empty
// keep-alives are skipped. io.EOF is returned at end of stream.
func (d *SSEDecoder) Next() ([]byte, error) {
	var data bytes.Buffer
	for {
		line, err := d.r.ReadBytes('\n')
		if len(line) > 0 {
			d.eventBytes += len(line)
			if d.eventBytes > d.maxEvent {
				return nil, fmt.Errorf("SSE event exceeds %d bytes", d.maxEvent)
			}
			line = bytes.TrimSuffix(line, []byte("\n"))
			line = bytes.TrimSuffix(line, []byte("\r"))
			if len(line) == 0 {
				if data.Len() > 0 {
					d.eventBytes = 0
					return data.Bytes(), nil
				}
				// keep-alive blank line
			} else if line[0] == ':' {
				// comment / keep-alive
			} else if bytes.HasPrefix(line, []byte("data:")) {
				v := line[len("data:"):]
				if len(v) > 0 && v[0] == ' ' {
					v = v[1:]
				}
				if data.Len() > 0 {
					data.WriteByte('\n')
				}
				data.Write(v)
			}
			// Other SSE fields (event:, id:, retry:) are not needed for
			// OpenAI-compatible streams and are ignored.
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				if data.Len() > 0 {
					d.eventBytes = 0
					return data.Bytes(), nil
				}
				return nil, io.EOF
			}
			return nil, err
		}
	}
}

// IsDone reports the OpenAI stream terminator.
func IsDone(payload []byte) bool {
	return bytes.Equal(bytes.TrimSpace(payload), []byte("[DONE]"))
}

// ParseJSONError extracts an upstream OpenAI-compatible error if present.
func ParseJSONError(payload []byte) *StreamError {
	var env OpenAIErrorEnvelope
	if err := json.Unmarshal(payload, &env); err != nil || env.Error.Message == "" {
		return nil
	}
	return &StreamError{Code: firstNonEmpty(env.Error.Code, "upstream_error"), Message: env.Error.Message, Param: env.Error.Param}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// WriteOpenAIError writes a non-streaming error response.
func WriteOpenAIError(w http.ResponseWriter, status int, e StreamError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(OpenAIErrorEnvelope{Error: OpenAIError{
		Message: e.Message, Type: "gateway_error", Param: e.Param, Code: e.Code, Details: e.Details,
	}})
}

// ParseRetryAfter returns a bounded delay from a Retry-After header.
func ParseRetryAfter(h http.Header, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(h.Get("Retry-After"))
	if v == "" {
		return fallback
	}
	if secs, err := strconv.Atoi(v); err == nil && secs >= 0 {
		d := time.Duration(secs) * time.Second
		if d > 30*time.Second {
			d = 30 * time.Second
		}
		return d
	}
	return fallback
}
