package compat

import (
	"bytes"
	"encoding/json"
	"errors"
	"unsafe"
)

// KeySpan locates one top-level member of a JSON object without decoding it.
// Key aliases the scanned buffer (no allocation); clone it to retain it.
type KeySpan struct {
	Key      string
	KeyStart int // index of the opening quote of the key
	ValStart int // first byte of the value
	ValEnd   int // one past the last byte of the value
}

var errNotObject = errors.New("jsonscan: body is not a JSON object")
var errMalformed = errors.New("jsonscan: malformed JSON")

func isSpace(c byte) bool { return c == ' ' || c == '\n' || c == '\r' || c == '\t' }

func skipSpace(b []byte, i int) int {
	for i < len(b) && isSpace(b[i]) {
		i++
	}
	return i
}

// skipString expects b[i]=='"' and returns the index after the closing quote.
// It jumps between quote characters with bytes.IndexByte (vectorised memchr in
// the Go runtime) instead of inspecting every byte, which matters because
// agent request bodies are dominated by long message strings.
func skipString(b []byte, i int) (end int, hasEsc bool, err error) {
	j := i + 1
	for {
		k := bytes.IndexByte(b[j:], '"')
		if k < 0 {
			return 0, false, errMalformed
		}
		q := j + k
		n := 0
		for p := q - 1; p > i && b[p] == '\\'; p-- {
			n++
		}
		if n%2 == 0 {
			return q + 1, bytes.IndexByte(b[i+1:q], '\\') >= 0, nil
		}
		j = q + 1
	}
}

// skipValue returns the index one past the JSON value starting at b[i].
func skipValue(b []byte, i int) (int, error) {
	if i >= len(b) {
		return 0, errMalformed
	}
	switch b[i] {
	case '"':
		e, _, err := skipString(b, i)
		return e, err
	case '{', '[':
		depth := 0
		for i < len(b) {
			// structural characters only matter outside strings: walk the
			// segment up to the next quote, then hop over the string.
			q := bytes.IndexByte(b[i:], '"')
			seg := len(b) - i
			if q >= 0 {
				seg = q
			}
			for k := 0; k < seg; k++ {
				switch b[i+k] {
				case '{', '[':
					depth++
				case '}', ']':
					depth--
					if depth == 0 {
						return i + k + 1, nil
					}
				}
			}
			if q < 0 {
				return 0, errMalformed
			}
			e, _, err := skipString(b, i+q)
			if err != nil {
				return 0, err
			}
			i = e
		}
		return 0, errMalformed
	default: // number, true, false, null
		start := i
		for i < len(b) {
			c := b[i]
			if c == ',' || c == '}' || c == ']' || isSpace(c) {
				break
			}
			i++
		}
		if i == start {
			return 0, errMalformed
		}
		return i, nil
	}
}

// ScanTopLevel walks the members of the top-level object in order. fn returns
// false to stop early. Cost is a single linear pass with no allocation except
// for keys that contain escapes.
func ScanTopLevel(b []byte, fn func(KeySpan) bool) error {
	i := skipSpace(b, 0)
	if i >= len(b) || b[i] != '{' {
		return errNotObject
	}
	stopped := false
	wrapped := func(k KeySpan) bool {
		if !fn(k) {
			stopped = true
			return false
		}
		return true
	}
	end, err := scanObjectAt(b, i, wrapped)
	if err != nil {
		return err
	}
	if stopped {
		return nil
	}
	// A valid JSON document has no trailing non-space bytes. Without this
	// check a rewriter could forward `{"messages":00}00`, which other parsers
	// may accept or interpret differently.
	if skipSpace(b, end) != len(b) {
		return errMalformed
	}
	return nil
}

// scanObjectAt scans the object starting at b[i]=='{' and returns the index
// one past its closing brace (or where fn stopped).
func scanObjectAt(b []byte, i int, fn func(KeySpan) bool) (int, error) {
	i = skipSpace(b, i+1)
	if i < len(b) && b[i] == '}' {
		return i + 1, nil
	}
	for i < len(b) {
		if b[i] != '"' {
			return 0, errMalformed
		}
		ks := i
		ke, esc, err := skipString(b, i)
		if err != nil {
			return 0, err
		}
		var key string
		if esc {
			if err := json.Unmarshal(b[ks:ke], &key); err != nil {
				return 0, err
			}
		} else if ke-ks > 2 {
			// zero-copy view into b; valid only while b is alive and unmodified.
			// Callers that retain keys must strings.Clone them.
			key = unsafe.String(&b[ks+1], ke-ks-2)
		}
		i = skipSpace(b, ke)
		if i >= len(b) || b[i] != ':' {
			return 0, errMalformed
		}
		i = skipSpace(b, i+1)
		vs := i
		ve, err := skipValue(b, i)
		if err != nil {
			return 0, err
		}
		if !fn(KeySpan{Key: key, KeyStart: ks, ValStart: vs, ValEnd: ve}) {
			return ve, nil
		}
		i = skipSpace(b, ve)
		if i < len(b) && b[i] == ',' {
			i = skipSpace(b, i+1)
			continue
		}
		if i < len(b) && b[i] == '}' {
			return i + 1, nil
		}
		return 0, errMalformed
	}
	return 0, errMalformed
}

// TopLevelValue returns the raw bytes of one top-level member.
func TopLevelValue(b []byte, key string) ([]byte, bool) {
	var out []byte
	found := false
	_ = ScanTopLevel(b, func(k KeySpan) bool {
		if k.Key == key {
			out, found = b[k.ValStart:k.ValEnd], true
			return false
		}
		return true
	})
	return out, found
}

// PatchOp edits one top-level member. Exactly one of Delete / RenameTo / Value is used;
// Value with a key that does not exist appends a new member.
type PatchOp struct {
	Key      string
	Delete   bool
	RenameTo string
	Value    []byte // raw JSON replacement (or insertion)
}

// PatchTopLevel rewrites only the members named in ops and copies every other
// byte range verbatim. Nested structures (messages, tools) are never decoded.
func PatchTopLevel(b []byte, ops []PatchOp, dst []byte) ([]byte, error) {
	var spans []KeySpan
	if err := ScanTopLevel(b, func(k KeySpan) bool { spans = append(spans, k); return true }); err != nil {
		return nil, err
	}
	return PatchSpans(b, spans, ops, dst), nil
}

// PatchSpans is PatchTopLevel when the caller already has the member spans
// from its own scan (the fast path does), so the body is not scanned twice.
func PatchSpans(b []byte, spans []KeySpan, ops []PatchOp, dst []byte) []byte {
	need := len(b) + 64
	for _, op := range ops {
		need += len(op.Value) + len(op.RenameTo)
	}
	if cap(dst) < need {
		dst = make([]byte, 0, need) // one allocation instead of append-doubling on large bodies
	}
	dst = append(dst[:0], '{')
	first := true
	applied := make([]bool, len(ops))
	emit := func(key string, raw []byte, quotedKey []byte) {
		if !first {
			dst = append(dst, ',')
		}
		first = false
		if quotedKey != nil {
			dst = append(dst, quotedKey...)
		} else {
			dst = appendQuoted(dst, key)
		}
		dst = append(dst, ':')
		dst = append(dst, raw...)
	}
outer:
	for _, k := range spans {
		for oi := range ops {
			op := &ops[oi]
			if op.Key != k.Key {
				continue
			}
			applied[oi] = true
			switch {
			case op.Delete:
				continue outer
			case op.RenameTo != "":
				emit(op.RenameTo, b[k.ValStart:k.ValEnd], nil)
				continue outer
			case op.Value != nil:
				emit(k.Key, op.Value, nil)
				continue outer
			}
		}
		// untouched member: copy key and value bytes exactly (key end = 1 + closing quote of key)
		ke, _, _ := skipString(b, k.KeyStart)
		emit("", b[k.ValStart:k.ValEnd], b[k.KeyStart:ke])
	}
	for oi, op := range ops {
		if !applied[oi] && op.Value != nil && !op.Delete {
			emit(op.Key, op.Value, nil)
		}
	}
	dst = append(dst, '}')
	return dst
}

func appendQuoted(dst []byte, s string) []byte {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 || c == '"' || c == '\\' {
			q, _ := json.Marshal(s)
			return append(dst, q...)
		}
	}
	dst = append(dst, '"')
	dst = append(dst, s...)
	return append(dst, '"')
}
