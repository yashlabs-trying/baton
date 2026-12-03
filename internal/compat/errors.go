package compat

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ErrKind is Baton's provider-independent error taxonomy. Recovery logic keys
// off Kind + Retryable; the upstream status code is always preserved.
type ErrKind uint8

const (
	ErrUnknown ErrKind = iota
	ErrInvalidRequest
	ErrContextWindow
	ErrAuthentication
	ErrPermission
	ErrNotFound
	ErrRateLimited
	ErrOverloaded
	ErrServer
	ErrTimeout
	ErrContentFiltered
)

func (k ErrKind) String() string {
	return [...]string{"unknown", "invalid_request", "context_window_exceeded", "authentication", "permission_denied",
		"not_found", "rate_limited", "overloaded", "server_error", "timeout", "content_filtered"}[k]
}

// UpstreamError is the normalised error. OpenAIType is the "type" used when
// re-serialising to an OpenAI-shaped error body for the client.
type UpstreamError struct {
	Kind         ErrKind
	Status       int    // upstream HTTP status, preserved
	ProviderType string // provider's own error type/code/status string
	Message      string
	Retryable    bool
	RetryAfter   time.Duration
}

func (e *UpstreamError) Error() string {
	return fmt.Sprintf("%s (status %d, %s): %s", e.Kind, e.Status, e.ProviderType, e.Message)
}

// contextPhrases are the substrings providers use for context-length errors.
// Collected from LiteLLM's exception_mapping_utils.py plus provider docs.
var contextPhrases = []string{
	"context length", "context_length_exceeded", "maximum context length", "prompt is too long",
	"input is too long", "too many tokens", "exceeds the maximum number of tokens", "input token count",
	"context window", "reduce the length", "longer than the model's context",
}

// NormalizeError maps an upstream error response for any protocol.
func NormalizeError(p *Provider, status int, hdr http.Header, body []byte) *UpstreamError {
	e := &UpstreamError{Status: status}
	e.ProviderType, e.Message = extractErrorFields(p.Protocol, hdr, body)
	low := strings.ToLower(e.Message + " " + e.ProviderType)

	switch {
	case status == 400 || status == 413 || status == 422:
		e.Kind = ErrInvalidRequest
		for _, ph := range contextPhrases {
			if strings.Contains(low, ph) {
				e.Kind = ErrContextWindow
				break
			}
		}
		if strings.Contains(low, "content_filter") || strings.Contains(low, "safety") {
			e.Kind = ErrContentFiltered
		}
	case status == 401:
		e.Kind = ErrAuthentication
	case status == 403:
		e.Kind = ErrPermission
		if strings.Contains(low, "token") && (strings.Contains(low, "invalid") || strings.Contains(low, "unrecognized")) {
			e.Kind = ErrAuthentication // AWS UnrecognizedClientException is an auth failure
		}
	case status == 404:
		e.Kind = ErrNotFound
	case status == 408 || status == 504:
		e.Kind, e.Retryable = ErrTimeout, true
	case status == 429:
		e.Kind, e.Retryable = ErrRateLimited, true
		if strings.Contains(low, "throttl") || strings.Contains(low, "rate") || strings.Contains(low, "quota") ||
			strings.Contains(low, "exhausted") || strings.Contains(low, "too many") {
			e.Kind = ErrRateLimited
		}
	case status == 503 || status == 529:
		e.Kind, e.Retryable = ErrOverloaded, true
	case status >= 500:
		e.Kind, e.Retryable = ErrServer, true
	default:
		e.Kind = ErrUnknown
	}
	if ra := hdr.Get("Retry-After"); ra != "" {
		if s, err := strconv.Atoi(ra); err == nil {
			e.RetryAfter = time.Duration(s) * time.Second
		}
	}
	return e
}

func extractErrorFields(proto Protocol, hdr http.Header, body []byte) (typ, msg string) {
	if proto == ProtoBedrockConverse {
		if t := hdr.Get("X-Amzn-Errortype"); t != "" {
			typ = strings.SplitN(t, ":", 2)[0]
		}
	}
	var generic struct {
		Message string          `json:"message"`
		Type    string          `json:"type"`
		Error   json.RawMessage `json:"error"`
	}
	if json.Unmarshal(body, &generic) != nil {
		return typ, strings.TrimSpace(string(body))
	}
	msg = generic.Message
	if len(generic.Error) > 0 {
		if generic.Error[0] == '"' {
			_ = json.Unmarshal(generic.Error, &msg)
		} else {
			var inner struct {
				Message string `json:"message"`
				Type    string `json:"type"`
				Code    any    `json:"code"`
				Status  string `json:"status"`
			}
			if json.Unmarshal(generic.Error, &inner) == nil {
				msg = inner.Message
				switch {
				case inner.Status != "":
					typ = inner.Status
				case inner.Type != "":
					typ = inner.Type
				}
				if c, ok := inner.Code.(string); ok && c != "" {
					typ = c
				}
			}
		}
	}
	if typ == "" {
		typ = generic.Type
	}
	return typ, msg
}

// OpenAIErrorBody renders the normalised error in OpenAI's error envelope so
// OpenAI-SDK clients behind Baton see a familiar shape.
func (e *UpstreamError) OpenAIErrorBody() []byte {
	b, _ := json.Marshal(map[string]any{"error": map[string]any{
		"message": e.Message, "type": e.Kind.String(), "code": e.ProviderType,
	}})
	return b
}
