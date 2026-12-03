package model

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
)

func benchSpecs(n int) ([]ChatMessage, []ToolSpec) {
	params := json.RawMessage(`{"type":"object","properties":{"path":{"type":"string"},"line":{"type":"integer"},"content":{"type":"string"}},"required":["path"],"additionalProperties":false}`)
	msgs := make([]ChatMessage, 0, 12)
	for i := 0; i < 6; i++ {
		msgs = append(msgs, ChatMessage{Role: "user", Content: fmt.Sprintf("message %d with ordinary text", i)})
		msgs = append(msgs, ChatMessage{Role: "assistant", Content: "ack"})
	}
	tools := make([]ToolSpec, 0, n)
	for i := 0; i < n; i++ {
		tools = append(tools, ToolSpec{Name: fmt.Sprintf("tool%d", i), Description: "A tool", Parameters: params})
	}
	return msgs, tools
}

func BenchmarkRenderQwen(b *testing.B) {
	reg, err := LoadRegistry(filepath.Join("..", "..", "profiles", "models"))
	if err != nil {
		b.Fatal(err)
	}
	p, _ := reg.Get("qwen2.5-0.5b-instruct")
	rend, err := NewRenderer(p)
	if err != nil {
		b.Fatal(err)
	}
	for _, n := range []int{1, 8, 32} {
		msgs, tools := benchSpecs(n)
		b.Run(fmt.Sprintf("tools=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := rend.RenderRequest(msgs, tools, true); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
