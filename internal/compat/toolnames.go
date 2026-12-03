package compat

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// Gemini FunctionDeclaration.name: must start with a letter or underscore,
// contain only a-z A-Z 0-9 _ . - and be at most 64 characters (Vertex AI /
// Gemini API FunctionDeclaration reference; Round 3.5 observed 400s for names
// starting with a digit). Colon is accepted by some docs but not all, so it is
// treated as invalid.
const geminiNameMax = 64

// Reserved provider-side prefixes. An original name that already starts with
// one of them is always encoded, which keeps the mapping injective.
const (
	geminiEscPrefix  = "_e."
	geminiHashPrefix = "_h."
)

func validGeminiName(s string) bool {
	if s == "" || len(s) > geminiNameMax {
		return false
	}
	c := s[0]
	if !(c == '_' || (c|0x20 >= 'a' && c|0x20 <= 'z')) {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !(c == '_' || c == '.' || c == '-' || (c >= '0' && c <= '9') || (c|0x20 >= 'a' && c|0x20 <= 'z')) {
			return false
		}
	}
	return true
}

// geminiToolName maps an original tool name to a Gemini-valid name.
// Deterministic and independent of the rest of the catalog, so the same tool
// gets the same provider name on every turn, after restoration, across
// backends and across process restarts.
//
//   - valid, non-reserved names are unchanged;
//   - otherwise "_e." + escape(name): bytes [A-Za-z0-9_.] kept, '-' -> "--",
//     any other byte -> "-xx" (lowercase hex). Readable and reversible;
//   - if that exceeds 64 characters, "_h." + 20 hex of SHA-256 + "." +
//     a readable escaped prefix, truncated to 64. Not reversible on its own:
//     the per-request ToolNameMap provides the reverse mapping.
func geminiToolName(orig string) string {
	if validGeminiName(orig) && !hasReservedPrefix(orig) {
		return orig
	}
	esc := escapeGeminiName(orig)
	if len(geminiEscPrefix)+len(esc) <= geminiNameMax {
		return geminiEscPrefix + esc
	}
	sum := sha256.Sum256([]byte(orig))
	out := geminiHashPrefix + hex.EncodeToString(sum[:10]) + "." + esc
	out = out[:geminiNameMax]
	// Never end inside an escape sequence: "-x" or "-" left dangling is still
	// valid for Gemini, and the name is only a key, so truncation is safe.
	return out
}

func hasReservedPrefix(s string) bool {
	return len(s) >= 3 && (s[:3] == geminiEscPrefix || s[:3] == geminiHashPrefix)
}

func escapeGeminiName(s string) string {
	const hexd = "0123456789abcdef"
	b := make([]byte, 0, len(s)+8)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '_' || c == '.' || (c >= '0' && c <= '9') || (c|0x20 >= 'a' && c|0x20 <= 'z'):
			b = append(b, c)
		case c == '-':
			b = append(b, '-', '-')
		default:
			b = append(b, '-', hexd[c>>4], hexd[c&0xF])
		}
	}
	return string(b)
}

// ToolNameMap is the per-request bijection between original tool names and
// provider-facing names. A nil map is the identity (the common case).
type ToolNameMap struct {
	toProvider map[string]string
	toOriginal map[string]string
}

// Provider returns the provider-facing name for an original name.
func (m *ToolNameMap) Provider(orig string) string {
	if m == nil {
		return orig
	}
	if p, ok := m.toProvider[orig]; ok {
		return p
	}
	return orig
}

// Original returns the original name for a provider-returned name. Names the
// request never declared are returned unchanged; the gateway then validates
// them against the original authorized catalog (unknown names are rejected).
func (m *ToolNameMap) Original(provider string) string {
	if m == nil {
		return provider
	}
	if o, ok := m.toOriginal[provider]; ok {
		return o
	}
	return provider
}

// Len is the number of names that were changed.
func (m *ToolNameMap) Len() int {
	if m == nil {
		return 0
	}
	return len(m.toProvider)
}

// buildToolNameMap collects every tool identity in the request (declarations,
// assistant history calls, tool-result names, tool_choice) and maps it with
// enc. It returns nil when no name changes, and an error if two distinct
// original names would share a provider name.
func buildToolNameMap(req *ChatRequest, enc func(string) string) (*ToolNameMap, error) {
	var m *ToolNameMap
	add := func(orig string) error {
		if orig == "" {
			return nil
		}
		p := enc(orig)
		if m != nil {
			if prev, ok := m.toOriginal[p]; ok && prev != orig {
				return fmt.Errorf("%w: tool names %q and %q collide after provider name translation", ErrUnsupported, prev, orig)
			}
		}
		if p == orig {
			return nil
		}
		if m == nil {
			m = &ToolNameMap{toProvider: map[string]string{}, toOriginal: map[string]string{}}
		}
		m.toProvider[orig] = p
		m.toOriginal[p] = orig
		return nil
	}
	for i := range req.Tools {
		if err := add(req.Tools[i].Function.Name); err != nil {
			return nil, err
		}
	}
	for i := range req.Messages {
		msg := &req.Messages[i]
		for j := range msg.ToolCalls {
			if err := add(msg.ToolCalls[j].Function.Name); err != nil {
				return nil, err
			}
		}
		if msg.Role == "tool" {
			if err := add(msg.Name); err != nil {
				return nil, err
			}
		}
	}
	if tc, err := parseToolChoice(req.ToolChoice); err == nil && tc.Name != "" {
		if err := add(tc.Name); err != nil {
			return nil, err
		}
	}
	if m == nil {
		return nil, nil
	}
	// An unchanged name can still collide with a translated one
	// (e.g. original "_e.x" is itself reserved and was encoded, so only
	// translated names can occupy reserved prefixes). Check the unchanged
	// declared names against translated targets.
	for i := range req.Tools {
		n := req.Tools[i].Function.Name
		if _, changed := m.toProvider[n]; changed {
			continue
		}
		if o, ok := m.toOriginal[n]; ok && o != n {
			return nil, fmt.Errorf("%w: tool names %q and %q collide after provider name translation", ErrUnsupported, o, n)
		}
	}
	return m, nil
}
