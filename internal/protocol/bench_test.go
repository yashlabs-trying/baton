package protocol

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/parser"
)

func benchRequestJSON(tools int) []byte {
	var b strings.Builder
	b.WriteString(`{"model":"qwen2.5-0.5b-instruct","messages":[`)
	for i := 0; i < 12; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		role := "user"
		if i%3 == 1 {
			role = "assistant"
		}
		fmt.Fprintf(&b, `{"role":%q,"content":"message %d with some ordinary text for tokenization"}`, role, i)
	}
	b.WriteString(`],"tools":[`)
	for i := 0; i < tools; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"type":"function","function":{"name":"tool%d","description":"Tool %d","parameters":{"type":"object","properties":{"path":{"type":"string"},"line":{"type":"integer"},"content":{"type":"string"}},"required":["path"],"additionalProperties":false}}}`, i, i)
	}
	b.WriteString(`],"tool_choice":"auto","temperature":0.1,"max_tokens":300}`)
	return []byte(b.String())
}

func BenchmarkDecodeOpenAIRequest(b *testing.B) {
	for _, n := range []int{1, 8, 32} {
		body := benchRequestJSON(n)
		b.Run(fmt.Sprintf("tools=%d", n), func(b *testing.B) {
			b.SetBytes(int64(len(body)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				req, err := DecodeOpenAIChatRequest(body)
				if err != nil {
					b.Fatal(err)
				}
				if _, err := req.ToAgentIR(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkDecodeJSONOnly(b *testing.B) {
	body := benchRequestJSON(8)
	b.SetBytes(int64(len(body)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		var req struct {
			Model    string            `json:"model"`
			Messages []json.RawMessage `json:"messages"`
			Tools    []json.RawMessage `json:"tools"`
		}
		if err := json.Unmarshal(body, &req); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkScanOnly(b *testing.B) {
	body := benchRequestJSON(8)
	b.SetBytes(int64(len(body)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sc := parser.NewScanner(parser.Limits{MaxDepth: 128, MaxBytes: len(body) + 1})
		if err := sc.Feed(body, func(parser.Event) error { return nil }); err != nil {
			b.Fatal(err)
		}
		if err := sc.Finish(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkJSONUnmarshalOnly(b *testing.B) {
	body := benchRequestJSON(8)
	b.SetBytes(int64(len(body)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		var req OpenAIChatRequest
		if err := json.Unmarshal(body, &req); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkToAgentIR(b *testing.B) {
	body := benchRequestJSON(8)
	var req OpenAIChatRequest
	if err := json.Unmarshal(body, &req); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := req.ToAgentIR(); err != nil {
			b.Fatal(err)
		}
	}
}
