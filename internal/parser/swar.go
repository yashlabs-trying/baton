package parser

import "encoding/binary"

const (
	swarLo = 0x0101010101010101
	swarHi = 0x8080808080808080
)

// plainRun returns the length of the longest prefix of b made only of bytes
// that need no attention inside a JSON string: 0x20..0x7F except '"' and
// '\\'. It inspects eight bytes per step.
//
// The word test may flag a byte above a genuine match (borrow propagation)
// but never misses one, so a flagged word is re-examined byte by byte and
// the result is exact.
func plainRun(b []byte) int {
	i := 0
	for ; i+8 <= len(b); i += 8 {
		x := binary.LittleEndian.Uint64(b[i:])
		ctl := (x - 0x20*swarLo) &^ x // high bit set where a byte < 0x20 (or above a borrow)
		q := x ^ (0x22 * swarLo)
		q = (q - swarLo) &^ q // high bit set where a byte == '"'
		bs := x ^ (0x5C * swarLo)
		bs = (bs - swarLo) &^ bs // high bit set where a byte == '\\'
		if (ctl|q|bs|x)&swarHi != 0 {
			break
		}
	}
	for i < len(b) {
		c := b[i]
		if c < 0x20 || c >= 0x80 || c == '"' || c == '\\' {
			break
		}
		i++
	}
	return i
}
