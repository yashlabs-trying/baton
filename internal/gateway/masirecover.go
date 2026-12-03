package gateway

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/reliability"
	"github.com/yashlabs-opensource/baton/internal/schemaintel"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

// Failure-conditioned MASI recovery (schema_intelligence.mode: recover).
//
// The original request is sent unchanged, so behaviour is byte-identical to
// a transparent gateway unless the model's response shows the failure the
// profile was evidenced on: a free-text string argument that encodes line
// breaks as a literal backslash-n followed by indentation and contains no
// real line break (code serialized with doubled escapes; it breaks when
// written to a file). Only then is the request regenerated once with the
// profile's schema representation. The regenerated response is used only if
// it validates against the original contract and no longer carries the
// signature; otherwise the first response is returned unchanged. The extra
// call is counted in X-Baton-Physical-Attempts.
//
// Offline (Phase 12 / 10.7 recorded runs, deterministic-replay estimate):
// historical 2/16 -> 16/16 (always-on MASI 15/16); fresh 7/16 -> 9/16
// (always-on 8/16); escape-literal partitions 0/16 in every mode at a cost
// of 10 extra calls; Phase 13.6 fresh: signature never present, identical
// to Direct (always-on MASI lost 3 tasks there). Experimental: live
// confirmation is required.

// escapedIndentation reports whether s has no real line break and contains
// a literal backslash-n followed by two spaces or a tab.
func escapedIndentation(s string) bool {
	if len(s) < 8 || strings.IndexByte(s, '\n') >= 0 {
		return false
	}
	for i := 0; i+3 < len(s); i++ {
		if s[i] == '\\' && s[i+1] == 'n' && (s[i+2] == '\t' || (s[i+2] == ' ' && s[i+3] == ' ')) {
			return true
		}
	}
	return false
}

// freeTextProps returns, per tool, the root string properties that carry
// free text: type string without enum, const, pattern or format. Only those
// can carry the signature meaningfully.
func freeTextProps(tools []protocol.Tool) map[string]map[string]bool {
	out := make(map[string]map[string]bool, len(tools))
	for _, t := range tools {
		var root struct {
			Properties map[string]map[string]json.RawMessage `json:"properties"`
		}
		if json.Unmarshal(t.Parameters, &root) != nil {
			continue
		}
		for name, prop := range root.Properties {
			if string(bytes.TrimSpace(prop["type"])) != `"string"` {
				continue
			}
			if _, ok := prop["enum"]; ok {
				continue
			}
			if _, ok := prop["const"]; ok {
				continue
			}
			if _, ok := prop["pattern"]; ok {
				continue
			}
			if _, ok := prop["format"]; ok {
				continue
			}
			if out[t.Name] == nil {
				out[t.Name] = map[string]bool{}
			}
			out[t.Name][name] = true
		}
	}
	return out
}

// escapeSignature returns the first "tool.argument" carrying the signature.
func escapeSignature(cands []reliability.Candidate, free map[string]map[string]bool) string {
	for _, c := range cands {
		props := free[c.Name]
		if len(props) == 0 {
			continue
		}
		var args map[string]json.RawMessage
		if json.Unmarshal(c.Arguments, &args) != nil {
			continue
		}
		for k, raw := range args {
			if !props[k] {
				continue
			}
			var v string
			if json.Unmarshal(raw, &v) == nil && escapedIndentation(v) {
				return c.Name + "." + k
			}
		}
	}
	return ""
}

func nativeCandidates(resp *protocol.Response) []reliability.Candidate {
	cands := make([]reliability.Candidate, 0, len(resp.Message.ToolCalls))
	for i, tc := range resp.Message.ToolCalls {
		cands = append(cands, reliability.Candidate{Index: i, ID: tc.ID, Name: tc.Name, Arguments: tc.Arguments, Source: "native"})
	}
	return cands
}

// masiRecover runs after a schema-valid native response. It returns the
// response and outcome to commit: the regenerated pair when recovery
// succeeded, otherwise the originals.
func (g *Gateway) masiRecover(w http.ResponseWriter, cc *chatContext, ir *protocol.Request, ts *reliability.ToolSet, policy reliability.Policy,
	resp *protocol.Response, cands []reliability.Candidate, outcome reliability.Outcome) (*protocol.Response, reliability.Outcome) {
	if g.masi == nil || g.cfg.SchemaIntelligence.Mode != schemaintel.ModeRecover || len(cands) == 0 {
		return resp, outcome
	}
	free := freeTextProps(ir.Tools)
	where := escapeSignature(cands, free)
	if where == "" {
		return resp, outcome
	}
	result := func(o string) {
		g.metrics.Inc("baton_masi_recovery_total", telemetry.Labels{"profile": g.masi.ID, "outcome": o})
		w.Header().Set("X-Baton-Schema-Profile", g.masi.ID)
		w.Header().Set("X-Baton-Schema-Outcome", o)
		cc.span.SetAttr("masi_recovery", o)
		cc.span.SetAttr("masi_signature", where)
	}
	fwd, ok := cc.backend.(rawBodyForwarder)
	if !ok || len(ir.RawBody) == 0 || !fwd.ForwardsRawBody(ir) || cc.backend.Name() != g.masi.Runtime.Backend || cc.ctx.Err() != nil {
		result("recovery_abstained")
		return resp, outcome
	}
	body, dec := schemaintel.Apply(g.masi, ir.RawBody, ts.ByName)
	if !dec.Applied {
		result("recovery_abstained")
		return resp, outcome
	}
	next := *ir
	next.RawBody = body
	start := time.Now()
	resp2, err := cc.backend.Chat(cc.ctx, &next)
	g.metrics.Observe("baton_upstream_ms", float64(time.Since(start).Microseconds())/1000.0, telemetry.Labels{"path": "masi_recovery"})
	if err != nil || resp2 == nil {
		result("recovery_error_kept_original")
		return resp, outcome
	}
	cands2 := nativeCandidates(resp2)
	if len(cands2) == 0 {
		result("recovery_no_call_kept_original")
		return resp, outcome
	}
	o2 := reliability.Outcome{AllValid: true}
	if choiceErr := checkChoiceInvariants(ir, cands2); choiceErr != nil {
		o2 = reliability.Outcome{AllValid: false, Code: choiceErr.Code}
	} else {
		o2 = reliability.ValidateCalls(cands2, ts, policy)
	}
	if !o2.AllValid || escapeSignature(cands2, free) != "" {
		result("recovery_rejected_kept_original")
		return resp, outcome
	}
	result("recovered")
	return resp2, o2
}
