// Package backend defines the capability-aware inference backend interface and
// OpenAI-compatible HTTP implementations (vLLM, llama.cpp server, other
// compatible servers).
package backend

import (
	"context"
	"time"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// Capabilities describes optional backend features. A false value means the
// gateway must not assume the feature exists.
type Capabilities struct {
	NativeToolParsing bool
	StructuredOutput  bool
	RawCompletion     bool
	Tokenize          bool
	Usage             bool
	Cancellation      bool
}

// Backend is the typed backend contract. Implementations must return typed
// errors and must honor context cancellation.
type Backend interface {
	Name() string
	Capabilities() Capabilities
	Health(ctx context.Context) error

	// Chat returns a non-streaming completion. Tools are passed through.
	Chat(ctx context.Context, req *protocol.Request) (*protocol.Response, error)

	// ChatStream emits canonical events. The returned usage/finish are the
	// backend's final values; the caller must not assume the event stream
	// itself was validated.
	ChatStream(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error)

	// RawCompletionStream runs a raw text completion. Used by the gateway-owned
	// rendering/parsing path.
	RawCompletionStream(ctx context.Context, prompt string, sampling protocol.Sampling, emit func(string) error) (*protocol.Usage, protocol.FinishReason, error)
}

// Error is a typed backend failure.
type Error struct {
	Status     int           `json:"status"`
	Code       string        `json:"code"`
	Message    string        `json:"message"`
	Retryable  bool          `json:"retryable"`
	RetryAfter time.Duration `json:"retry_after,omitempty"`
	// Dispatch records how far a failed physical attempt got: one of the
	// Dispatch* constants, or "" for HTTP status errors (the upstream answered).
	Dispatch string `json:"dispatch,omitempty"`
	// Stale marks a dispatched_unknown failure that matches the keep-alive
	// close race: the request was written on a reused connection and the
	// connection closed, with no response byte, within the stale window.
	Stale bool  `json:"-"`
	Cause error `json:"-"`
}

func (e *Error) Error() string {
	if e.Cause != nil && e.Message == "" {
		return e.Code + ": " + e.Cause.Error()
	}
	return e.Code + ": " + e.Message
}

func (e *Error) Unwrap() error { return e.Cause }
