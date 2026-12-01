package parser

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// ConvertPythonLiterals converts a restricted Python-literal object/array to
// JSON. It exists for one observed model behaviour: single-quoted string values
// inside tool arguments. It is not eval, does not interpret expressions, and
// abstains on anything ambiguous.
//
// Accepted grammar:
//   - objects with quoted keys (single or double), arrays, strings, JSON numbers,
//     true/false/null, Python True/False/None
//   - escapes \\ \' \" \/ \n \r \t \b \f \uXXXX \xNN and backslash-newline
//   - literal newlines/tabs inside single-quoted strings (escaped on output)
//
// Rejected: unquoted keys, trailing commas, unknown escapes, unterminated
// strings, duplicate keys, excessive depth/size.
func ConvertPythonLiterals(raw []byte, maxDepth int) ([]byte, []RepairRecord, bool) {
	if maxDepth <= 0 {
		maxDepth = 64
	}
	if len(raw) == 0 || len(raw) > 8<<20 {
		return nil, nil, false
	}
	if !utf8.Valid(raw) {
		return nil, nil, false
	}
	c := &pyConverter{b: raw, maxDepth: maxDepth, maxOut: len(raw)*3 + 1024}
	out, ok := c.value(1)
	if !ok {
		return nil, nil, false
	}
	c.skipSpace()
	if c.i != len(c.b) {
		return nil, nil, false
	}
	if !c.changed {
		return nil, nil, false
	}
	if !json.Valid(out) {
		return nil, nil, false
	}
	if _, err := DecodeStrict(out, maxDepth); err != nil {
		return nil, nil, false
	}
	rec := RepairRecord{
		Level: R2AlternativeParse, Kind: "convert_python_literals",
		Detail:    fmt.Sprintf("single_quoted=%d literals=%d literal_newlines=%d", c.singleQuoted, c.literals, c.newlines),
		BeforeLen: len(raw), AfterLen: len(out),
	}
	return out, []RepairRecord{rec}, true
}

type pyConverter struct {
	b        []byte
	i        int
	depth    int
	maxDepth int
	out      []byte
	maxOut   int

	changed      bool
	singleQuoted int
	literals     int
	newlines     int
}

func (c *pyConverter) fail() ([]byte, bool) { return nil, false }

func (c *pyConverter) skipSpace() {
	for c.i < len(c.b) {
		switch c.b[c.i] {
		case ' ', '\t', '\n', '\r':
			c.i++
		default:
			return
		}
	}
}

func (c *pyConverter) emit(s string) bool {
	if len(c.out)+len(s) > c.maxOut {
		return false
	}
	c.out = append(c.out, s...)
	return true
}

func (c *pyConverter) emitByte(b byte) bool {
	if len(c.out)+1 > c.maxOut {
		return false
	}
	c.out = append(c.out, b)
	return true
}

func (c *pyConverter) value(depth int) ([]byte, bool) {
	if depth > c.maxDepth {
		return c.fail()
	}
	c.skipSpace()
	if c.i >= len(c.b) {
		return c.fail()
	}
	switch c.b[c.i] {
	case '{':
		return c.object(depth)
	case '[':
		return c.array(depth)
	case '\'', '"':
		s, ok := c.str(c.b[c.i])
		if !ok {
			return c.fail()
		}
		q, _ := json.Marshal(s)
		if !c.emit(string(q)) {
			return c.fail()
		}
		return c.out, true
	case 't':
		return c.literal("true", "true")
	case 'f':
		return c.literal("false", "false")
	case 'n':
		return c.literal("null", "null")
	case 'T':
		return c.literal("True", "true")
	case 'F':
		return c.literal("False", "false")
	case 'N':
		return c.literal("None", "null")
	default:
		if c.b[c.i] == '-' || (c.b[c.i] >= '0' && c.b[c.i] <= '9') {
			return c.number()
		}
		return c.fail()
	}
}

func (c *pyConverter) literal(word, jsonWord string) ([]byte, bool) {
	if c.i+len(word) > len(c.b) || string(c.b[c.i:c.i+len(word)]) != word {
		return c.fail()
	}
	c.i += len(word)
	c.changed = true
	c.literals++
	if !c.emit(jsonWord) {
		return c.fail()
	}
	return c.out, true
}

func (c *pyConverter) number() ([]byte, bool) {
	start := c.i
	j := c.i
	if j < len(c.b) && c.b[j] == '-' {
		j++
	}
	if j >= len(c.b) || c.b[j] < '0' || c.b[j] > '9' {
		return c.fail()
	}
	if c.b[j] == '0' {
		j++
	} else {
		for j < len(c.b) && c.b[j] >= '0' && c.b[j] <= '9' {
			j++
		}
	}
	if j < len(c.b) && c.b[j] == '.' {
		j++
		if j >= len(c.b) || c.b[j] < '0' || c.b[j] > '9' {
			return c.fail()
		}
		for j < len(c.b) && c.b[j] >= '0' && c.b[j] <= '9' {
			j++
		}
	}
	if j < len(c.b) && (c.b[j] == 'e' || c.b[j] == 'E') {
		j++
		if j < len(c.b) && (c.b[j] == '+' || c.b[j] == '-') {
			j++
		}
		if j >= len(c.b) || c.b[j] < '0' || c.b[j] > '9' {
			return c.fail()
		}
		for j < len(c.b) && c.b[j] >= '0' && c.b[j] <= '9' {
			j++
		}
	}
	raw := string(c.b[start:j])
	if !validJSONNumber(raw) {
		return c.fail()
	}
	c.i = j
	if !c.emit(raw) {
		return c.fail()
	}
	return c.out, true
}

func (c *pyConverter) object(depth int) ([]byte, bool) {
	c.i++
	if !c.emitByte('{') {
		return c.fail()
	}
	seen := map[string]struct{}{}
	c.skipSpace()
	if c.i < len(c.b) && c.b[c.i] == '}' {
		c.i++
		if !c.emitByte('}') {
			return c.fail()
		}
		return c.out, true
	}
	first := true
	for {
		if !first {
			if !c.emitByte(',') {
				return c.fail()
			}
		}
		first = false
		c.skipSpace()
		if c.i >= len(c.b) || (c.b[c.i] != '\'' && c.b[c.i] != '"') {
			return c.fail()
		}
		key, ok := c.str(c.b[c.i])
		if !ok {
			return c.fail()
		}
		if _, dup := seen[key]; dup {
			return c.fail()
		}
		seen[key] = struct{}{}
		q, _ := json.Marshal(key)
		if !c.emit(string(q)) || !c.emitByte(':') {
			return c.fail()
		}
		c.skipSpace()
		if c.i >= len(c.b) || c.b[c.i] != ':' {
			return c.fail()
		}
		c.i++
		if _, ok := c.value(depth + 1); !ok {
			return c.fail()
		}
		c.skipSpace()
		if c.i >= len(c.b) {
			return c.fail()
		}
		switch c.b[c.i] {
		case ',':
			c.i++
			c.skipSpace()
			if c.i < len(c.b) && c.b[c.i] == '}' {
				return c.fail() // trailing comma
			}
		case '}':
			c.i++
			if !c.emitByte('}') {
				return c.fail()
			}
			return c.out, true
		default:
			return c.fail()
		}
	}
}

func (c *pyConverter) array(depth int) ([]byte, bool) {
	c.i++
	if !c.emitByte('[') {
		return c.fail()
	}
	c.skipSpace()
	if c.i < len(c.b) && c.b[c.i] == ']' {
		c.i++
		if !c.emitByte(']') {
			return c.fail()
		}
		return c.out, true
	}
	first := true
	for {
		if !first {
			if !c.emitByte(',') {
				return c.fail()
			}
		}
		first = false
		if _, ok := c.value(depth + 1); !ok {
			return c.fail()
		}
		c.skipSpace()
		if c.i >= len(c.b) {
			return c.fail()
		}
		switch c.b[c.i] {
		case ',':
			c.i++
			c.skipSpace()
			if c.i < len(c.b) && c.b[c.i] == ']' {
				return c.fail()
			}
		case ']':
			c.i++
			if !c.emitByte(']') {
				return c.fail()
			}
			return c.out, true
		default:
			return c.fail()
		}
	}
}

func (c *pyConverter) str(quote byte) (string, bool) {
	if c.i >= len(c.b) || c.b[c.i] != quote {
		return "", false
	}
	if quote == '\'' {
		c.changed = true
		c.singleQuoted++
	}
	c.i++
	var b strings.Builder
	for c.i < len(c.b) {
		ch := c.b[c.i]
		if ch == quote {
			c.i++
			return b.String(), true
		}
		if ch == '\\' {
			c.i++
			if c.i >= len(c.b) {
				return "", false
			}
			esc := c.b[c.i]
			c.i++
			switch esc {
			case '\\', '\'', '"', '/':
				b.WriteByte(esc)
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case 'b':
				b.WriteByte('\b')
			case 'f':
				b.WriteByte('\f')
			case '\n':
				// line continuation
			case 'u':
				r, ok := c.hexRune(4)
				if !ok {
					return "", false
				}
				if utf16.IsSurrogate(r) {
					if c.i+1 < len(c.b) && c.b[c.i] == '\\' && c.b[c.i+1] == 'u' {
						c.i += 2
						r2, ok := c.hexRune(4)
						if !ok {
							return "", false
						}
						r = utf16.DecodeRune(r, r2)
					} else {
						return "", false
					}
				}
				if r == utf8.RuneError {
					return "", false
				}
				b.WriteRune(r)
			case 'x':
				r, ok := c.hexRune(2)
				if !ok {
					return "", false
				}
				b.WriteRune(r)
			default:
				return "", false
			}
			continue
		}
		if ch == '\'' {
			if quote == '\'' {
				return "", false
			}
			// apostrophe inside a double-quoted string is literal
			b.WriteByte(ch)
			c.i++
			continue
		}
		if ch < 0x20 {
			// literal control characters are preserved; JSON encoding escapes them
			if ch == '\n' || ch == '\r' || ch == '\t' {
				c.newlines++
			}
			b.WriteByte(ch)
			c.i++
			continue
		}
		if ch < utf8.RuneSelf {
			b.WriteByte(ch)
			c.i++
			continue
		}
		r, size := utf8.DecodeRune(c.b[c.i:])
		if r == utf8.RuneError && size == 1 {
			return "", false
		}
		b.WriteRune(r)
		c.i += size
	}
	return "", false
}

func (c *pyConverter) hexRune(n int) (rune, bool) {
	if c.i+n > len(c.b) {
		return 0, false
	}
	v, err := strconv.ParseUint(string(c.b[c.i:c.i+n]), 16, 32)
	if err != nil {
		return 0, false
	}
	c.i += n
	return rune(v), true
}

// RecoverToolEnvelope extracts name + arguments from a raw Hermes
// <tool_call>...</tool_call> body after strict parsing failed. It applies the
// restricted Python-literal conversion to the envelope and returns the
// converted arguments only when the whole envelope is unambiguous.
func RecoverToolEnvelope(envelope []byte, maxDepth int) (string, []byte, *RepairRecord, bool) {
	if name, args, ok := ParseToolEnvelope(envelope, maxDepth); ok {
		return name, args, nil, true
	}
	conv, recs, ok := ConvertPythonLiterals(envelope, maxDepth)
	if !ok || len(recs) == 0 {
		return "", nil, nil, false
	}
	name, args, ok := ParseToolEnvelope(conv, maxDepth)
	if !ok {
		return "", nil, nil, false
	}
	return name, args, &recs[0], true
}

// ParseToolEnvelope parses an already-valid Hermes envelope object.
func ParseToolEnvelope(envelope []byte, maxDepth int) (string, []byte, bool) {
	v, err := DecodeStrict(envelope, maxDepth)
	if err != nil || v.Kind != VObject {
		return "", nil, false
	}
	name := ""
	var args []byte
	seenName, seenArgs := false, false
	for _, m := range v.Obj {
		switch m.Key {
		case "name":
			if seenName || m.Value.Kind != VString || m.Value.Str == "" {
				return "", nil, false
			}
			seenName = true
			name = m.Value.Str
		case "arguments", "parameters":
			if seenArgs || (m.Value.Kind != VObject && m.Value.Kind != VArray) {
				return "", nil, false
			}
			seenArgs = true
			args = append([]byte(nil), m.Value.Raw...)
		default:
			return "", nil, false
		}
	}
	if !seenName || !seenArgs || len(args) == 0 {
		return "", nil, false
	}
	return name, args, true
}

// RecoverContentToolCall extracts exactly one complete Hermes envelope when it
// is the entire assistant content. Ordinary prose or multiple envelopes are
// rejected; the caller must still validate the tool name and schema.
func RecoverContentToolCall(content []byte, maxDepth int) (string, []byte, *RepairRecord, bool) {
	s := bytes.TrimSpace(content)
	const start = "<tool_call>"
	const end = "</tool_call>"
	if !bytes.HasPrefix(s, []byte(start)) || !bytes.HasSuffix(s, []byte(end)) {
		return "", nil, nil, false
	}
	body := bytes.TrimSpace(s[len(start) : len(s)-len(end)])
	if len(body) == 0 || bytes.Contains(body, []byte(start)) || bytes.Contains(body, []byte(end)) {
		return "", nil, nil, false
	}
	return RecoverToolEnvelope(body, maxDepth)
}
