package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/yashlabs-opensource/baton/internal/parser"
)

// bigStringMin is the smallest string value worth lifting out of the typed
// decode. Below it the skeleton bookkeeping costs more than it saves.
const bigStringMin = 64

// liftedString is one string value taken out of the typed decode: either
// messages[msg].content (call < 0) or
// messages[msg].tool_calls[call].function.arguments.
type liftedString struct {
	msg, call  int
	start, end int64
}

// requestSpans is what the single strict pass learns about a Chat request.
type requestSpans struct {
	lifted []liftedString
	// foldAlias is set when some object key case-folds to a path name the
	// splice relies on without being that exact name. encoding/json matches
	// field names case-insensitively, so such a body could bind a different
	// member than the one recorded; the decoder then takes the full path.
	foldAlias bool
	messages  [2]int64 // byte span of the top-level "messages" value; 0,0 if absent
}

// scanChatRequest validates body with the strict scanner (syntax, UTF-8,
// duplicate keys at every depth, depth, number grammar, trailing data) and,
// in the same pass, records the spans of large message-content and
// tool-call-argument strings and of the whole messages array.
//
// Path tracking uses only the scanner's own events: element indices are
// counted from completed values (EvValueEnd), so null or non-object array
// elements cannot shift an index; such requests fail the typed decode anyway.
func scanChatRequest(body []byte) (requestSpans, error) {
	var out requestSpans
	sc := parser.NewScanner(parser.Limits{MaxDepth: 128, MaxBytes: len(body) + 1})
	rootObject := false
	inMsgs, inCalls, inFunc := false, false, false
	msgDone, callDone := 0, 0
	err := sc.Feed(body, func(ev parser.Event) error {
		switch ev.Kind {
		case parser.EvObjectStart:
			if ev.Depth == 1 {
				rootObject = true
			}
			if inCalls && ev.Depth == 6 && ev.Key == "function" {
				inFunc = true
			}
		case parser.EvArrayStart:
			if rootObject && ev.Depth == 2 && ev.Key == "messages" {
				inMsgs, msgDone = true, 0
			}
			if inMsgs && ev.Depth == 4 && ev.Key == "tool_calls" {
				inCalls, callDone = true, 0
			}
		case parser.EvValueEnd:
			if ev.Key != "" && !out.foldAlias && foldsToPathKey(ev.Key) {
				out.foldAlias = true
			}
			switch {
			case ev.Depth == 2 && ev.Key == "messages" && inMsgs:
				inMsgs = false
				out.messages = [2]int64{ev.Start, ev.End}
			case inMsgs && ev.Depth == 3:
				msgDone++
			case inMsgs && ev.Depth == 4 && ev.Key == "content":
				if body[ev.Start] == '"' && ev.End-ev.Start >= bigStringMin {
					out.lifted = append(out.lifted, liftedString{msg: msgDone, call: -1, start: ev.Start, end: ev.End})
				}
			case inMsgs && ev.Depth == 4 && ev.Key == "tool_calls":
				inCalls = false
			case inCalls && ev.Depth == 5:
				callDone++
			case inCalls && ev.Depth == 6 && ev.Key == "function":
				inFunc = false
			case inFunc && ev.Depth == 7 && ev.Key == "arguments":
				if body[ev.Start] == '"' && ev.End-ev.Start >= bigStringMin {
					out.lifted = append(out.lifted, liftedString{msg: msgDone, call: callDone, start: ev.Start, end: ev.End})
				}
			}
		}
		return nil
	})
	if err != nil {
		return out, err
	}
	return out, sc.Finish()
}

var pathKeys = [...]string{"messages", "content", "tool_calls", "function", "arguments"}

func foldsToPathKey(k string) bool {
	if len(k) < 7 || len(k) > 3*len("tool_calls") {
		return false
	}
	for _, p := range pathKeys {
		if k != p && strings.EqualFold(k, p) {
			return true
		}
	}
	return false
}

// skeleton returns body with every lifted string replaced by "". The typed
// decoder's behaviour for a string-typed or RawMessage field does not depend
// on the string's contents, so decoding the skeleton accepts and rejects
// exactly what decoding body would, while touching only a few kilobytes.
func skeleton(body []byte, lifted []liftedString) []byte {
	removed := 0
	for _, l := range lifted {
		removed += int(l.end-l.start) - 2
	}
	out := make([]byte, 0, len(body)-removed)
	prev := int64(0)
	for _, l := range lifted {
		out = append(out, body[prev:l.start]...)
		out = append(out, '"', '"')
		prev = l.end
	}
	return append(out, body[prev:]...)
}

// decodeChatTyped is the typed decode with unknown-field rejection and the
// required-field checks shared by both decode paths.
func decodeChatTyped(src []byte) (*OpenAIChatRequest, error) {
	dec := json.NewDecoder(bytes.NewReader(src))
	dec.DisallowUnknownFields()
	var req OpenAIChatRequest
	if err := dec.Decode(&req); err != nil {
		return nil, fmt.Errorf("invalid OpenAI chat request: %w", err)
	}
	if dec.More() {
		return nil, errors.New("invalid OpenAI chat request: trailing data after JSON object")
	}
	return &req, nil
}

// DecodeOpenAIChatRequest strictly decodes an OpenAI Chat request.
//
// Phase 13 single-pass layout: one strict scan validates the whole body and
// locates large content/argument strings; the typed decoder (unchanged rules:
// unknown fields rejected, types enforced) runs over a skeleton without those
// strings; the strings are then attached without a second generic scan.
// Content keeps its exact raw literal (aliasing body, capacity-limited so it
// can never be appended into); arguments are unquoted once by a validating
// unquoter. Differential tests compare every field with the former
// scan-then-decode path.
func DecodeOpenAIChatRequest(body []byte) (*OpenAIChatRequest, error) {
	spans, err := scanChatRequest(body)
	if err != nil {
		return nil, fmt.Errorf("invalid OpenAI chat request: %w", err)
	}
	if spans.foldAlias {
		spans.lifted = nil
	}
	src := body
	if len(spans.lifted) > 0 {
		src = skeleton(body, spans.lifted)
	}
	req, err := decodeChatTyped(src)
	if err != nil {
		return nil, err
	}
	for _, l := range spans.lifted {
		if l.msg >= len(req.Messages) {
			return nil, errors.New("invalid OpenAI chat request: message index out of range")
		}
		m := &req.Messages[l.msg]
		raw := body[l.start:l.end:l.end]
		if l.call < 0 {
			m.Content = json.RawMessage(raw)
			continue
		}
		if l.call >= len(m.ToolCalls) {
			return nil, errors.New("invalid OpenAI chat request: tool call index out of range")
		}
		s, err := parser.UnquoteString(raw)
		if err != nil {
			return nil, fmt.Errorf("invalid OpenAI chat request: %w", err)
		}
		m.ToolCalls[l.call].Function.Arguments = s
	}
	if spans.messages[1] > spans.messages[0] {
		req.rawMessages = body[spans.messages[0]:spans.messages[1]:spans.messages[1]]
	}
	if strings.TrimSpace(req.Model) == "" {
		return nil, errors.New("model is required")
	}
	if len(req.Messages) == 0 {
		return nil, errors.New("messages is required")
	}
	return req, nil
}

// RawMessages returns the exact bytes of the request's "messages" array as
// received, or nil when the request was not decoded from bytes.
func (r *OpenAIChatRequest) RawMessages() []byte { return r.rawMessages }
