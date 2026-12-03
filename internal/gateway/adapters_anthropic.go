package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

type anthropicOutBlock struct {
	Type  string          `json:"type"`
	Text  string          `json:"text,omitempty"`
	ID    string          `json:"id,omitempty"`
	Name  string          `json:"name,omitempty"`
	Input json.RawMessage `json:"input,omitempty"`
}

type anthropicUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

type anthropicResponse struct {
	ID           string              `json:"id"`
	Type         string              `json:"type"`
	Role         string              `json:"role"`
	Model        string              `json:"model"`
	Content      []anthropicOutBlock `json:"content"`
	StopReason   *string             `json:"stop_reason"`
	StopSequence *string             `json:"stop_sequence"`
	Usage        anthropicUsage      `json:"usage"`
}

func anthropicStop(r protocol.FinishReason) string {
	switch r {
	case protocol.FinishToolCalls:
		return "tool_use"
	case protocol.FinishLength:
		return "max_tokens"
	case protocol.FinishContent:
		return "refusal"
	default:
		return "end_turn"
	}
}

func anthropicContent(resp *protocol.Response) ([]anthropicOutBlock, error) {
	var out []anthropicOutBlock
	if t := resp.Message.Text(); t != "" {
		out = append(out, anthropicOutBlock{Type: "text", Text: t})
	}
	for _, tc := range resp.Message.ToolCalls {
		if !json.Valid(tc.Arguments) {
			return nil, fmt.Errorf("invalid tool arguments for %s", tc.Name)
		}
		out = append(out, anthropicOutBlock{Type: "tool_use", ID: tc.ID, Name: tc.Name, Input: tc.Arguments})
	}
	return out, nil
}

func writeAnthropicError(w http.ResponseWriter, status int, e protocol.StreamError) {
	typ := "api_error"
	switch status {
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		typ = "invalid_request_error"
	case http.StatusUnauthorized:
		typ = "authentication_error"
	case http.StatusForbidden:
		typ = "permission_error"
	case http.StatusTooManyRequests:
		typ = "rate_limit_error"
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"type":  "error",
		"error": map[string]string{"type": typ, "message": e.Message},
	})
}

func anthropicAdapter(model string) *protocolAdapter {
	return &protocolAdapter{
		name: "anthropic.messages",
		newStream: func(w http.ResponseWriter, id string, includeUsage bool) streamEncoder {
			return newAnthropicStream(w, id, model)
		},
		writeError: writeAnthropicError,
		encode: func(w http.ResponseWriter, resp *protocol.Response) error {
			content, err := anthropicContent(resp)
			if err != nil {
				return err
			}
			stop := anthropicStop(resp.Finish)
			out := anthropicResponse{
				ID: resp.ID, Type: "message", Role: "assistant", Model: model,
				Content: content, StopReason: &stop,
				Usage: anthropicUsage{InputTokens: resp.Usage.PromptTokens, OutputTokens: resp.Usage.CompletionTokens},
			}
			w.Header().Set("Content-Type", "application/json")
			return json.NewEncoder(w).Encode(out)
		},
	}
}

type anthropicStream struct {
	w        http.ResponseWriter
	flusher  http.Flusher
	id       string
	model    string
	started  bool
	finished bool

	nextIndex int
	openIndex int
	openTool  bool
	openText  bool

	toolID   string
	toolName string

	finish protocol.FinishReason
	usage  protocol.Usage
}

func newAnthropicStream(w http.ResponseWriter, id, model string) *anthropicStream {
	f, _ := w.(http.Flusher)
	return &anthropicStream{w: w, flusher: f, id: id, model: model, openIndex: -1}
}

func (s *anthropicStream) event(name string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(s.w, "event: %s\ndata: %s\n\n", name, b); err != nil {
		return err
	}
	if s.flusher != nil {
		s.flusher.Flush()
	}
	return nil
}

func (s *anthropicStream) start() error {
	if s.started {
		return nil
	}
	s.started = true
	h := s.w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache, no-transform")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no")
	s.w.WriteHeader(http.StatusOK)
	return s.event("message_start", map[string]any{
		"type": "message_start",
		"message": map[string]any{
			"id": s.id, "type": "message", "role": "assistant", "model": s.model,
			"content": []any{}, "stop_reason": nil, "stop_sequence": nil,
			"usage": map[string]int{"input_tokens": 0, "output_tokens": 0},
		},
	})
}

func (s *anthropicStream) closeBlock() error {
	if s.openIndex < 0 {
		return nil
	}
	idx := s.openIndex
	s.openIndex = -1
	s.openTool = false
	s.openText = false
	return s.event("content_block_stop", map[string]any{"type": "content_block_stop", "index": idx})
}

func (s *anthropicStream) Emit(ctx context.Context, ev protocol.StreamEvent) error {
	if err := s.start(); err != nil {
		return err
	}
	switch ev.Type {
	case protocol.EventContentDelta:
		if ev.Content == "" {
			return nil
		}
		if s.openIndex < 0 || !s.openText {
			if err := s.closeBlock(); err != nil {
				return err
			}
			s.openIndex = s.nextIndex
			s.nextIndex++
			s.openText = true
			if err := s.event("content_block_start", map[string]any{
				"type": "content_block_start", "index": s.openIndex,
				"content_block": map[string]any{"type": "text", "text": ""},
			}); err != nil {
				return err
			}
		}
		return s.event("content_block_delta", map[string]any{
			"type": "content_block_delta", "index": s.openIndex,
			"delta": map[string]string{"type": "text_delta", "text": ev.Content},
		})
	case protocol.EventToolCallStart:
		if ev.ToolCall == nil {
			return nil
		}
		if err := s.closeBlock(); err != nil {
			return err
		}
		s.openIndex = s.nextIndex
		s.nextIndex++
		s.openTool = true
		s.toolID = ev.ToolCall.ID
		s.toolName = ev.ToolCall.Name
		return s.event("content_block_start", map[string]any{
			"type": "content_block_start", "index": s.openIndex,
			"content_block": map[string]any{"type": "tool_use", "id": s.toolID, "name": s.toolName, "input": map[string]any{}},
		})
	case protocol.EventToolCallArgs:
		if ev.ToolCall == nil || !s.openTool {
			return nil
		}
		return s.event("content_block_delta", map[string]any{
			"type": "content_block_delta", "index": s.openIndex,
			"delta": map[string]string{"type": "input_json_delta", "partial_json": ev.ToolCall.ArgumentsDelta},
		})
	case protocol.EventToolCallEnd:
		return s.closeBlock()
	case protocol.EventFinish:
		s.finish = ev.Finish
		return nil
	case protocol.EventUsage:
		if ev.Usage != nil {
			s.usage = *ev.Usage
		}
		return nil
	case protocol.EventError:
		if ev.Error == nil {
			return nil
		}
		return s.event("error", map[string]any{
			"type":  "error",
			"error": map[string]string{"type": "api_error", "message": ev.Error.Message},
		})
	}
	return nil
}

func (s *anthropicStream) Finish(ctx context.Context) error {
	if s.finished {
		return nil
	}
	s.finished = true
	if err := s.start(); err != nil {
		return err
	}
	if err := s.closeBlock(); err != nil {
		return err
	}
	stop := anthropicStop(s.finish)
	if err := s.event("message_delta", map[string]any{
		"type":  "message_delta",
		"delta": map[string]any{"stop_reason": stop, "stop_sequence": nil},
		"usage": map[string]int{"output_tokens": s.usage.CompletionTokens},
	}); err != nil {
		return err
	}
	return s.event("message_stop", map[string]any{"type": "message_stop"})
}

var _ = time.Second
