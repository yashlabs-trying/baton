package parser

import (
	"encoding/json"
	"strings"
	"testing"
)

func scanAll(t *testing.T, input string, chunkSize int) ([]Event, error) {
	t.Helper()
	s := NewScanner(Limits{})
	var events []Event
	emit := func(ev Event) error {
		events = append(events, ev)
		return nil
	}
	b := []byte(input)
	for i := 0; i < len(b); i += chunkSize {
		end := i + chunkSize
		if end > len(b) {
			end = len(b)
		}
		if err := s.Feed(b[i:end], emit); err != nil {
			return events, err
		}
	}
	if err := s.Finish(); err != nil {
		return events, err
	}
	return events, nil
}

func TestScannerValid(t *testing.T) {
	cases := []string{
		`{}`,
		`[]`,
		`{"name":"x","arguments":{"a":1,"b":[true,null,"s"]}}`,
		`{"a":-1.5e10,"b":"\u00e9\ud83d\ude00"}`,
		`"root"`,
		`42`,
		`true`,
	}
	for _, c := range cases {
		for _, chunk := range []int{1, 2, 3, 7, 1024} {
			if _, err := scanAll(t, c, chunk); err != nil {
				t.Fatalf("input %q chunk %d: %v", c, chunk, err)
			}
		}
	}
}

func TestScannerValueEnd(t *testing.T) {
	events, err := scanAll(t, `{"name":"f","arguments":{"path":"a","n":2}}`, 3)
	if err != nil {
		t.Fatal(err)
	}
	var top []Event
	for _, ev := range events {
		if ev.Kind == EvValueEnd && ev.Depth == 2 {
			top = append(top, ev)
		}
	}
	if len(top) != 2 {
		t.Fatalf("want 2 top-level values, got %d: %+v", len(top), top)
	}
	if top[0].Key != "name" || top[0].End-top[0].Start != int64(len(`"f"`)) {
		t.Fatalf("name span wrong: %+v", top[0])
	}
	if top[1].Key != "arguments" {
		t.Fatalf("arguments key wrong: %+v", top[1])
	}
}

func TestScannerErrors(t *testing.T) {
	cases := []struct {
		input string
		code  string
	}{
		{`{"a":1,"a":2}`, "duplicate_key"},
		{`{"a":"x` + "\n" + `"}`, "control_char"},
		{`{"a":1,}`, "trailing_comma"},
		{`[1,2,]`, "trailing_comma"},
		{`{"a":}`, "unexpected_token"},
		{`{"a" 1}`, "expected_colon"},
		{`{"a":01}`, "invalid_number"},
		{`{"a":NaN}`, "unexpected_token"},
		{`{"a":"\x"}`, "invalid_escape"},
		{`{"a":1`, "truncated"},
		{`{"a":"x`, "truncated"},
		{`{"a":1} x`, "trailing_data"},
		{`{"a":[1,2}`, "expected_separator"},
	}
	for _, c := range cases {
		_, err := scanAll(t, c.input, 2)
		if err == nil {
			t.Fatalf("input %q: expected error %s", c.input, c.code)
		}
		se, ok := err.(*ScanError)
		if !ok || se.Code != c.code {
			t.Fatalf("input %q: got %v, want %s", c.input, err, c.code)
		}
	}
}

func TestScannerEscapedDuplicateKey(t *testing.T) {
	_, err := scanAll(t, `{"a":1,"\u0061":2}`, 1)
	if err == nil {
		t.Fatal("escaped duplicate key accepted")
	}
	if se, ok := err.(*ScanError); !ok || se.Code != "duplicate_key" {
		t.Fatalf("got %v", err)
	}
}

func TestScannerDepthLimit(t *testing.T) {
	depth := 100
	input := strings.Repeat("[", depth) + strings.Repeat("]", depth)
	_, err := scanAll(t, input, 1)
	if err == nil {
		t.Fatal("expected depth error")
	}
	if se, ok := err.(*ScanError); !ok || se.Code != "depth_exceeded" {
		t.Fatalf("got %v", err)
	}
}

func TestDecodeStrict(t *testing.T) {
	v, err := DecodeStrict([]byte(`{"a":1,"b":[true,null,"x"],"c":{"d":-2.5}}`), 32)
	if err != nil {
		t.Fatal(err)
	}
	if v.Kind != VObject || len(v.Obj) != 3 {
		t.Fatalf("unexpected value: %+v", v)
	}
	found := false
	for _, m := range v.Obj {
		if m.Key == "c" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing c")
	}
	for _, bad := range []string{
		`{"a":1,"a":2}`,
		`{"a":1,}`,
		`{"a":01}`,
		`{"a":1} x`,
		`{"a":"` + "\x01" + `"}`,
	} {
		if _, err := DecodeStrict([]byte(bad), 16); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}

func TestDecodeStringUnicode(t *testing.T) {
	v, err := DecodeStrict([]byte(`"\ud83d\ude00 \u00e9"`), 8)
	if err != nil {
		t.Fatal(err)
	}
	if v.Str != "😀 é" {
		t.Fatalf("got %q", v.Str)
	}
}

func TestDecodeNumberKinds(t *testing.T) {
	for _, n := range []string{"0", "-0", "1", "-1", "1.5", "1e10", "1E+10", "-2.5e-3"} {
		if _, err := DecodeStrict([]byte(n), 4); err != nil {
			t.Fatalf("%s: %v", n, err)
		}
	}
	for _, n := range []string{"01", "+1", "1.", ".5", "1e", "Infinity", "NaN"} {
		if _, err := DecodeStrict([]byte(n), 4); err == nil {
			t.Fatalf("%s accepted", n)
		}
	}
}

func TestValueRawPreserved(t *testing.T) {
	in := `{"a": 1.50, "b": "x\u0041"}`
	v, err := DecodeStrict([]byte(in), 8)
	if err != nil {
		t.Fatal(err)
	}
	if string(v.Obj[0].Value.Raw) != "1.50" {
		t.Fatalf("raw lost: %q", v.Obj[0].Value.Raw)
	}
	if v.Obj[1].Value.Str != "xA" {
		t.Fatalf("string unescape wrong: %q", v.Obj[1].Value.Str)
	}
	var want map[string]any
	if err := json.Unmarshal([]byte(in), &want); err != nil {
		t.Fatal(err)
	}
}
