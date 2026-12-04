package parser

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// RepairLevel follows the gateway recovery ladder. R1 and R2 are
// deterministic local transforms on the argument bytes; R3 is the
// schema-guided, lossless value coercion in the reliability package.
type RepairLevel int

const (
	R0Pass RepairLevel = iota
	R1Deterministic
	R2AlternativeParse
	R3SchemaCoercion
)

// RepairRecord is evidence for a repair. It never stores argument content,
// only structure and lengths, so it is safe to log by default.
type RepairRecord struct {
	Level     RepairLevel `json:"level"`
	Kind      string      `json:"kind"`
	Detail    string      `json:"detail,omitempty"`
	BeforeLen int         `json:"before_len"`
	AfterLen  int         `json:"after_len"`
	Offset    int         `json:"offset,omitempty"`
}

// RepairOptions selects allowed R1 transforms. All are structural; none can
// invent a value, path, command, destination, or tool.
type RepairOptions struct {
	EscapeControlChars  bool
	RemoveTrailingComma bool
	CloseContainers     bool
	MaxClosers          int
}

// DefaultRepairOptions is the conservative Phase 1 policy.
func DefaultRepairOptions() RepairOptions {
	return RepairOptions{
		EscapeControlChars:  true,
		RemoveTrailingComma: true,
		CloseContainers:     true,
		MaxClosers:          8,
	}
}

// RepairResult is the outcome of an R1 attempt.
type RepairResult struct {
	Output  []byte
	Changed bool
	Records []RepairRecord
	Reason  string
}

// RepairArguments applies R1 deterministic structural repairs to a JSON
// argument payload. The caller MUST revalidate the output against the tool
// schema; a syntactically repaired call can still be semantically wrong.
func RepairArguments(raw []byte, opt RepairOptions) RepairResult {
	res := RepairResult{Output: raw}
	if opt.MaxClosers <= 0 {
		opt.MaxClosers = 8
	}
	b := append([]byte(nil), raw...)

	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		b = b[3:]
		res.Records = append(res.Records, RepairRecord{Level: R1Deterministic, Kind: "strip_bom", BeforeLen: len(raw), AfterLen: len(b)})
	}
	trimmed := bytes.TrimSpace(b)
	if len(trimmed) != len(b) {
		res.Records = append(res.Records, RepairRecord{Level: R1Deterministic, Kind: "trim_whitespace", BeforeLen: len(b), AfterLen: len(trimmed)})
		b = trimmed
	}

	if opt.EscapeControlChars {
		var changed bool
		var offsets []int
		b, changed, offsets = escapeControlChars(b)
		if changed {
			res.Records = append(res.Records, RepairRecord{
				Level: R1Deterministic, Kind: "escape_control_chars",
				Detail: fmt.Sprintf("%d occurrence(s)", len(offsets)), BeforeLen: len(raw), AfterLen: len(b), Offset: firstOffset(offsets),
			})
		}
	}
	if opt.RemoveTrailingComma {
		var changed bool
		var last int
		b, changed, last = removeTrailingCommas(b)
		if changed {
			res.Records = append(res.Records, RepairRecord{
				Level: R1Deterministic, Kind: "remove_trailing_comma",
				BeforeLen: len(raw), AfterLen: len(b), Offset: last,
			})
		}
	}
	res.Output = b
	res.Changed = len(res.Records) > 0

	// Validate structure without schema. If still truncated, try closing
	// containers only when the token stream ends at a safe boundary.
	sc := NewScanner(Limits{})
	ferr := sc.Feed(res.Output, func(Event) error { return nil })
	if ferr == nil {
		ferr = sc.Finish()
	}
	if ferr != nil {
		if !opt.CloseContainers {
			res.Reason = ferr.Error()
			return res
		}
		suffix, ok := sc.CompletionSuffix()
		if !ok || suffix == "" || len(suffix) > opt.MaxClosers {
			res.Reason = ferr.Error()
			return res
		}
		closed := append(append([]byte(nil), res.Output...), suffix...)
		sc2 := NewScanner(Limits{})
		err2 := sc2.Feed(closed, func(Event) error { return nil })
		if err2 == nil {
			err2 = sc2.Finish()
		}
		if err2 != nil {
			res.Reason = ferr.Error()
			return res
		}
		res.Records = append(res.Records, RepairRecord{
			Level: R1Deterministic, Kind: "close_containers",
			Detail: suffix, BeforeLen: len(res.Output), AfterLen: len(closed),
		})
		res.Output = closed
		res.Changed = true
	}
	return res
}

// CompletionSuffix returns closing bytes for open containers only when the
// scanner is at a token boundary that cannot be extended by more input.
func (s *Scanner) CompletionSuffix() (string, bool) {
	if len(s.stack) == 0 || len(s.stack) > 32 {
		return "", false
	}
	switch s.mode {
	case mAfterValue:
		// safe: last token complete
	case mObjKey:
		if s.top() != nil && s.top().afterComma {
			return "", false
		}
	case mArrayValue:
		if s.top() != nil && s.top().afterComma {
			return "", false
		}
	case mDone:
		return "", true
	default:
		return "", false
	}
	var b bytes.Buffer
	for i := len(s.stack) - 1; i >= 0; i-- {
		if s.stack[i].isObject {
			b.WriteByte('}')
		} else {
			b.WriteByte(']')
		}
	}
	return b.String(), true
}

// R2DecodeDoubleEncoded decodes arguments that the model emitted as a JSON
// string containing JSON. This is unambiguous: exactly one decode, then the
// caller revalidates. Returns (nil,false) when the input is not a string or
// the inner text is not valid JSON.
func R2DecodeDoubleEncoded(raw []byte) ([]byte, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) < 2 || trimmed[0] != '"' {
		return nil, false
	}
	var inner string
	if err := json.Unmarshal(trimmed, &inner); err != nil {
		return nil, false
	}
	innerBytes := []byte(inner)
	if !json.Valid(innerBytes) {
		return nil, false
	}
	v, err := DecodeStrict(innerBytes, 64)
	if err != nil || (v.Kind != VObject && v.Kind != VArray) {
		return nil, false
	}
	return innerBytes, true
}

func escapeControlChars(b []byte) ([]byte, bool, []int) {
	var out []byte
	var offsets []int
	inString := false
	escaped := false
	for i, c := range b {
		if !inString {
			out = append(out, c)
			if c == '"' {
				inString = true
			}
			continue
		}
		if escaped {
			out = append(out, c)
			escaped = false
			continue
		}
		switch {
		case c == '\\':
			out = append(out, c)
			escaped = true
		case c == '"':
			out = append(out, c)
			inString = false
		case c == '\n':
			out = append(out, '\\', 'n')
			offsets = append(offsets, i)
		case c == '\r':
			out = append(out, '\\', 'r')
			offsets = append(offsets, i)
		case c == '\t':
			out = append(out, '\\', 't')
			offsets = append(offsets, i)
		case c == 0:
			out = append(out, '\\', 'u', '0', '0', '0', '0')
			offsets = append(offsets, i)
		case c < 0x20:
			out = append(out, []byte(fmt.Sprintf("\\u%04x", c))...)
			offsets = append(offsets, i)
		default:
			out = append(out, c)
		}
	}
	return out, len(offsets) > 0, offsets
}

// removeTrailingCommas removes commas immediately before a closing brace or
// bracket, outside strings. It does not touch commas between members.
func removeTrailingCommas(b []byte) ([]byte, bool, int) {
	var out []byte
	inString := false
	escaped := false
	changed := false
	last := 0
	for i := 0; i < len(b); i++ {
		c := b[i]
		if inString {
			out = append(out, c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			out = append(out, c)
			continue
		}
		if c == ',' {
			j := i + 1
			for j < len(b) && (b[j] == ' ' || b[j] == '\t' || b[j] == '\n' || b[j] == '\r') {
				j++
			}
			if j < len(b) && (b[j] == '}' || b[j] == ']') {
				changed = true
				last = i
				continue
			}
		}
		out = append(out, c)
	}
	return out, changed, last
}

func firstOffset(v []int) int {
	if len(v) == 0 {
		return 0
	}
	return v[0]
}
