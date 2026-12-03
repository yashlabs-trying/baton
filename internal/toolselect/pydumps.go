package toolselect

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// pyDumps reproduces Python's json.dumps(json.loads(raw)) with default
// arguments (ensure_ascii=True, separators ", " and ": "). The research
// policy tokenized that text, so equal tokens require equal text.
//
// Scope: strict JSON (RFC 8259) in valid UTF-8. Python extensions such as
// NaN/Infinity literals are rejected; callers abstain on error.
func pyDumps(raw []byte) (string, error) {
	p := pyParser{s: raw}
	p.ws()
	v, err := p.value(0)
	if err != nil {
		return "", err
	}
	p.ws()
	if p.i != len(p.s) {
		return "", errTrailing
	}
	var b strings.Builder
	b.Grow(len(raw) + len(raw)/8)
	v.dump(&b)
	return b.String(), nil
}

var (
	errSyntax   = errors.New("pydumps: invalid JSON")
	errTrailing = errors.New("pydumps: trailing data")
	errDepth    = errors.New("pydumps: nesting too deep")
)

const maxDepth = 512

type pyKind uint8

const (
	pyNull pyKind = iota
	pyBool
	pyNum
	pyStr
	pyArr
	pyObj
)

type pyVal struct {
	kind pyKind
	b    bool
	num  string   // already in Python repr
	str  []rune   // code points; lone surrogates preserved as in Python
	arr  []pyVal  // array items
	keys [][]rune // object keys in first-insertion order
	vals []pyVal  // object values, last assignment wins
}

type pyParser struct {
	s []byte
	i int
}

func (p *pyParser) ws() {
	for p.i < len(p.s) {
		switch p.s[p.i] {
		case ' ', '\t', '\n', '\r':
			p.i++
		default:
			return
		}
	}
}

func (p *pyParser) lit(w string) bool {
	if strings.HasPrefix(string(p.s[p.i:min(len(p.s), p.i+len(w))]), w) {
		p.i += len(w)
		return true
	}
	return false
}

func (p *pyParser) value(depth int) (pyVal, error) {
	if depth > maxDepth {
		return pyVal{}, errDepth
	}
	if p.i >= len(p.s) {
		return pyVal{}, errSyntax
	}
	switch c := p.s[p.i]; {
	case c == '{':
		p.i++
		v := pyVal{kind: pyObj}
		index := map[string]int{}
		p.ws()
		if p.i < len(p.s) && p.s[p.i] == '}' {
			p.i++
			return v, nil
		}
		for {
			p.ws()
			if p.i >= len(p.s) || p.s[p.i] != '"' {
				return pyVal{}, errSyntax
			}
			k, err := p.str()
			if err != nil {
				return pyVal{}, err
			}
			p.ws()
			if p.i >= len(p.s) || p.s[p.i] != ':' {
				return pyVal{}, errSyntax
			}
			p.i++
			p.ws()
			val, err := p.value(depth + 1)
			if err != nil {
				return pyVal{}, err
			}
			// dict(pairs): a repeated key keeps its first position and takes
			// the last value.
			if j, ok := index[string(k)]; ok {
				v.vals[j] = val
			} else {
				index[string(k)] = len(v.keys)
				v.keys = append(v.keys, k)
				v.vals = append(v.vals, val)
			}
			p.ws()
			if p.i >= len(p.s) {
				return pyVal{}, errSyntax
			}
			if p.s[p.i] == ',' {
				p.i++
				continue
			}
			if p.s[p.i] == '}' {
				p.i++
				return v, nil
			}
			return pyVal{}, errSyntax
		}
	case c == '[':
		p.i++
		v := pyVal{kind: pyArr}
		p.ws()
		if p.i < len(p.s) && p.s[p.i] == ']' {
			p.i++
			return v, nil
		}
		for {
			p.ws()
			item, err := p.value(depth + 1)
			if err != nil {
				return pyVal{}, err
			}
			v.arr = append(v.arr, item)
			p.ws()
			if p.i >= len(p.s) {
				return pyVal{}, errSyntax
			}
			if p.s[p.i] == ',' {
				p.i++
				continue
			}
			if p.s[p.i] == ']' {
				p.i++
				return v, nil
			}
			return pyVal{}, errSyntax
		}
	case c == '"':
		s, err := p.str()
		return pyVal{kind: pyStr, str: s}, err
	case c == 't':
		if p.lit("true") {
			return pyVal{kind: pyBool, b: true}, nil
		}
	case c == 'f':
		if p.lit("false") {
			return pyVal{kind: pyBool}, nil
		}
	case c == 'n':
		if p.lit("null") {
			return pyVal{kind: pyNull}, nil
		}
	case c == '-' || (c >= '0' && c <= '9'):
		return p.number()
	}
	return pyVal{}, errSyntax
}

func (p *pyParser) number() (pyVal, error) {
	start := p.i
	if p.s[p.i] == '-' {
		p.i++
	}
	digits := func() int {
		n := 0
		for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
			p.i++
			n++
		}
		return n
	}
	if p.i < len(p.s) && p.s[p.i] == '0' {
		p.i++
	} else if digits() == 0 {
		return pyVal{}, errSyntax
	}
	isFloat := false
	if p.i < len(p.s) && p.s[p.i] == '.' {
		p.i++
		isFloat = true
		if digits() == 0 {
			return pyVal{}, errSyntax
		}
	}
	if p.i < len(p.s) && (p.s[p.i] == 'e' || p.s[p.i] == 'E') {
		p.i++
		isFloat = true
		if p.i < len(p.s) && (p.s[p.i] == '+' || p.s[p.i] == '-') {
			p.i++
		}
		if digits() == 0 {
			return pyVal{}, errSyntax
		}
	}
	text := string(p.s[start:p.i])
	if !isFloat {
		if text == "-0" {
			text = "0" // int("-0") == 0
		}
		return pyVal{kind: pyNum, num: text}, nil
	}
	f, err := strconv.ParseFloat(text, 64)
	if err != nil && !math.IsInf(f, 0) {
		return pyVal{}, errSyntax
	}
	return pyVal{kind: pyNum, num: pyFloatRepr(f)}, nil
}

// pyFloatRepr matches float.__repr__ as emitted by json.dumps.
func pyFloatRepr(f float64) string {
	switch {
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case f == 0:
		if math.Signbit(f) {
			return "-0.0"
		}
		return "0.0"
	}
	sign := ""
	if f < 0 {
		sign, f = "-", -f
	}
	e := strconv.FormatFloat(f, 'e', -1, 64) // d.ddddde±XX, shortest round-trip
	mant, expS, _ := strings.Cut(e, "e")
	exp, _ := strconv.Atoi(expS)
	digits := strings.Replace(mant, ".", "", 1)
	decpt := exp + 1
	if decpt <= -4 || decpt > 16 {
		m := digits[:1]
		if len(digits) > 1 {
			m += "." + digits[1:]
		}
		x := exp
		xs := "+"
		if x < 0 {
			xs, x = "-", -x
		}
		xd := strconv.Itoa(x)
		if len(xd) < 2 {
			xd = "0" + xd
		}
		return sign + m + "e" + xs + xd
	}
	switch {
	case decpt <= 0:
		return sign + "0." + strings.Repeat("0", -decpt) + digits
	case decpt >= len(digits):
		return sign + digits + strings.Repeat("0", decpt-len(digits)) + ".0"
	default:
		return sign + digits[:decpt] + "." + digits[decpt:]
	}
}

func hexVal(c byte) (rune, bool) {
	switch {
	case c >= '0' && c <= '9':
		return rune(c - '0'), true
	case c >= 'a' && c <= 'f':
		return rune(c-'a') + 10, true
	case c >= 'A' && c <= 'F':
		return rune(c-'A') + 10, true
	}
	return 0, false
}

func (p *pyParser) hex4() (rune, bool) {
	if p.i+4 > len(p.s) {
		return 0, false
	}
	var r rune
	for k := 0; k < 4; k++ {
		h, ok := hexVal(p.s[p.i+k])
		if !ok {
			return 0, false
		}
		r = r<<4 | h
	}
	p.i += 4
	return r, true
}

// str decodes a JSON string the way Python's scanner does: a valid surrogate
// pair combines, a lone surrogate is kept as its own code point.
func (p *pyParser) str() ([]rune, error) {
	p.i++ // opening quote
	var out []rune
	for {
		if p.i >= len(p.s) {
			return nil, errSyntax
		}
		c := p.s[p.i]
		switch {
		case c == '"':
			p.i++
			return out, nil
		case c < 0x20:
			return nil, errSyntax // strict=True rejects raw control characters
		case c == '\\':
			p.i++
			if p.i >= len(p.s) {
				return nil, errSyntax
			}
			e := p.s[p.i]
			p.i++
			switch e {
			case '"', '\\', '/':
				out = append(out, rune(e))
			case 'b':
				out = append(out, '\b')
			case 'f':
				out = append(out, '\f')
			case 'n':
				out = append(out, '\n')
			case 'r':
				out = append(out, '\r')
			case 't':
				out = append(out, '\t')
			case 'u':
				r, ok := p.hex4()
				if !ok {
					return nil, errSyntax
				}
				if r >= 0xD800 && r <= 0xDBFF && p.i+6 <= len(p.s) && p.s[p.i] == '\\' && p.s[p.i+1] == 'u' {
					save := p.i
					p.i += 2
					lo, ok := p.hex4()
					if ok && lo >= 0xDC00 && lo <= 0xDFFF {
						r = 0x10000 + (r-0xD800)<<10 + (lo - 0xDC00)
					} else {
						p.i = save
					}
				}
				out = append(out, r)
			default:
				return nil, errSyntax
			}
		default:
			r, size := utf8.DecodeRune(p.s[p.i:])
			if r == utf8.RuneError && size <= 1 {
				return nil, errSyntax // Python decodes request bytes strictly
			}
			out = append(out, r)
			p.i += size
		}
	}
}

const hexDigits = "0123456789abcdef"

func dumpStr(b *strings.Builder, s []rune) {
	b.WriteByte('"')
	u := func(r rune) {
		b.WriteString(`\u`)
		b.WriteByte(hexDigits[r>>12&0xF])
		b.WriteByte(hexDigits[r>>8&0xF])
		b.WriteByte(hexDigits[r>>4&0xF])
		b.WriteByte(hexDigits[r&0xF])
	}
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		default:
			switch {
			case r >= 0x20 && r < 0x7f:
				b.WriteByte(byte(r))
			case r > 0xFFFF:
				r -= 0x10000
				u(0xD800 | (r>>10)&0x3FF)
				u(0xDC00 | r&0x3FF)
			default:
				u(r)
			}
		}
	}
	b.WriteByte('"')
}

func (v *pyVal) dump(b *strings.Builder) {
	switch v.kind {
	case pyNull:
		b.WriteString("null")
	case pyBool:
		if v.b {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case pyNum:
		b.WriteString(v.num)
	case pyStr:
		dumpStr(b, v.str)
	case pyArr:
		b.WriteByte('[')
		for i := range v.arr {
			if i > 0 {
				b.WriteString(", ")
			}
			v.arr[i].dump(b)
		}
		b.WriteByte(']')
	case pyObj:
		b.WriteByte('{')
		for i := range v.keys {
			if i > 0 {
				b.WriteString(", ")
			}
			dumpStr(b, v.keys[i])
			b.WriteString(": ")
			v.vals[i].dump(b)
		}
		b.WriteByte('}')
	}
}
