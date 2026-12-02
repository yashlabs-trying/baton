package reliability

import (
	"bufio"
	"encoding/json"
	"os"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// BenchmarkP13BuildToolSet measures per-request tool-schema compilation, the
// cost a compiled-schema cache would remove: the 24-tool agent payload's
// tools, and 64 real Composio schemas (a large MCP tool catalog).
func BenchmarkP13BuildToolSet(b *testing.B) {
	agent := make([]protocol.Tool, 24)
	for i := range agent {
		agent[i] = protocol.Tool{Name: "tool_" + string(rune('a'+i)), Parameters: json.RawMessage(`{"type":"object","properties":{"path":{"type":"string","description":"Repository-relative path"},"options":{"type":"object","properties":{"recursive":{"type":"boolean"},"depth":{"type":"integer","minimum":0,"maximum":32},"mode":{"type":"string","enum":["fast","full","dry"]}},"additionalProperties":false},"lines":{"type":"array","items":{"type":"integer"}}},"required":["path"],"additionalProperties":false}`)}
	}
	sets := map[string][]protocol.Tool{"agent24": agent}
	if f, err := os.Open("../../reports/phase12-ultimate5h/evidence/composio_schemas.jsonl"); err == nil {
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 16<<20)
		var tools []protocol.Tool
		for sc.Scan() && len(tools) < 64 {
			var r struct {
				Slug string          `json:"slug"`
				P    json.RawMessage `json:"input_parameters"`
			}
			if json.Unmarshal(sc.Bytes(), &r) == nil {
				tools = append(tools, protocol.Tool{Name: r.Slug, Parameters: r.P})
			}
		}
		f.Close()
		sets["composio64"] = tools
	}
	for name, tools := range sets {
		b.Run(name+"/compile", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := BuildToolSet(tools); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(name+"/cached", func(b *testing.B) {
			cache := NewSchemaCache(512, 2<<20)
			if _, err := BuildToolSetCached(tools, "t", cache); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := BuildToolSetCached(tools, "t", cache); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
