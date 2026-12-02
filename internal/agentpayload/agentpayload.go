// Package agentpayload generates the deterministic agent-shaped OpenAI Chat
// requests used by the Phase 13 benchmarks and load harness, so in-process
// and end-to-end measurements use byte-identical inputs.
package agentpayload

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Generate builds a deterministic OpenAI Chat request of roughly target
// bytes shaped like a coding-agent turn: a long system prompt, 24 tools with
// nested schemas, then alternating assistant tool calls and tool results
// whose content looks like source code and command output (newlines,
// quotes, backslashes, tabs and non-ASCII text, so string decoding does real
// unescaping work). Used by Phase 13 stage profiles and benchmarks.
func Generate(target int, stream bool) []byte {
	var b strings.Builder
	nTools := min(24, max(1, target/4096))
	sys := strings.Repeat("You are a careful coding agent. Follow repository conventions, run tests, and explain changes. ", min(40, max(1, target/2048)))
	fmt.Fprintf(&b, `{"model":"qwen2.5-7b-instruct-awq","stream":%t,"max_tokens":1024,"temperature":0.2,"messages":[{"role":"system","content":%s}`, stream, mustJSON(sys))
	b.WriteString(`,{"role":"user","content":"Fix the failing test in pkg/store and keep the public API unchanged."}`)
	line := "\tif err := s.db.QueryRowContext(ctx, \"SELECT id, name FROM users WHERE id = ?\", id).Scan(&u.ID, &u.Name); err != nil { // héllo ✓ \\n path C:\\\\tmp\n"
	i := 0
	reserve := 120 + nTools*560
	for b.Len() < target-reserve {
		args := fmt.Sprintf(`{"path":"pkg/store/file_%d.go","start_line":%d,"end_line":%d}`, i, i*10, i*10+200)
		fmt.Fprintf(&b, `,{"role":"assistant","content":null,"tool_calls":[{"id":"call_%d","type":"function","function":{"name":"read_file","arguments":%s}}]}`, i, mustJSON(args))
		remaining := target - reserve - b.Len()
		n := 4096
		if remaining < n+256 {
			n = remaining - 256
		}
		if n < 64 {
			n = 64
		}
		content := strings.Repeat(line, n/len(line)+1)[:n]
		fmt.Fprintf(&b, `,{"role":"tool","tool_call_id":"call_%d","content":%s}`, i, mustJSON(content))
		i++
	}
	b.WriteString(`],"tools":[`)
	for t := 0; t < nTools; t++ {
		if t > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"type":"function","function":{"name":"tool_%02d","description":"Performs operation %d on the repository. Returns structured output.","parameters":{"type":"object","properties":{"path":{"type":"string","description":"Repository-relative path"},"options":{"type":"object","properties":{"recursive":{"type":"boolean"},"depth":{"type":"integer","minimum":0,"maximum":32},"mode":{"type":"string","enum":["fast","full","dry"]}},"additionalProperties":false},"lines":{"type":"array","items":{"type":"integer"}}},"required":["path"],"additionalProperties":false}}}`, t, t)
	}
	b.WriteString(`]}`)
	return []byte(b.String())
}

func mustJSON(s string) string {
	out, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(out)
}
