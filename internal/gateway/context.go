package gateway

import (
	"net/http"
	"strconv"

	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

// requestInputBytes is a conservative byte count of everything that reaches the
// model: message text, tool calls/results, and tool definitions. It is used only
// for observation; it is not a token count.
func requestInputBytes(ir *protocol.Request) int {
	n := 0
	for _, m := range ir.Messages {
		n += len(m.Role)
		for _, c := range m.Content {
			n += len(c.Text)
			if c.Refusal != "" {
				n += len(c.Refusal)
			}
		}
		n += len(m.ToolCallID)
		for _, tc := range m.ToolCalls {
			n += len(tc.Name) + len(tc.Arguments)
		}
	}
	for _, t := range ir.Tools {
		n += len(t.Name) + len(t.Description) + len(t.Parameters)
	}
	return n
}

// observeContext emits a context-pressure signal when configured. A lower bound
// is derived with a deliberately conservative 16 bytes/token ceiling; it is an
// estimate and never causes rejection. Early rejection needs an authoritative
// tokenizer and is intentionally absent.
func (g *Gateway) observeContext(w http.ResponseWriter, ir *protocol.Request) {
	if g.cfg.Context.Mode != "observe" || g.profile == nil || g.profile.ContextLimit <= 0 {
		return
	}
	bytes := requestInputBytes(ir)
	lower := (bytes + 15) / 16
	reserve := 0
	if ir.Sampling.MaxTokens != nil && *ir.Sampling.MaxTokens > 0 {
		reserve = *ir.Sampling.MaxTokens
	}
	need := lower + reserve
	pressure := float64(need) / float64(g.profile.ContextLimit)
	w.Header().Set("X-Baton-Context-Low", strconv.Itoa(lower))
	w.Header().Set("X-Baton-Context-Need", strconv.Itoa(need))
	w.Header().Set("X-Baton-Context-Limit", strconv.Itoa(g.profile.ContextLimit))
	w.Header().Set("X-Baton-Context-Pressure", strconv.FormatFloat(pressure, 'f', 3, 64))
	g.metrics.Observe("baton_context_pressure", pressure, telemetry.Labels{"model": g.profile.ID})
}
