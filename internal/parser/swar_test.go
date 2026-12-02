package parser

import "testing"

func plainRunSlow(b []byte) int {
	for i, c := range b {
		if c < 0x20 || c >= 0x80 || c == '"' || c == '\\' {
			return i
		}
	}
	return len(b)
}

func TestPlainRunExhaustivePairs(t *testing.T) {
	// Every byte value at every offset of a 17-byte window, and every pair of
	// adjacent byte values in the first word, against the byte-wise oracle.
	buf := make([]byte, 17)
	for pos := 0; pos < len(buf); pos++ {
		for v := 0; v < 256; v++ {
			for k := range buf {
				buf[k] = 'a'
			}
			buf[pos] = byte(v)
			if got, want := plainRun(buf), plainRunSlow(buf); got != want {
				t.Fatalf("pos=%d v=%#x: got %d want %d", pos, v, got, want)
			}
		}
	}
	w := []byte("aaaaaaaaaa")
	for a := 0; a < 256; a++ {
		for b := 0; b < 256; b++ {
			w[3], w[4] = byte(a), byte(b)
			if got, want := plainRun(w), plainRunSlow(w); got != want {
				t.Fatalf("pair %#x %#x: got %d want %d", a, b, got, want)
			}
		}
	}
}

func FuzzPlainRun(f *testing.F) {
	f.Add([]byte("hello \"world\" \\ \x01 é"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if got, want := plainRun(b), plainRunSlow(b); got != want {
			t.Fatalf("got %d want %d for %q", got, want, b)
		}
	})
}
