package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

func responsesAdapter(model string) *protocolAdapter {
	return &protocolAdapter{
		name: "openai.responses",
		newStream: func(w http.ResponseWriter, id string, includeUsage bool) streamEncoder {
			return newResponsesStream(w, id, model)
		},
		writeError: func(w http.ResponseWriter, status int, e protocol.StreamError) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]any{"message": e.Message, "type": "invalid_request_error", "code": e.Code},
			})
		},
		encode: func(w http.ResponseWriter, resp *protocol.Response) error {
			w.Header().Set("Content-Type", "application/json")
			return json.NewEncoder(w).Encode(protocol.AgentIRToResponses(resp))
		},
	}
}

type responsesStream struct {
	w        http.ResponseWriter
	flusher  http.Flusher
	id       string
	model    string
	started  bool
	finished bool
	seq      int
	outIndex int

	textItem   string
	text       string
	textOpen   bool
	toolItem   string
	toolCallID string
	toolName   string
	toolArgs   string
	toolOpen   bool

	finish protocol.FinishReason
	usage  protocol.Usage
	output []protocol.ResponsesOutput
}

func newResponsesStream(w http.ResponseWriter, id, model string) *responsesStream {
	f, _ := w.(http.Flusher)
	return &responsesStream{w: w, flusher: f, id: id, model: model, seq: 1}
}

func (s *responsesStream) event(typ string, payload map[string]any) error {
	payload["type"] = typ
	payload["sequence_number"] = s.seq
	s.seq++
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(s.w, "event: %s\ndata: %s\n\n", typ, b); err != nil {
		return err
	}
	if s.flusher != nil {
		s.flusher.Flush()
	}
	return nil
}

func (s *responsesStream) start() error {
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
	return s.event("response.created", map[string]any{
		"response": map[string]any{
			"id": s.id, "object": "response", "status": "in_progress",
			"model": s.model, "output": []any{},
		},
	})
}

func (s *responsesStream) closeText() error {
	if !s.textOpen {
		return nil
	}
	s.textOpen = false
	if err := s.event("response.output_text.done", map[string]any{
		"item_id": s.textItem, "output_index": s.outIndex, "content_index": 0, "text": s.text,
	}); err != nil {
		return err
	}
	if err := s.event("response.content_part.done", map[string]any{
		"item_id": s.textItem, "output_index": s.outIndex, "content_index": 0,
		"part": map[string]any{"type": "output_text", "text": s.text},
	}); err != nil {
		return err
	}
	item := protocol.ResponsesOutput{
		Type: "message", ID: s.textItem, Status: "completed", Role: "assistant",
		Content: []protocol.ResponsesPart{{Type: "output_text", Text: s.text}},
	}
	if err := s.event("response.output_item.done", map[string]any{"output_index": s.outIndex, "item": item}); err != nil {
		return err
	}
	s.output = append(s.output, item)
	s.outIndex++
	return nil
}

func (s *responsesStream) closeTool() error {
	if !s.toolOpen {
		return nil
	}
	s.toolOpen = false
	if err := s.event("response.function_call_arguments.done", map[string]any{
		"item_id": s.toolItem, "output_index": s.outIndex, "arguments": s.toolArgs,
	}); err != nil {
		return err
	}
	item := protocol.ResponsesOutput{
		Type: "function_call", ID: s.toolItem, Status: "completed",
		CallID: s.toolCallID, Name: s.toolName, Arguments: s.toolArgs,
	}
	if err := s.event("response.output_item.done", map[string]any{"output_index": s.outIndex, "item": item}); err != nil {
		return err
	}
	s.output = append(s.output, item)
	s.outIndex++
	return nil
}

func (s *responsesStream) Emit(ctx context.Context, ev protocol.StreamEvent) error {
	if err := s.start(); err != nil {
		return err
	}
	switch ev.Type {
	case protocol.EventContentDelta:
		if ev.Content == "" {
			return nil
		}
		if err := s.closeTool(); err != nil {
			return err
		}
		if !s.textOpen {
			s.textOpen = true
			s.textItem = fmt.Sprintf("%s_msg%d", s.id, s.outIndex)
			s.text = ""
			if err := s.event("response.output_item.added", map[string]any{
				"output_index": s.outIndex,
				"item":         map[string]any{"id": s.textItem, "type": "message", "status": "in_progress", "role": "assistant", "content": []any{}},
			}); err != nil {
				return err
			}
			if err := s.event("response.content_part.added", map[string]any{
				"item_id": s.textItem, "output_index": s.outIndex, "content_index": 0,
				"part": map[string]any{"type": "output_text", "text": ""},
			}); err != nil {
				return err
			}
		}
		s.text += ev.Content
		return s.event("response.output_text.delta", map[string]any{
			"item_id": s.textItem, "output_index": s.outIndex, "content_index": 0, "delta": ev.Content,
		})
	case protocol.EventToolCallStart:
		if ev.ToolCall == nil {
			return nil
		}
		if err := s.closeText(); err != nil {
			return err
		}
		if err := s.closeTool(); err != nil {
			return err
		}
		s.toolOpen = true
		s.toolItem = fmt.Sprintf("%s_fc%d", s.id, s.outIndex)
		s.toolCallID = ev.ToolCall.ID
		s.toolName = ev.ToolCall.Name
		s.toolArgs = ""
		return s.event("response.output_item.added", map[string]any{
			"output_index": s.outIndex,
			"item": map[string]any{
				"id": s.toolItem, "type": "function_call", "status": "in_progress",
				"call_id": s.toolCallID, "name": s.toolName, "arguments": "",
			},
		})
	case protocol.EventToolCallArgs:
		if ev.ToolCall == nil || !s.toolOpen {
			return nil
		}
		s.toolArgs += ev.ToolCall.ArgumentsDelta
		return s.event("response.function_call_arguments.delta", map[string]any{
			"item_id": s.toolItem, "output_index": s.outIndex, "delta": ev.ToolCall.ArgumentsDelta,
		})
	case protocol.EventToolCallEnd:
		return s.closeTool()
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
		return s.event("response.failed", map[string]any{
			"response": map[string]any{
				"id": s.id, "object": "response", "status": "failed", "model": s.model,
				"error": map[string]any{"code": ev.Error.Code, "message": ev.Error.Message},
			},
		})
	}
	return nil
}

func (s *responsesStream) Finish(ctx context.Context) error {
	if s.finished {
		return nil
	}
	s.finished = true
	if err := s.start(); err != nil {
		return err
	}
	if err := s.closeText(); err != nil {
		return err
	}
	if err := s.closeTool(); err != nil {
		return err
	}
	usage := &protocol.ResponsesUsage{InputTokens: s.usage.PromptTokens, OutputTokens: s.usage.CompletionTokens}
	usage.TotalTokens = usage.InputTokens + usage.OutputTokens
	return s.event("response.completed", map[string]any{
		"response": map[string]any{
			"id": s.id, "object": "response", "status": "completed", "model": s.model,
			"output": s.output, "usage": usage,
		},
	})
}
