package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/yashlabs-opensource/baton/internal/parser"
)

// decodeOpenAIChatRequestReference is the pre-Phase-13 decode path (strict
// scan, then a full typed decode of the whole body), kept verbatim as the
// differential-test reference for the single-pass decoder.
func decodeOpenAIChatRequestReference(body []byte) (*OpenAIChatRequest, error) {
	// Reject duplicate JSON keys and invalid JSON before the schema decoder,
	// which would otherwise resolve duplicates last-wins.
	sc := parser.NewScanner(parser.Limits{MaxDepth: 128, MaxBytes: len(body) + 1})
	if err := sc.Feed(body, func(parser.Event) error { return nil }); err != nil {
		return nil, fmt.Errorf("invalid OpenAI chat request: %w", err)
	}
	if err := sc.Finish(); err != nil {
		return nil, fmt.Errorf("invalid OpenAI chat request: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var req OpenAIChatRequest
	if err := dec.Decode(&req); err != nil {
		return nil, fmt.Errorf("invalid OpenAI chat request: %w", err)
	}
	if dec.More() {
		return nil, errors.New("invalid OpenAI chat request: trailing data after JSON object")
	}
	if strings.TrimSpace(req.Model) == "" {
		return nil, errors.New("model is required")
	}
	if len(req.Messages) == 0 {
		return nil, errors.New("messages is required")
	}
	return &req, nil
}

