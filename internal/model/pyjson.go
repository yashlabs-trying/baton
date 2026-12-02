package model

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/yashlabs-opensource/baton/internal/parser"
)

// Ordered JSON encoding that matches Python's json.dumps defaults as used by
// Hugging Face chat templates (separators ", " and ": ", non-ASCII preserved).
// This is required for byte-exact prompt rendering in the raw-generation path.

type KV struct {
	Key   string
	Value any
}

type Obj []KV

func FromValue(v *parser.Value) any {
	switch v.Kind {
	case parser.VNull:
		return nil
	case parser.VBool:
		return v.Bool
	case parser.VString:
		return v.Str
	case parser.VNumber:
		return rawNumber{Text: string(v.Num)}
	case parser.VArray:
		arr := make([]any, 0, len(v.Arr))
		for _, item := range v.Arr {
			arr = append(arr, FromValue(item))
		}
		return arr
	case parser.VObject:
		o := make(Obj, 0, len(v.Obj))
		for _, m := range v.Obj {
			o = append(o, KV{Key: m.Key, Value: FromValue(m.Value)})
		}
		return o
	}
	return nil
}

type rawNumber struct{ Text string }

// PyJSON encodes v using Python json.dumps-compatible formatting.
func PyJSON(v any) ([]byte, error) {
	var b bytes.Buffer
	if err := pyEncode(&b, v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func pyEncode(b *bytes.Buffer, v any) error {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if x {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case string:
		pyString(b, x)
	case rawNumber:
		b.WriteString(pyNumber(x.Text))
	case float64:
		b.WriteString(pyFloat(x))
	case int:
		b.WriteString(strconv.Itoa(x))
	case int64:
		b.WriteString(strconv.FormatInt(x, 10))
	case []any:
		b.WriteByte('[')
		for i, item := range x {
			if i > 0 {
				b.WriteString(", ")
			}
			if err := pyEncode(b, item); err != nil {
				return err
			}
		}
		b.WriteByte(']')
	case Obj:
		b.WriteByte('{')
		for i, kv := range x {
			if i > 0 {
				b.WriteString(", ")
			}
			pyString(b, kv.Key)
			b.WriteString(": ")
			if err := pyEncode(b, kv.Value); err != nil {
				return err
			}
		}
		b.WriteByte('}')
	default:
		return fmt.Errorf("pyjson: unsupported type %T", v)
	}
	return nil
}

func pyString(b *bytes.Buffer, s string) {
	// Reuse encoding/json escaping but disable HTML escaping.
	var tmp bytes.Buffer
	enc := json.NewEncoder(&tmp)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	out := bytes.TrimSuffix(tmp.Bytes(), []byte("\n"))
	b.Write(out)
}

// pyNumber re-encodes a JSON number the way Python's json round-trip would.
func pyNumber(text string) string {
	if !strings.ContainsAny(text, ".eE") {
		// Integer. Python normalizes -0 to 0; all other integer spellings are
		// already canonical JSON (leading zeros are rejected upstream).
		if text == "-0" || text == "-0.0" {
			return "0"
		}
		return text
	}
	f, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
		return text
	}
	return pyFloat(f)
}

// pyFloat formats a float like Python's repr (used by json.dumps).
func pyFloat(f float64) string {
	if f == 0 {
		if math.Signbit(f) {
			return "-0.0"
		}
		return "0.0"
	}
	// Obtain shortest round-trip digits and decimal exponent from 'e' form.
	e := strconv.FormatFloat(f, 'e', -1, 64) // e.g. -1.25e+02
	neg := false
	if strings.HasPrefix(e, "-") {
		neg = true
		e = e[1:]
	}
	epos := strings.IndexByte(e, 'e')
	if epos < 0 {
		return e
	}
	mant := e[:epos]
	exp, _ := strconv.Atoi(e[epos+1:])
	digits := strings.ReplaceAll(mant, ".", "")
	sign := ""
	if neg {
		sign = "-"
	}
	if exp >= 16 || exp < -4 {
		var sb strings.Builder
		sb.WriteString(sign)
		sb.WriteByte(digits[0])
		if len(digits) > 1 {
			sb.WriteByte('.')
			sb.WriteString(digits[1:])
		}
		sb.WriteByte('e')
		if exp >= 0 {
			sb.WriteByte('+')
		} else {
			sb.WriteByte('-')
			exp = -exp
		}
		es := strconv.Itoa(exp)
		if len(es) < 2 {
			sb.WriteByte('0')
		}
		sb.WriteString(es)
		return sb.String()
	}
	// Fixed notation.
	var sb strings.Builder
	sb.WriteString(sign)
	if exp >= 0 {
		ip := exp + 1
		if ip >= len(digits) {
			sb.WriteString(digits)
			sb.WriteString(strings.Repeat("0", ip-len(digits)))
			sb.WriteString(".0")
		} else {
			sb.WriteString(digits[:ip])
			sb.WriteByte('.')
			sb.WriteString(digits[ip:])
		}
	} else {
		sb.WriteString("0.")
		sb.WriteString(strings.Repeat("0", -exp-1))
		sb.WriteString(digits)
	}
	return sb.String()
}

var _ = utf8.RuneLen
