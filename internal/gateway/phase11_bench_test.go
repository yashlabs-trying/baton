package gateway

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/controlplane"
)

// agentLongBody is a realistic later-turn agent request: the Phase 9 system
// prompt and three tools, then 40 history messages (~80 KB) of assistant
// steps and tool observations.
func agentLongBody(b *testing.B) []byte {
	raw := phase9Body(b, false)
	var hist strings.Builder
	for i := 0; i < 20; i++ {
		fmt.Fprintf(&hist, `,{"role":"assistant","content":"Step %d: reading the next file to continue."},{"role":"user","content":%q}`,
			i, strings.Repeat(fmt.Sprintf("line %d of observation output\n", i), 70))
	}
	idx := bytes.Index(raw, []byte(`}],"max_tokens"`))
	if idx < 0 {
		b.Fatal("fixture shape changed")
	}
	out := append([]byte(nil), raw[:idx+1]...)
	out = append(out, hist.String()...)
	out = append(out, raw[idx+1:]...)
	return out
}

func BenchmarkP11_AgentLong_ContextOff(b *testing.B) {
	runBench(b, benchMASIGateway(b, nil), agentLongBody(b))
}

func BenchmarkP11_AgentLong_ContextObserve(b *testing.B) {
	h := benchMASIGateway(b, func(c *controlplane.Config) { c.Context.Mode = "observe" })
	runBench(b, h, agentLongBody(b))
}
