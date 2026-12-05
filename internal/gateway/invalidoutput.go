package gateway

import (
	"net/http"
	"strconv"

	"github.com/yashlabs-opensource/baton/internal/reliability"
	"github.com/yashlabs-opensource/baton/internal/security"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

// statusInvalidModelOutput is returned when the model's output fails
// validation and the policy is reject (or regenerate, once exhausted). The
// request was valid and the upstream answered; the model's output was not
// usable, so a 5xx "bad gateway" would misattribute the failure.
const statusInvalidModelOutput = http.StatusUnprocessableEntity

// deliverableCodes are model mistakes inside a tool call that an agent can
// see and correct on its next turn, exactly as it would when talking to the
// backend directly. Contract violations (tool_choice, parallel_tool_calls),
// size limits and unparseable raw-path output are never delivered.
var deliverableCodes = map[string]bool{
	"unknown_tool":           true,
	"schema_invalid":         true,
	"invalid_arguments_json": true,
	"missing_arguments":      true,
	"invalid_tool_call":      true,
	"truncated_tool_call":    true,
	// Argument JSON the backend's parser passed through unparsed.
	"unexpected_token": true,
	"unexpected_end":   true,
	"invalid_json":     true,
}

func (g *Gateway) invalidOutputPolicy() string {
	return g.cfg.Reliability.EffectiveInvalidOutput()
}

// deliverableInvalid returns the calls to deliver unchanged when the policy is
// deliver and every failure is a deliverable model mistake. Valid calls keep
// their validated (possibly repaired) arguments; invalid calls are returned
// exactly as the model produced them. A call that names a tool the credential
// may not use is never delivered: delivering a call never authorizes it.
func (g *Gateway) deliverableInvalid(cc *chatContext, cands []reliability.Candidate, o reliability.Outcome) ([]reliability.CallResult, bool) {
	if o.AllValid || g.invalidOutputPolicy() != "deliver" {
		return nil, false
	}
	if len(cands) == 0 || len(o.Calls) != len(cands) {
		return nil, false // failure did not come from per-call validation
	}
	if o.Code != "" && !deliverableCodes[o.Code] {
		return nil, false
	}
	out := make([]reliability.CallResult, len(o.Calls))
	invalid := 0
	for i, c := range o.Calls {
		if c.Valid {
			out[i] = c
			continue
		}
		invalid++
		cand := cands[i]
		if !deliverableCodes[c.Code] || cand.Name == "" || cand.Source == "raw" {
			// Raw-path calls were parsed by Baton from generated text; a
			// malformed one has no backend-produced form to return.
			return nil, false
		}
		if security.CheckToolAllowlist(cc.identity, g.cfg.Security.ToolAllowlist, []string{cand.Name}) != nil {
			return nil, false
		}
		out[i] = reliability.CallResult{Index: cand.Index, ID: cand.ID, Name: cand.Name, Arguments: cand.Arguments,
			Valid: false, Code: c.Code, SemanticUnverified: true}
	}
	if invalid == 0 {
		return nil, false
	}
	return out, true
}

// noteInvalidOutput records an invalid model output and what Baton did with
// it (delivered or rejected): a metric, a content-free log record, and, when
// response headers are still open, diagnostic headers. It never records
// argument values.
func (g *Gateway) noteInvalidOutput(w http.ResponseWriter, cc *chatContext, o reliability.Outcome, action string, headersOpen bool) {
	code := safeCode(o.Code)
	invalid, name := 0, ""
	for _, c := range o.Calls {
		if !c.Valid {
			invalid++
			if name == "" {
				name = headerSafeName(c.Name)
				if code == "" {
					code = safeCode(c.Code)
				}
			}
		}
	}
	if code == "" {
		code = "invalid_tool_call"
	}
	g.metrics.Inc("baton_invalid_output_total", telemetry.Labels{"action": action, "code": code})
	if cc.log != nil {
		cc.log.Warn("model_output_invalid", "request_id", cc.reqID, "policy", g.invalidOutputPolicy(), "action", action,
			"code", code, "calls", len(o.Calls), "invalid_calls", invalid, "tool", name)
	}
	if !headersOpen {
		return
	}
	h := w.Header()
	h.Set("X-Baton-Invalid-Output", action)
	h.Set("X-Baton-Error-Category", "model_tool_call")
	h.Set("X-Baton-Error-Code", code)
	h.Set("X-Baton-Tool-Call-Executed", "false")
	h.Set("X-Baton-Invalid-Calls", strconv.Itoa(invalid))
	if name != "" {
		h.Set("X-Baton-Tool-Name", name)
	}
}

// headerSafeName returns a tool name usable in a header or log field. Model
// invented names can contain anything; those are replaced, not echoed.
func headerSafeName(n string) string {
	if n == "" || len(n) > 64 {
		return "invalid_name"
	}
	for i := 0; i < len(n); i++ {
		if !nameByte(n[i]) {
			return "invalid_name"
		}
	}
	return n
}

func nameByte(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		return true
	}
	return c == '_' || c == '-' || c == '.'
}
