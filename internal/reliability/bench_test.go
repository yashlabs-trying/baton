package reliability

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

func benchTools(n int) []protocol.Tool {
	out := make([]protocol.Tool, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, protocol.Tool{
			Name: fmt.Sprintf("tool%d", i), Description: "A tool",
			Parameters: json.RawMessage(`{"type":"object","properties":{"path":{"type":"string"},"line":{"type":"integer"},"content":{"type":"string"}},"required":["path"],"additionalProperties":false}`),
		})
	}
	return out
}

func BenchmarkBuildToolSet(b *testing.B) {
	for _, n := range []int{1, 8, 32} {
		tools := benchTools(n)
		b.Run(fmt.Sprintf("tools=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := BuildToolSet(tools); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkValidateSingleCall(b *testing.B) {
	ts, _ := BuildToolSet(benchTools(8))
	cands := []Candidate{{Name: "tool0", Arguments: []byte(`{"path":"a.go","line":1}`)}}
	pol := DefaultPolicy()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		o := ValidateCalls(cands, ts, pol)
		if !o.AllValid {
			b.Fatal(o.Code)
		}
	}
}
