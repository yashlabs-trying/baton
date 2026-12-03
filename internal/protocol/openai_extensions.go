package protocol

import (
	"encoding/json"
	"fmt"

	"github.com/yashlabs-opensource/baton/internal/parser"
)

// DecodeOpenAIChatRequestAllow accepts only explicitly allowlisted unknown
// top-level fields. The allowlist is deployment configuration, never a client
// value. Allowed fields are removed from the decoded copy but remain in the
// original RawBody, so same-protocol forwarding preserves them. Duplicate-key
// and trailing-garbage validation still runs on the original bytes.
func DecodeOpenAIChatRequestAllow(body []byte, allowed map[string]bool) (*OpenAIChatRequest, error) {
	if len(allowed) == 0 {
		return DecodeOpenAIChatRequest(body)
	}
	sc := parser.NewScanner(parser.Limits{MaxDepth: 128, MaxBytes: len(body) + 1})
	if err := sc.Feed(body, func(parser.Event) error { return nil }); err != nil {
		return nil, fmt.Errorf("invalid OpenAI chat request: %w", err)
	}
	if err := sc.Finish(); err != nil {
		return nil, fmt.Errorf("invalid OpenAI chat request: %w", err)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(body, &top); err != nil {
		return nil, fmt.Errorf("invalid OpenAI chat request: %w", err)
	}
	changed := false
	for k := range allowed {
		if _, ok := top[k]; ok {
			delete(top, k)
			changed = true
		}
	}
	if !changed {
		return DecodeOpenAIChatRequest(body)
	}
	clean, err := json.Marshal(top)
	if err != nil {
		return nil, fmt.Errorf("invalid OpenAI chat request: %w", err)
	}
	return DecodeOpenAIChatRequest(clean)
}
