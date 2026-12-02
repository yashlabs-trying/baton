package parser

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"unicode/utf8"
)

// oracleStrict is an independent implementation of the scanner's acceptance
// rules built on encoding/json's tokenizer: one JSON value, nothing but
// whitespace after it, valid UTF-8, no duplicate keys in any object, and a
// nesting depth limit. It shares no code with Scanner.
func oracleStrict(b []byte, maxDepth int) error {
	if !utf8.Valid(b) {
		return errors.New("utf8")
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	type obj struct {
		keys   map[string]bool
		expKey bool
	}
	var stack []*obj
	depth := 0
	seen := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if seen && depth == 0 {
			return errors.New("trailing")
		}
		var top *obj
		if len(stack) > 0 {
			top = stack[len(stack)-1]
		}
		isKey := top != nil && top.keys != nil && top.expKey
		switch t := tok.(type) {
		case json.Delim:
			switch t {
			case '{', '[':
				if isKey {
					return errors.New("container as key")
				}
				if top != nil && top.keys != nil {
					top.expKey = true
				}
				depth++
				if depth > maxDepth {
					return errors.New("depth")
				}
				o := &obj{}
				if t == '{' {
					o.keys = map[string]bool{}
					o.expKey = true
				}
				stack = append(stack, o)
			case '}', ']':
				stack = stack[:len(stack)-1]
				depth--
				if depth == 0 {
					seen = true
				}
			}
		default:
			// The scanner caps number literals at 128 bytes (documented limit).
			if n, ok := tok.(json.Number); ok && len(n) > 128 {
				return errors.New("scalar too long")
			}
			if isKey {
				k := tok.(string)
				if top.keys[k] {
					return errors.New("duplicate")
				}
				top.keys[k] = true
				top.expKey = false
				continue
			}
			if top != nil && top.keys != nil {
				top.expKey = true
			}
			if depth == 0 {
				seen = true
			}
		}
	}
	if !seen {
		return errors.New("empty")
	}
	return nil
}

func scanStrict(b []byte, maxDepth int) error {
	sc := NewScanner(Limits{MaxDepth: maxDepth, MaxBytes: len(b) + 1})
	if err := sc.Feed(b, func(Event) error { return nil }); err != nil {
		return err
	}
	return sc.Finish()
}

// scanChunked feeds b in fixed-size chunks to exercise cross-chunk state
// (strings, escapes and UTF-8 sequences split across Feed calls).
func scanChunked(b []byte, maxDepth, chunk int) ([]Event, error) {
	sc := NewScanner(Limits{MaxDepth: maxDepth, MaxBytes: len(b) + 1})
	var evs []Event
	for i := 0; i < len(b); i += chunk {
		j := min(i+chunk, len(b))
		if err := sc.Feed(b[i:j], func(e Event) error { evs = append(evs, e); return nil }); err != nil {
			return nil, err
		}
	}
	return evs, sc.Finish()
}

var oracleSeeds = []string{
	`{}`, `[]`, `"x"`, `0`, `-0.5e+10`, `true`, `null`, ` {"a":1} `,
	`{"a":"plain ascii string"}`, `{"a":"esc \" \\ \/ \b \f \n \r \t"}`,
	`{"a":"é✓😀"}`, `{"a":"héllo ✓ 😀"}`, `{"a":1,"a":2}`,
	`{"a":{"b":1,"b":2}}`, `[{"a":1},{"a":1}]`, `{"a":"x"} x`, `{"a":"\x01"}`,
	`{"a":"\q"}`, `{"a":"\u12"}`, `{"a":"\ud800"}`, "{\"a\":\"\xff\"}", "{\"a\":\"\xe2\x9c\"}",
	`{"a":01}`, `{"a":1.}`, `{"a":.5}`, `[1,]`, `{"a":1,}`, `{"a" 1}`, `{1:2}`,
	`{"messages":[{"role":"user","content":"` + strings.Repeat("abc\\n\\\"def ", 200) + `"}]}`,
	`[[[[[[[[[[[[[[[[[[[[1]]]]]]]]]]]]]]]]]]]`,
}

func TestScannerMatchesIndependentOracle(t *testing.T) {
	for _, s := range oracleSeeds {
		b := []byte(s)
		want := oracleStrict(b, 16)
		got := scanStrict(b, 16)
		if (want == nil) != (got == nil) {
			t.Errorf("%q: scanner err=%v oracle err=%v", s, got, want)
		}
	}
}

func FuzzScannerMatchesIndependentOracle(f *testing.F) {
	for _, s := range oracleSeeds {
		f.Add([]byte(s), uint8(7))
	}
	f.Fuzz(func(t *testing.T, b []byte, chunk uint8) {
		want := oracleStrict(b, 16)
		got := scanStrict(b, 16)
		if (want == nil) != (got == nil) {
			t.Fatalf("%q: scanner err=%v oracle err=%v", b, got, want)
		}
		// Chunked feeding must agree with one-shot feeding, events included.
		one, err1 := scanChunked(b, 16, len(b)+1)
		ch, err2 := scanChunked(b, 16, int(chunk%31)+1)
		if (err1 == nil) != (err2 == nil) {
			t.Fatalf("%q: chunked err=%v whole err=%v", b, err2, err1)
		}
		if err1 == nil && len(one) != len(ch) {
			t.Fatalf("%q: event count %d vs %d", b, len(one), len(ch))
		}
		if err1 == nil {
			for i := range one {
				if one[i].Kind != ch[i].Kind || one[i].Start != ch[i].Start || one[i].End != ch[i].End || one[i].Key != ch[i].Key {
					t.Fatalf("%q: event %d differs: %+v vs %+v", b, i, one[i], ch[i])
				}
			}
		}
	})
}

// TestSplitUTF8BeforeQuoteRejected is the Phase 13 regression test for a
// sequence split across Feed calls being closed by '"': the Hermes raw
// tool-call parser feeds one byte at a time, so this path is reachable for
// model-generated arguments.
func TestSplitUTF8BeforeQuoteRejected(t *testing.T) {
	for _, in := range []string{"{\"a\":\"\xe2\x9c\"}", "{\"a\":\"\xe2\\n\"}", "{\"a\":\"\xf0\x9f\x98\x01\"}"} {
		for chunk := 1; chunk <= len(in); chunk++ {
			if _, err := scanChunked([]byte(in), 16, chunk); err == nil {
				t.Fatalf("%q accepted with chunk size %d", in, chunk)
			}
		}
	}
}
