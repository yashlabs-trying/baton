package reliability

import (
	"encoding/json"
	"strings"

	"github.com/yashlabs-opensource/baton/internal/parser"
)

// DoubleEscapePolicy enables a narrow, opt-in correction for models that emit
// literal backslash-n sequences inside a JSON string value (for example a file
// writer's "content" argument). It is disabled by default because a global
// rewrite would corrupt regexes, raw strings and Windows paths.
//
// Tools and Fields must both be explicitly allowlisted; only top-level string
// fields are considered. The correction abstains when the value contains any
// other backslash escape, a doubled backslash, or no target sequence.
type DoubleEscapePolicy struct {
	Tools  map[string]bool
	Fields map[string]bool
}

func (p *DoubleEscapePolicy) enabled() bool {
	return p != nil && len(p.Tools) > 0 && len(p.Fields) > 0
}

func (p *DoubleEscapePolicy) allows(tool string) bool {
	return p.enabled() && p.Tools[tool]
}

// repairDoubleEscaped returns repaired arguments and a record when exactly one
// or more allowlisted top-level string fields changed.
func repairDoubleEscaped(tool string, args []byte, p *DoubleEscapePolicy) ([]byte, *parser.RepairRecord, bool) {
	if !p.allows(tool) {
		return args, nil, false
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(args, &obj); err != nil {
		return args, nil, false
	}
	changed := false
	for field, raw := range obj {
		if !p.Fields[field] {
			continue
		}
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			continue
		}
		if !hasDoubleEscapedBreak(s) || ambiguousEscapes(s) {
			continue
		}
		s = strings.ReplaceAll(s, `\n`, "\n")
		s = strings.ReplaceAll(s, `\t`, "\t")
		s = strings.ReplaceAll(s, `\r`, "\r")
		b, err := json.Marshal(s)
		if err != nil {
			continue
		}
		obj[field] = b
		changed = true
	}
	if !changed {
		return args, nil, false
	}
	out, err := json.Marshal(obj)
	if err != nil {
		return args, nil, false
	}
	rec := &parser.RepairRecord{
		Level: parser.R1Deterministic, Kind: "double_escaped_string_breaks",
		BeforeLen: len(args), AfterLen: len(out),
	}
	return out, rec, true
}

func hasDoubleEscapedBreak(s string) bool {
	return strings.Contains(s, `\n`) || strings.Contains(s, `\t`) || strings.Contains(s, `\r`)
}

// ambiguousEscapes is the abstention rule. Any backslash followed by a
// character other than n/t/r, or a doubled backslash, means the value may
// contain an intentional raw string, regex or path. Do not touch it.
func ambiguousEscapes(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' {
			continue
		}
		if i+1 >= len(s) {
			return true
		}
		switch s[i+1] {
		case 'n', 't', 'r':
			i++
		default:
			return true
		}
	}
	return false
}
