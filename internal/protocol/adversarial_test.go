package protocol

import (
	"io"
	"strings"
	"testing"
)

// TestAdversarialSSEInputs feeds malformed or pathological SSE streams through
// the decoder. The contract is: no panic, bounded memory (enforced by the
// decoder), and a deterministic error or event.
func TestAdversarialSSEInputs(t *testing.T) {
	cases := []string{
		"",
		"\n\n\n",
		"data:\n\n",
		"data: \n\n",
		"data: {\n\n",
		"data: [DONE]\n\n",
		"data: [DONE]\n\ndata: [DONE]\n\n",
		"data: not-json\n\n",
		"data: null\n\n",
		"data: []\n\n",
		"data: {}\n\ndata: [DONE]\n\n",
		"event: message\ndata: {}\n\n",
		": comment\n\ndata: {}\n\n",
		":\n",
		"data: {}\r\n\r\n",
		"data:{\"a\":1}\n\n",
		"data:  {\"a\":1}\n\n",
		"data: {\"a\":1}\ndata: {\"b\":2}\n\n",
		"data: {\"a\":\n\n",
		"data: \"unterminated\n\n",
		"data: " + strings.Repeat("x", 4096) + "\n\n",
		"data: " + strings.Repeat("{", 2048) + "\n\n",
		"data: " + strings.Repeat("[", 2048) + "\n\n",
		"data: {\"choices\":[{\"delta\":{\"content\":\"\\u0000\"}}]}\n\n",
		"data: {\"choices\":[{\"delta\":{\"content\":\"\\ud800\"}}]}\n\n",
		"data: {\"error\":null}\n\n",
		"data: {\"error\":{}}\n\n",
		"data: {\"choices\":\"not-array\"}\n\n",
		"data: {\"choices\":[null]}\n\n",
		"data: {\"choices\":[{}]}\n\n",
	}
	// Add generated adversarial shapes.
	for i := 0; i < 70; i++ {
		var b strings.Builder
		switch i % 4 {
		case 0:
			b.WriteString(`data: {"choices":[{"delta":{"tool_calls":[{"index":-1,"function":{"arguments":"{"}}]}}]}`)
			b.WriteString("\n\n")
		case 1:
			b.WriteString("data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":999999,\"function\":{\"name\":\"")
			b.WriteString(strings.Repeat("n", i))
			b.WriteString("\"}}]}}]}\n\n")
		case 2:
			b.WriteString("data: ")
			b.WriteString(strings.Repeat(" ", i))
			b.WriteString("{\"choices\":[]}\n\n")
		case 3:
			b.WriteString("data: {\"choices\":[{\"delta\":{\"content\":\"")
			b.WriteString(strings.Repeat("\\", i))
			b.WriteString("\"}}]}\n\n")
		}
		cases = append(cases, b.String())
	}
	if len(cases) < 100 {
		t.Fatalf("only %d scenarios", len(cases))
	}
	for i, in := range cases {
		for split := 1; split <= 5; split++ {
			dec := NewSSEDecoder(&slowReader{s: in, n: split}, 1<<20)
			for j := 0; j < 64; j++ {
				p, err := dec.Next()
				if err != nil {
					if err == io.EOF {
						break
					}
					break
				}
				if len(p) > 1<<20 {
					t.Fatalf("case %d: oversized event", i)
				}
				if IsDone(p) {
					break
				}
			}
		}
	}
}

func FuzzSSEDecoder(f *testing.F) {
	f.Add([]byte("data: {}\n\n"))
	f.Add([]byte("data: [DONE]\n\n"))
	f.Add([]byte(": c\n\ndata: {\"a\":1}\n\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		dec := NewSSEDecoder(strings.NewReader(string(data)), 1<<20)
		for i := 0; i < 64; i++ {
			if _, err := dec.Next(); err != nil {
				return
			}
		}
	})
}
