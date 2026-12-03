package parser

import (
	"encoding/json"
	"testing"
	"unicode/utf8"
)

func FuzzUnquoteStringMatchesEncodingJSON(f *testing.F) {
	for _, s := range []string{`""`, `"a"`, `"\n\t\"\\\/"`, `"é😀"`, `"\ud800"`, `"héllo"`, `"a"b"`, "\"\x01\"", `"\x"`, `"\u12"`, `"abc\"`, `x`, `"` + "\xff" + `"`} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		got, err := UnquoteString(raw)
		var want string
		werr := json.Unmarshal(raw, &want)
		// encoding/json accepts a literal surrounded by whitespace and
		// substitutes U+FFFD for invalid UTF-8; UnquoteString accepts exactly
		// one literal and rejects invalid UTF-8 (the scanner already did).
		exact := len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"'
		if werr == nil && exact && utf8.Valid(raw) {
			if err != nil || got != want {
				t.Fatalf("%q: got %q,%v want %q", raw, got, err, want)
			}
			return
		}
		if err == nil && (werr != nil || !utf8.Valid(raw)) {
			t.Fatalf("%q accepted (%q) but encoding/json err=%v utf8=%v", raw, got, werr, utf8.Valid(raw))
		}
	})
}
