package compat

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

// Cross-protocol requests are dominated by message text. JSON string escaping
// is identical in every target protocol, so a message's string content never
// needs to be unescaped and re-escaped: Baton keeps the original JSON string
// bytes, lets the engine marshal a small skeleton containing per-request
// placeholder tokens, then splices the original bytes back in. Only the
// skeleton goes through encoding/json.

type rawStore struct {
	nonce string
	vals  [][]byte
}

func newRawStore() *rawStore {
	var n [6]byte
	_, _ = rand.Read(n[:])
	return &rawStore{nonce: hex.EncodeToString(n[:])}
}

// token registers a raw JSON string literal and returns the placeholder text
// to put in the skeleton. The quoted placeholder is replaced by raw verbatim.
func (rs *rawStore) token(raw []byte) string {
	id := len(rs.vals)
	rs.vals = append(rs.vals, raw)
	return "\x60BTN" + rs.nonce + "_" + strconv.Itoa(id) + "\x60"
}

// splice replaces every quoted placeholder in skeleton with its raw bytes.
func (rs *rawStore) splice(skeleton []byte, dst []byte) []byte {
	if rs == nil || len(rs.vals) == 0 {
		return append(dst, skeleton...)
	}
	prefix := []byte("\"\x60BTN" + rs.nonce + "_")
	total := len(skeleton)
	for _, v := range rs.vals {
		total += len(v)
	}
	if cap(dst) < total {
		dst = make([]byte, 0, total)
	}
	for {
		i := bytes.Index(skeleton, prefix)
		if i < 0 {
			return append(dst, skeleton...)
		}
		dst = append(dst, skeleton[:i]...)
		j := i + len(prefix)
		k := j
		for k < len(skeleton) && skeleton[k] >= '0' && skeleton[k] <= '9' {
			k++
		}
		id, _ := strconv.Atoi(string(skeleton[j:k]))
		dst = append(dst, rs.vals[id]...)
		skeleton = skeleton[k+2:] // skip closing backtick and quote
	}
}

// textToken returns a placeholder for string content (zero-copy) and reports
// whether content was a non-empty string. For list content it falls back to
// decoding the text parts.
func (r *ChatRequest) textToken(raw json.RawMessage) (string, bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] == 'n' {
		return "", false
	}
	if raw[0] == '"' {
		if len(raw) == 2 {
			return "", true
		}
		if r.raw == nil {
			s, ok := ContentText(raw)
			return s, ok
		}
		return r.raw.token(raw), true
	}
	return ContentText(raw)
}

// decodeChatRequest is a zero-copy decoder for the OpenAI request: message
// contents alias the client body; only small members go through encoding/json.
func decodeChatRequest(body []byte) (*ChatRequest, error) {
	r := &ChatRequest{raw: newRawStore()}
	var ferr error
	set := func(dst any, v []byte, key string) bool {
		if err := json.Unmarshal(v, dst); err != nil {
			ferr = fmt.Errorf("%s: %w", key, err)
			return false
		}
		return true
	}
	err := ScanTopLevel(body, func(k KeySpan) bool {
		v := body[k.ValStart:k.ValEnd]
		switch k.Key {
		case "messages":
			msgs, err := decodeMessages(v)
			if err != nil {
				ferr = err
				return false
			}
			r.Messages = msgs
			return true
		case "model":
			return set(&r.Model, v, k.Key)
		case "tools":
			return set(&r.Tools, v, k.Key)
		case "tool_choice":
			r.ToolChoice = v
		case "temperature":
			return set(&r.Temperature, v, k.Key)
		case "top_p":
			return set(&r.TopP, v, k.Key)
		case "max_tokens":
			return set(&r.MaxTokens, v, k.Key)
		case "max_completion_tokens":
			return set(&r.MaxCompletionTokens, v, k.Key)
		case "stop":
			r.Stop = v
		case "stream":
			return set(&r.Stream, v, k.Key)
		case "stream_options":
			return set(&r.StreamOptions, v, k.Key)
		case "response_format":
			r.ResponseFormat = v
		case "seed":
			return set(&r.Seed, v, k.Key)
		case "n":
			return set(&r.N, v, k.Key)
		case "user":
			return set(&r.User, v, k.Key)
		case "presence_penalty":
			return set(&r.PresencePenalty, v, k.Key)
		case "frequency_penalty":
			return set(&r.FrequencyPenalty, v, k.Key)
		case "parallel_tool_calls":
			return set(&r.ParallelToolCalls, v, k.Key)
		case "reasoning_effort":
			return set(&r.ReasoningEffort, v, k.Key)
		default:
			if r.Extra == nil {
				r.Extra = map[string]json.RawMessage{}
			}
			r.Extra[string([]byte(k.Key))] = v
		}
		return true
	})
	if err != nil {
		return nil, err
	}
	if ferr != nil {
		return nil, ferr
	}
	if r.Messages == nil {
		return nil, errors.New("request has no messages")
	}
	return r, nil
}

func decodeMessages(span []byte) ([]Message, error) {
	i := skipSpace(span, 0)
	if i >= len(span) || span[i] != '[' {
		return nil, errors.New("messages is not an array")
	}
	out := make([]Message, 0, 16)
	i = skipSpace(span, i+1)
	for i < len(span) && span[i] != ']' {
		if span[i] != '{' {
			return nil, errors.New("message is not an object")
		}
		var m Message
		var ferr error
		end, err := scanObjectAt(span, i, func(k KeySpan) bool {
			v := span[k.ValStart:k.ValEnd]
			switch k.Key {
			case "role":
				ferr = json.Unmarshal(v, &m.Role)
			case "content":
				m.Content = v
			case "name":
				ferr = json.Unmarshal(v, &m.Name)
			case "tool_call_id":
				ferr = json.Unmarshal(v, &m.ToolCallID)
			case "tool_calls":
				if !bytes.Equal(v, []byte("null")) {
					ferr = json.Unmarshal(v, &m.ToolCalls)
				}
			}
			return ferr == nil
		})
		if err != nil {
			return nil, err
		}
		if ferr != nil {
			return nil, ferr
		}
		out = append(out, m)
		i = skipSpace(span, end)
		if i < len(span) && span[i] == ',' {
			i = skipSpace(span, i+1)
		}
	}
	return out, nil
}
