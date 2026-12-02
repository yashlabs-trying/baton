package parser

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Limits enforced by the parser. Values are deliberately conservative; the
// gateway exposes configuration but never allows zero (unbounded).
type Limits struct {
	MaxDepth     int
	MaxToolCalls int
	MaxBytes     int
	MaxCallBytes int
}

func (l Limits) normalized() Limits {
	if l.MaxDepth <= 0 {
		l.MaxDepth = 64
	}
	if l.MaxToolCalls <= 0 {
		l.MaxToolCalls = 32
	}
	if l.MaxBytes <= 0 {
		l.MaxBytes = 4 << 20
	}
	if l.MaxCallBytes <= 0 {
		l.MaxCallBytes = 1 << 20
	}
	return l
}

// ScanError classifies a structural parse failure.
type ScanError struct {
	Code   string
	Offset int64
	Detail string
}

func (e *ScanError) Error() string {
	if e.Offset >= 0 {
		return fmt.Sprintf("%s at byte %d: %s", e.Code, e.Offset, e.Detail)
	}
	return e.Code + ": " + e.Detail
}

func scanErr(code string, off int64, format string, args ...any) *ScanError {
	return &ScanError{Code: code, Offset: off, Detail: fmt.Sprintf(format, args...)}
}

// EventKind identifies a structural JSON event. All offsets are absolute
// within the scanner's byte stream.
type EventKind int

const (
	EvObjectStart EventKind = iota + 1
	EvObjectEnd
	EvArrayStart
	EvArrayEnd
	EvKey
	EvString
	EvNumber
	EvBool
	EvNull
	// EvValueEnd is emitted when any value (scalar or container) completes.
	// Depth is 1 for the root value. Key is set when the value is a direct
	// member of an object.
	EvValueEnd
)

// Event is a scanner output. Start is inclusive, End exclusive.
type Event struct {
	Kind  EventKind
	Start int64
	End   int64
	Depth int
	Key   string
	Str   string
	Bool  bool
}

// Scanner is an incremental, non-recursive JSON structural scanner. It
// validates syntax, UTF-8, duplicate object keys, depth, and JSON number
// grammar. It never builds the value tree, so memory is bounded by the
// caller's buffer plus the key sets of open objects.
type Scanner struct {
	lim Limits

	pos    int64
	mode   scanMode
	stack  []frame
	values []valueFrame

	// string state
	inString           bool
	strKey             bool
	strStart           int64
	strRaw             []byte
	escaped            bool
	uniRemain          int
	uniHigh            rune
	utf8need           int
	utf8buf            []byte
	pendingKey         *string
	pendingStringEvent *Event

	// scalar state
	scalarStart int64
	scalarBuf   []byte

	done      bool
	maxKeySet int
}

type scanMode int

const (
	mValue scanMode = iota
	mObjKey
	mObjColon
	mArrayValue
	mAfterValue
	mString
	mScalar
	mDone
)

type frame struct {
	isObject   bool
	keys       map[string]struct{}
	afterComma bool
}

type valueFrame struct {
	start       int64
	key         string
	hasKey      bool
	isContainer bool
}

func NewScanner(lim Limits) *Scanner {
	return &Scanner{lim: lim.normalized(), maxKeySet: 1 << 16}
}

// Feed consumes a chunk. Event callbacks must not retain Event memory beyond
// the call except scalar/key strings which are copied by value.
func (s *Scanner) Feed(chunk []byte, emit func(Event) error) error {
	if s.done {
		// Only whitespace may follow the root value.
		for _, c := range chunk {
			if !isSpace(c) {
				return scanErr("trailing_data", s.pos, "non-whitespace after root value")
			}
			s.pos++
		}
		return nil
	}
	i := 0
	for i < len(chunk) {
		c := chunk[i]
		pos := s.pos
		switch s.mode {
		case mValue:
			if isSpace(c) {
				s.pos++
				i++
				continue
			}
			switch c {
			case '{':
				if err := s.pushContainer(true, pos, emit); err != nil {
					return err
				}
				s.pos++
				i++
				s.mode = mObjKey
			case '[':
				if err := s.pushContainer(false, pos, emit); err != nil {
					return err
				}
				s.pos++
				i++
				s.mode = mArrayValue
			case '"':
				s.beginValue(pos)
				s.pos++
				i++
				s.beginString(false, pos)
				s.mode = mString
			case 't', 'f', 'n', '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
				s.beginValue(pos)
				s.beginScalar(pos)
				s.mode = mScalar
			default:
				return scanErr("unexpected_token", pos, "%q", c)
			}
		case mObjKey:
			if isSpace(c) {
				s.pos++
				i++
				continue
			}
			if c == '}' {
				if s.top().afterComma {
					return scanErr("trailing_comma", pos, "object")
				}
				if err := s.closeContainer(true, pos, emit); err != nil {
					return err
				}
				s.pos++
				i++
				if err := s.afterValue(emit); err != nil {
					return err
				}
				continue
			}
			if c != '"' {
				return scanErr("expected_key", pos, "%q", c)
			}
			s.pos++
			i++
			s.beginString(true, pos)
			s.mode = mString
		case mObjColon:
			if isSpace(c) {
				s.pos++
				i++
				continue
			}
			if c != ':' {
				return scanErr("expected_colon", pos, "%q", c)
			}
			s.pos++
			i++
			s.mode = mValue
		case mArrayValue:
			if isSpace(c) {
				s.pos++
				i++
				continue
			}
			if c == ']' {
				if s.top().afterComma {
					return scanErr("trailing_comma", pos, "array")
				}
				if err := s.closeContainer(false, pos, emit); err != nil {
					return err
				}
				s.pos++
				i++
				if err := s.afterValue(emit); err != nil {
					return err
				}
				continue
			}
			s.mode = mValue
		case mAfterValue:
			if isSpace(c) {
				s.pos++
				i++
				continue
			}
			top := s.top()
			if c == ',' {
				top.afterComma = true
				s.pos++
				i++
				if top.isObject {
					s.mode = mObjKey
				} else {
					s.mode = mArrayValue
				}
				continue
			}
			if top.isObject && c == '}' {
				if err := s.closeContainer(true, pos, emit); err != nil {
					return err
				}
				s.pos++
				i++
				if err := s.afterValue(emit); err != nil {
					return err
				}
				continue
			}
			if !top.isObject && c == ']' {
				if err := s.closeContainer(false, pos, emit); err != nil {
					return err
				}
				s.pos++
				i++
				if err := s.afterValue(emit); err != nil {
					return err
				}
				continue
			}
			return scanErr("expected_separator", pos, "%q", c)
		case mString:
			consumed, err := s.feedString(c, chunk, i)
			if err != nil {
				return err
			}
			i += consumed
			if s.pendingStringEvent != nil {
				ev := *s.pendingStringEvent
				s.pendingStringEvent = nil
				if err := emit(ev); err != nil {
					return err
				}
				if err := s.completeValue(ev.End, emit); err != nil {
					return err
				}
				if len(s.stack) == 0 {
					s.mode = mDone
					s.done = true
				}
			}
		case mScalar:
			if isDelimiter(c) {
				if err := s.finishScalar(emit); err != nil {
					return err
				}
				if len(s.stack) == 0 {
					s.mode = mDone
					s.done = true
				} else {
					s.mode = mAfterValue
				}
				continue
			}
			if s.pos-s.scalarStart >= 128 {
				return scanErr("scalar_too_long", s.scalarStart, "scalar exceeds 128 bytes")
			}
			s.scalarBuf = append(s.scalarBuf, c)
			s.pos++
			i++
		case mDone:
			if isSpace(c) {
				s.pos++
				i++
				continue
			}
			return scanErr("trailing_data", pos, "non-whitespace after root value")
		}
	}
	return nil
}

// Finish reports whether the stream ended with a complete root value.
func (s *Scanner) Finish() error {
	if s.mode == mString {
		return scanErr("truncated", s.strStart, "unterminated string")
	}
	if s.mode == mScalar {
		// A scalar at EOF is complete; validate it below.
		if err := s.finishScalar(func(Event) error { return nil }); err != nil {
			return err
		}
		if len(s.stack) == 0 {
			s.mode = mDone
			s.done = true
			return nil
		}
		s.mode = mAfterValue
	}
	if len(s.stack) > 0 {
		top := s.top()
		return scanErr("truncated", s.pos, "unclosed %s", containerName(top.isObject))
	}
	if s.mode != mDone {
		if s.mode == mValue || s.mode == mObjKey || s.mode == mArrayValue {
			return scanErr("truncated", s.pos, "incomplete value")
		}
		return scanErr("truncated", s.pos, "incomplete JSON")
	}
	return nil
}

// Complete reports whether the root value has been fully scanned.
func (s *Scanner) Complete() bool { return s.mode == mDone && len(s.stack) == 0 }

func (s *Scanner) top() *frame {
	if len(s.stack) == 0 {
		return nil
	}
	return &s.stack[len(s.stack)-1]
}

func containerName(obj bool) string {
	if obj {
		return "object"
	}
	return "array"
}

func (s *Scanner) pushContainer(object bool, start int64, emit func(Event) error) error {
	if len(s.stack) >= s.lim.MaxDepth {
		return scanErr("depth_exceeded", start, "depth %d", len(s.stack)+1)
	}
	s.beginValue(start)
	s.values[len(s.values)-1].isContainer = true
	s.stack = append(s.stack, frame{isObject: object})
	kind := EvArrayStart
	if object {
		kind = EvObjectStart
	}
	key := s.values[len(s.values)-1].key
	return emit(Event{Kind: kind, Start: start, End: start + 1, Depth: len(s.values), Key: key})
}

func (s *Scanner) beginValue(start int64) {
	key := ""
	hasKey := false
	if s.pendingKey != nil {
		key = *s.pendingKey
		hasKey = true
		s.pendingKey = nil
	}
	s.values = append(s.values, valueFrame{start: start, key: key, hasKey: hasKey, isContainer: false})
}

func (s *Scanner) closeContainer(object bool, end int64, emit func(Event) error) error {
	if len(s.stack) == 0 {
		return scanErr("unexpected_close", end, "no open container")
	}
	top := s.top()
	if top.isObject != object {
		return scanErr("mismatched_close", end, "expected %s", containerName(top.isObject))
	}
	kind := EvObjectEnd
	if !object {
		kind = EvArrayEnd
	}
	if err := emit(Event{Kind: kind, Start: end, End: end + 1}); err != nil {
		return err
	}
	s.stack = s.stack[:len(s.stack)-1]
	return s.completeValue(end+1, emit)
}

func (s *Scanner) afterValue(emit func(Event) error) error {
	if len(s.stack) == 0 {
		s.mode = mDone
		s.done = true
		return nil
	}
	top := s.top()
	top.afterComma = false
	s.mode = mAfterValue
	if top.isObject {
		// The caller just finished an object member value. The next token is
		// either ',' or '}'.
	}
	return nil
}

func (s *Scanner) beginString(isKey bool, start int64) {
	s.inString = true
	s.strKey = isKey
	s.strStart = start
	s.strRaw = s.strRaw[:0]
	s.escaped = false
	s.uniRemain = 0
	s.uniHigh = 0
	s.utf8need = 0
	s.utf8buf = s.utf8buf[:0]
}

// feedString consumes string bytes starting at chunk[i] (the byte after the
// opening quote for the first call). Returns bytes consumed including the
// closing quote.
func (s *Scanner) feedString(c byte, chunk []byte, i int) (int, error) {
	consumed := 0
	for i < len(chunk) {
		// Fast path: with no escape, \u digits or partial UTF-8 pending,
		// skip a run of bytes that need no state change: printable ASCII
		// other than '"' and '\\', and complete valid UTF-8 sequences.
		// Anything else falls through to the byte-wise state machine below,
		// so acceptance is unchanged.
		if s.uniRemain == 0 && !s.escaped && s.utf8need == 0 {
			j := i
			for j < len(chunk) {
				j += plainRun(chunk[j:])
				if j >= len(chunk) || chunk[j] < utf8.RuneSelf {
					break // '"', '\\', a control byte, or end of chunk
				}
				r, size := utf8.DecodeRune(chunk[j:])
				if r == utf8.RuneError && size <= 1 {
					break // incomplete or invalid: let the slow path decide
				}
				j += size
			}
			if n := j - i; n > 0 {
				if s.strKey {
					s.strRaw = append(s.strRaw, chunk[i:j]...)
				}
				s.pos += int64(n)
				consumed += n
				i = j
				if i >= len(chunk) {
					break
				}
			}
		}
		c = chunk[i]
		if s.uniRemain > 0 {
			if !isHex(c) {
				return 0, scanErr("invalid_escape", s.pos, "expected hex digit")
			}
			if s.strKey {
				s.strRaw = append(s.strRaw, c)
			}
			s.uniRemain--
			s.pos++
			i++
			consumed++
			continue
		}
		if s.escaped {
			switch c {
			case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
				if s.strKey {
					s.strRaw = append(s.strRaw, c)
				}
				s.escaped = false
				s.pos++
				i++
				consumed++
			case 'u':
				if s.strKey {
					s.strRaw = append(s.strRaw, c)
				}
				s.escaped = false
				s.uniRemain = 4
				s.pos++
				i++
				consumed++
			default:
				return 0, scanErr("invalid_escape", s.pos, "\\%c", c)
			}
			continue
		}
		// A pending multi-byte UTF-8 sequence must be continued before any
		// other byte is interpreted. Checking it after the quote, backslash
		// and control cases let a sequence split across Feed calls be
		// terminated by '"' (or '\\') and accepted as valid.
		if s.utf8need > 0 && c < utf8.RuneSelf {
			return 0, scanErr("invalid_utf8", s.pos, "truncated UTF-8 sequence")
		}
		switch {
		case c == '\\':
			if s.strKey {
				s.strRaw = append(s.strRaw, c)
			}
			s.escaped = true
			s.pos++
			i++
			consumed++
		case c == '"':
			// closing quote
			end := s.pos + 1
			s.pos++
			i++
			consumed++
			s.inString = false
			if err := s.finishString(end, chunk, i-consumed); err != nil {
				return 0, err
			}
			return consumed, nil
		case c < 0x20:
			return 0, scanErr("control_char", s.pos, "unescaped control byte 0x%02x", c)
		case s.utf8need > 0:
			if c < utf8.RuneSelf {
				return 0, scanErr("invalid_utf8", s.pos, "truncated UTF-8 sequence")
			}
			s.utf8buf = append(s.utf8buf, c)
			if s.strKey {
				s.strRaw = append(s.strRaw, c)
			}
			s.utf8need--
			s.pos++
			i++
			consumed++
			if s.utf8need == 0 && !utf8.Valid(s.utf8buf) {
				return 0, scanErr("invalid_utf8", s.pos, "invalid UTF-8 sequence")
			}
		case c < utf8.RuneSelf:
			if s.strKey {
				s.strRaw = append(s.strRaw, c)
			}
			s.pos++
			i++
			consumed++
		default:
			need := utf8SeqLen(c)
			if need < 2 {
				return 0, scanErr("invalid_utf8", s.pos, "invalid UTF-8 leading byte")
			}
			if len(chunk)-i < need {
				s.utf8buf = append(s.utf8buf[:0], chunk[i:]...)
				if s.strKey {
					s.strRaw = append(s.strRaw, chunk[i:]...)
				}
				s.utf8need = need - (len(chunk) - i)
				n := int64(len(chunk) - i)
				s.pos += n
				i = len(chunk)
				consumed += int(n)
				continue
			}
			seq := chunk[i : i+need]
			if !utf8.Valid(seq) {
				return 0, scanErr("invalid_utf8", s.pos, "invalid UTF-8 sequence")
			}
			if s.strKey {
				s.strRaw = append(s.strRaw, seq...)
			}
			s.pos += int64(need)
			i += need
			consumed += need
		}
	}
	return consumed, nil
}

func (s *Scanner) finishString(end int64, chunk []byte, _ int) error {
	if !s.strKey {
		// String values are validated by feedString (escapes, control bytes,
		// UTF-8) but are never materialized. Callers that need a value use its
		// exact byte span and decode it themselves.
		ev := Event{Kind: EvString, Start: s.strStart, End: end}
		s.pendingStringEvent = &ev
		s.mode = mAfterValue
		if s.top() != nil {
			s.top().afterComma = false
		}
		return nil
	}
	raw := s.strRaw
	if !utf8.Valid(raw) {
		return scanErr("invalid_utf8", s.strStart, "invalid UTF-8 in string")
	}
	str, err := unquoteJSONString(raw)
	if err != nil {
		return scanErr("invalid_string", s.strStart, "%v", err)
	}
	// Duplicate keys are rejected in every object, at every depth.
	top := s.top()
	if top == nil || !top.isObject {
		return scanErr("unexpected_key", s.strStart, "key outside object")
	}
	if top.keys == nil {
		top.keys = map[string]struct{}{}
	}
	if _, dup := top.keys[str]; dup {
		return scanErr("duplicate_key", s.strStart, "%q", str)
	}
	if len(top.keys) >= s.maxKeySet {
		return scanErr("too_many_keys", s.strStart, "object exceeds %d keys", s.maxKeySet)
	}
	top.keys[str] = struct{}{}
	keyCopy := str
	s.pendingKey = &keyCopy
	s.mode = mObjColon
	return nil
}

func (s *Scanner) beginScalar(start int64) {
	s.scalarStart = start
	s.scalarBuf = s.scalarBuf[:0]
}

func (s *Scanner) finishScalar(emit func(Event) error) error {
	raw := string(s.scalarBuf)
	kind := EvNull
	val := false
	switch raw {
	case "true":
		kind, val = EvBool, true
	case "false":
		kind = EvBool
	case "null":
		kind = EvNull
	default:
		if !validJSONNumber(raw) {
			return scanErr("invalid_number", s.scalarStart, "%q", raw)
		}
		kind = EvNumber
	}
	start := s.scalarStart
	end := s.pos
	s.scalarBuf = s.scalarBuf[:0]
	s.mode = mAfterValue
	if s.top() != nil {
		s.top().afterComma = false
	}
	return s.emitScalar(emit, Event{Kind: kind, Start: start, End: end, Bool: val})
}

func (s *Scanner) emitScalar(emit func(Event) error, ev Event) error {
	ev.Depth = len(s.values)
	if err := emit(ev); err != nil {
		return err
	}
	return s.completeValue(ev.End, emit)
}

// completeValue pops the value stack and emits EvValueEnd.
func (s *Scanner) completeValue(end int64, emit func(Event) error) error {
	if len(s.values) == 0 {
		return scanErr("internal", end, "value stack underflow")
	}
	vf := s.values[len(s.values)-1]
	s.values = s.values[:len(s.values)-1]
	depth := len(s.values) + 1
	ev := Event{Kind: EvValueEnd, Start: vf.start, End: end, Depth: depth}
	if vf.hasKey {
		ev.Key = vf.key
	}
	if err := emit(ev); err != nil {
		return err
	}
	return nil
}

func isSpace(c byte) bool     { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }
func isDelimiter(c byte) bool { return isSpace(c) || c == ',' || c == ']' || c == '}' }
func isHex(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func unquoteJSONString(raw []byte) (string, error) {
	if !utf8.Valid(raw) {
		return "", fmt.Errorf("invalid UTF-8")
	}
	if bytes.IndexByte(raw, '\\') < 0 {
		return string(raw), nil
	}
	var b strings.Builder
	b.Grow(len(raw))
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if c != '\\' {
			b.WriteByte(c)
			continue
		}
		i++
		if i >= len(raw) {
			return "", fmt.Errorf("truncated escape")
		}
		switch raw[i] {
		case '"', '\\', '/':
			b.WriteByte(raw[i])
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'u':
			r, next, ok := decodeUnicodeEscape(raw, i)
			if !ok {
				return "", fmt.Errorf("invalid \\u escape")
			}
			i = next
			b.WriteRune(r)
		default:
			return "", fmt.Errorf("invalid escape")
		}
	}
	return b.String(), nil
}

// decodeUnicodeEscape consumes the four hex digits after "\\u" at i and, when
// present, a following low surrogate. Invalid lone surrogates decode to the
// replacement rune, matching encoding/json's permissive behavior.
func decodeUnicodeEscape(raw []byte, i int) (rune, int, bool) {
	if i+4 >= len(raw) {
		return 0, i, false
	}
	r, ok := hex4(raw[i+1 : i+5])
	if !ok {
		return 0, i, false
	}
	next := i + 4
	if utf16.IsSurrogate(r) {
		if r >= 0xD800 && r <= 0xDBFF && next+6 < len(raw) && raw[next+1] == '\\' && raw[next+2] == 'u' {
			if r2, ok2 := hex4(raw[next+3 : next+7]); ok2 && r2 >= 0xDC00 && r2 <= 0xDFFF {
				return utf16.DecodeRune(r, r2), next + 6, true
			}
		}
		return utf8.RuneError, next, true
	}
	return r, next, true
}

func hex4(b []byte) (rune, bool) {
	if len(b) < 4 {
		return 0, false
	}
	var r rune
	for _, c := range b[:4] {
		r <<= 4
		switch {
		case c >= '0' && c <= '9':
			r |= rune(c - '0')
		case c >= 'a' && c <= 'f':
			r |= rune(c-'a') + 10
		case c >= 'A' && c <= 'F':
			r |= rune(c-'A') + 10
		default:
			return 0, false
		}
	}
	return r, true
}

// validJSONNumber implements the RFC 8259 number grammar without accepting
// NaN/Infinity/leading plus/leading zeros.
func validJSONNumber(s string) bool {
	if s == "" {
		return false
	}
	i := 0
	if s[i] == '-' {
		i++
		if i == len(s) {
			return false
		}
	}
	if s[i] == '0' {
		i++
	} else if s[i] >= '1' && s[i] <= '9' {
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	} else {
		return false
	}
	if i < len(s) && s[i] == '.' {
		i++
		if i == len(s) || s[i] < '0' || s[i] > '9' {
			return false
		}
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		if i == len(s) || s[i] < '0' || s[i] > '9' {
			return false
		}
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	}
	return i == len(s)
}

// Value is a strict decoded JSON value preserving member order.
type Value struct {
	Kind  ValueKind
	Str   string
	Num   json.Number
	Bool  bool
	Arr   []*Value
	Obj   []Member
	Start int
	End   int
	Raw   []byte
}

type Member struct {
	Key   string
	Value *Value
}

type ValueKind int

const (
	VNull ValueKind = iota
	VBool
	VNumber
	VString
	VArray
	VObject
)

func (v *Value) KindName() string {
	switch v.Kind {
	case VNull:
		return "null"
	case VBool:
		return "boolean"
	case VNumber:
		return "number"
	case VString:
		return "string"
	case VArray:
		return "array"
	case VObject:
		return "object"
	}
	return "unknown"
}

// DecodeStrict decodes JSON, rejecting duplicate keys, invalid UTF-8,
// non-finite numbers, and excessive depth.
func DecodeStrict(b []byte, maxDepth int) (*Value, error) {
	if maxDepth <= 0 {
		maxDepth = 64
	}
	d := &strictDecoder{b: b, maxDepth: maxDepth}
	d.skipSpace()
	v, err := d.value(1)
	if err != nil {
		return nil, err
	}
	d.skipSpace()
	if d.i != len(b) {
		return nil, scanErr("trailing_data", int64(d.i), "trailing bytes after JSON value")
	}
	return v, nil
}

type strictDecoder struct {
	b        []byte
	i        int
	maxDepth int
}

func (d *strictDecoder) skipSpace() {
	for d.i < len(d.b) && isSpace(d.b[d.i]) {
		d.i++
	}
}

func (d *strictDecoder) value(depth int) (*Value, error) {
	if depth > d.maxDepth {
		return nil, scanErr("depth_exceeded", int64(d.i), "depth %d", depth)
	}
	d.skipSpace()
	if d.i >= len(d.b) {
		return nil, scanErr("truncated", int64(d.i), "unexpected end of JSON")
	}
	start := d.i
	switch c := d.b[d.i]; {
	case c == '{':
		return d.object(depth, start)
	case c == '[':
		return d.array(depth, start)
	case c == '"':
		s, err := d.string()
		if err != nil {
			return nil, err
		}
		return &Value{Kind: VString, Str: s, Start: start, End: d.i, Raw: d.b[start:d.i]}, nil
	case c == 't':
		if err := d.literal("true"); err != nil {
			return nil, err
		}
		return &Value{Kind: VBool, Bool: true, Start: start, End: d.i, Raw: d.b[start:d.i]}, nil
	case c == 'f':
		if err := d.literal("false"); err != nil {
			return nil, err
		}
		return &Value{Kind: VBool, Start: start, End: d.i, Raw: d.b[start:d.i]}, nil
	case c == 'n':
		if err := d.literal("null"); err != nil {
			return nil, err
		}
		return &Value{Kind: VNull, Start: start, End: d.i, Raw: d.b[start:d.i]}, nil
	case c == '-' || (c >= '0' && c <= '9'):
		return d.number(start)
	default:
		return nil, scanErr("unexpected_token", int64(d.i), "%q", c)
	}
}

func (d *strictDecoder) literal(lit string) error {
	if len(d.b)-d.i < len(lit) || string(d.b[d.i:d.i+len(lit)]) != lit {
		return scanErr("invalid_literal", int64(d.i), "expected %s", lit)
	}
	d.i += len(lit)
	return nil
}

func (d *strictDecoder) number(start int) (*Value, error) {
	j := d.i
	if j < len(d.b) && d.b[j] == '-' {
		j++
	}
	for j < len(d.b) && d.b[j] >= '0' && d.b[j] <= '9' {
		j++
	}
	if j < len(d.b) && d.b[j] == '.' {
		j++
		for j < len(d.b) && d.b[j] >= '0' && d.b[j] <= '9' {
			j++
		}
	}
	if j < len(d.b) && (d.b[j] == 'e' || d.b[j] == 'E') {
		j++
		if j < len(d.b) && (d.b[j] == '+' || d.b[j] == '-') {
			j++
		}
		for j < len(d.b) && d.b[j] >= '0' && d.b[j] <= '9' {
			j++
		}
	}
	raw := string(d.b[d.i:j])
	if !validJSONNumber(raw) {
		return nil, scanErr("invalid_number", int64(d.i), "%q", raw)
	}
	d.i = j
	return &Value{Kind: VNumber, Num: json.Number(raw), Start: start, End: j, Raw: d.b[start:j]}, nil
}

func (d *strictDecoder) string() (string, error) {
	if d.b[d.i] != '"' {
		return "", scanErr("expected_string", int64(d.i), "%q", d.b[d.i])
	}
	start := d.i
	d.i++
	for d.i < len(d.b) {
		c := d.b[d.i]
		switch {
		case c == '"':
			raw := d.b[start+1 : d.i]
			if !utf8.Valid(raw) {
				return "", scanErr("invalid_utf8", int64(start), "invalid UTF-8")
			}
			d.i++
			return unquoteJSONString(raw)
		case c == '\\':
			if d.i+1 >= len(d.b) {
				return "", scanErr("truncated", int64(start), "unterminated escape")
			}
			if d.b[d.i+1] == 'u' {
				if d.i+6 > len(d.b) {
					return "", scanErr("truncated", int64(d.i), "short \\u escape")
				}
				for k := d.i + 2; k < d.i+6; k++ {
					if !isHex(d.b[k]) {
						return "", scanErr("invalid_escape", int64(d.i), "bad hex digit")
					}
				}
				d.i += 6
			} else {
				d.i += 2
			}
		case c < 0x20:
			return "", scanErr("control_char", int64(d.i), "unescaped control byte 0x%02x", c)
		case c < utf8.RuneSelf:
			d.i++
		default:
			r, size := utf8.DecodeRune(d.b[d.i:])
			if r == utf8.RuneError && size == 1 {
				return "", scanErr("invalid_utf8", int64(d.i), "invalid UTF-8")
			}
			d.i += size
		}
	}
	return "", scanErr("truncated", int64(start), "unterminated string")
}

func (d *strictDecoder) object(depth, start int) (*Value, error) {
	d.i++ // {
	v := &Value{Kind: VObject, Start: start}
	seen := map[string]struct{}{}
	d.skipSpace()
	if d.i < len(d.b) && d.b[d.i] == '}' {
		d.i++
		v.End = d.i
		v.Raw = d.b[start:d.i]
		return v, nil
	}
	for {
		d.skipSpace()
		if d.i >= len(d.b) {
			return nil, scanErr("truncated", int64(start), "unterminated object")
		}
		if d.b[d.i] != '"' {
			return nil, scanErr("expected_key", int64(d.i), "%q", d.b[d.i])
		}
		keyStart := d.i
		key, err := d.string()
		if err != nil {
			return nil, err
		}
		if _, dup := seen[key]; dup {
			return nil, scanErr("duplicate_key", int64(keyStart), "%q", key)
		}
		seen[key] = struct{}{}
		d.skipSpace()
		if d.i >= len(d.b) || d.b[d.i] != ':' {
			return nil, scanErr("expected_colon", int64(d.i), "")
		}
		d.i++
		val, err := d.value(depth + 1)
		if err != nil {
			return nil, err
		}
		v.Obj = append(v.Obj, Member{Key: key, Value: val})
		d.skipSpace()
		if d.i >= len(d.b) {
			return nil, scanErr("truncated", int64(start), "unterminated object")
		}
		switch d.b[d.i] {
		case ',':
			d.i++
		case '}':
			d.i++
			v.End = d.i
			v.Raw = d.b[start:d.i]
			return v, nil
		default:
			return nil, scanErr("expected_separator", int64(d.i), "%q", d.b[d.i])
		}
	}
}

func (d *strictDecoder) array(depth, start int) (*Value, error) {
	d.i++ // [
	v := &Value{Kind: VArray, Start: start}
	d.skipSpace()
	if d.i < len(d.b) && d.b[d.i] == ']' {
		d.i++
		v.End = d.i
		v.Raw = d.b[start:d.i]
		return v, nil
	}
	for {
		val, err := d.value(depth + 1)
		if err != nil {
			return nil, err
		}
		v.Arr = append(v.Arr, val)
		d.skipSpace()
		if d.i >= len(d.b) {
			return nil, scanErr("truncated", int64(start), "unterminated array")
		}
		switch d.b[d.i] {
		case ',':
			d.i++
		case ']':
			d.i++
			v.End = d.i
			v.Raw = d.b[start:d.i]
			return v, nil
		default:
			return nil, scanErr("expected_separator", int64(d.i), "%q", d.b[d.i])
		}
	}
}

func utf8SeqLen(b byte) int {
	switch {
	case b&0x80 == 0:
		return 1
	case b&0xE0 == 0xC0:
		return 2
	case b&0xF0 == 0xE0:
		return 3
	case b&0xF8 == 0xF0:
		return 4
	default:
		return 0
	}
}

// UnquoteString decodes one complete JSON string literal (including its
// quotes) with full validation: no unescaped '"' or control byte inside,
// valid escapes, valid UTF-8. It produces the same string as encoding/json
// for every valid literal, and rejects invalid UTF-8 where encoding/json
// would substitute U+FFFD. It is used where the strict scanner has already
// proven the literal's span, so the caller does not pay for a second
// generic JSON scan.
func UnquoteString(raw []byte) (string, error) {
	if len(raw) < 2 || raw[0] != '"' || raw[len(raw)-1] != '"' {
		return "", fmt.Errorf("not a JSON string literal")
	}
	inner := raw[1 : len(raw)-1]
	// One pass: plain runs are skipped eight bytes at a time and copied in
	// bulk, non-ASCII runes are validated where they occur, and escapes are
	// decoded in place. Escapes always produce valid UTF-8.
	var b strings.Builder
	run := 0
	for i := 0; i < len(inner); {
		i += plainRun(inner[i:])
		if i >= len(inner) {
			break
		}
		c := inner[i]
		if c >= utf8.RuneSelf {
			r, size := utf8.DecodeRune(inner[i:])
			if r == utf8.RuneError && size == 1 {
				return "", fmt.Errorf("invalid UTF-8")
			}
			i += size
			continue
		}
		if c < 0x20 {
			return "", fmt.Errorf("unescaped control byte 0x%02x", c)
		}
		if c == '"' {
			return "", fmt.Errorf("unescaped quote")
		}
		if b.Cap() == 0 {
			b.Grow(len(inner))
		}
		b.Write(inner[run:i])
		i++
		if i >= len(inner) {
			return "", fmt.Errorf("truncated escape")
		}
		switch inner[i] {
		case '"', '\\', '/':
			b.WriteByte(inner[i])
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'u':
			r, next, ok := decodeUnicodeEscape(inner, i)
			if !ok {
				return "", fmt.Errorf("invalid \\u escape")
			}
			i = next
			b.WriteRune(r)
		default:
			return "", fmt.Errorf("invalid escape")
		}
		i++
		run = i
	}
	if b.Cap() == 0 {
		return string(inner), nil
	}
	b.Write(inner[run:])
	return b.String(), nil
}
