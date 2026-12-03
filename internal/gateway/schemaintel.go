package gateway

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/reliability"
	"github.com/yashlabs-opensource/baton/internal/schemaintel"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

// rawBodyForwarder is implemented by backends that forward an OpenAI Chat
// request's original bytes unchanged.
type rawBodyForwarder interface {
	ForwardsRawBody(req *protocol.Request) bool
}

// loadSchemaProfile resolves the configured MASI profile at startup. It
// returns nil when MASI is off, and an error when the served model profile is
// not the one the MASI profile was evidenced on.
func loadSchemaProfile(cfg *controlplane.Config, mp *model.Profile) (*schemaintel.Profile, error) {
	if m := cfg.SchemaIntelligence.Mode; m != schemaintel.ModeExperimental && m != schemaintel.ModeRecover {
		return nil, nil
	}
	p, ok := schemaintel.Lookup(cfg.SchemaIntelligence.Profile)
	if !ok {
		return nil, fmt.Errorf("schema_intelligence: unknown profile %q", cfg.SchemaIntelligence.Profile)
	}
	if mp == nil || mp.ID != p.Runtime.ModelProfileID {
		return nil, fmt.Errorf("schema_intelligence: profile %s requires model profile %s", p.ID, p.Runtime.ModelProfileID)
	}
	if mp.ChatTemplateSHA != p.Runtime.ChatTemplateSHA256 {
		return nil, fmt.Errorf("schema_intelligence: profile %s requires chat template %s, model profile pins %q", p.ID, p.Runtime.ChatTemplateSHA256, mp.ChatTemplateSHA)
	}
	return &p, nil
}

// applySchemaIntelligence rewrites only the model-facing request bytes. The
// IR's tools (the authoritative contract) are untouched, and the compiled
// tool set is retained on the context so validation uses exactly the
// contract that the completeness gate inspected.
func (g *Gateway) applySchemaIntelligence(w http.ResponseWriter, cc *chatContext, a *protocolAdapter) {
	start := time.Now()
	ir := cc.ir
	d := schemaintel.Decision{ProfileID: g.masi.ID}
	fwd, ok := cc.backend.(rawBodyForwarder)
	switch {
	case a != g.adapters.openai || len(ir.RawBody) == 0 || !ok || !fwd.ForwardsRawBody(ir) || cc.backend.Name() != g.masi.Runtime.Backend:
		d.Reason = schemaintel.ReasonNotPassthrough
	case len(ir.Tools) == 0:
		d.Reason = schemaintel.ReasonNoTools
	default:
		ts, err := g.buildToolSet(cc)
		if err != nil {
			// Leave the error to the normal handler path, which reports it.
			d.Reason = schemaintel.ReasonValidationIncomplete
			break
		}
		cc.toolSet = ts
		body, dec := schemaintel.Apply(g.masi, ir.RawBody, ts.ByName)
		d = dec
		if d.Applied {
			ir.RawBody = body
		}
	}
	outcome := "abstained"
	switch {
	case d.Applied:
		outcome = "applied"
	case d.Reason == schemaintel.ReasonNoApplicableLocation:
		outcome = "no_change"
	}
	g.metrics.Inc("baton_schema_intelligence_total", telemetry.Labels{"profile": d.ProfileID, "outcome": outcome, "reason": d.Reason})
	g.metrics.Observe("baton_schema_intelligence_us", float64(time.Since(start).Microseconds()), telemetry.Labels{"outcome": outcome})
	cc.span.SetAttr("masi_profile", d.ProfileID)
	cc.span.SetAttr("masi_outcome", outcome)
	if d.Reason != "" {
		cc.span.SetAttr("masi_reason", d.Reason)
	}
	if d.Applied {
		cc.span.SetAttr("masi_tools_transformed", d.ToolsTransformed)
		cc.span.SetAttr("masi_bytes_removed", d.BytesRemoved)
	}
	w.Header().Set("X-Baton-Schema-Profile", d.ProfileID)
	w.Header().Set("X-Baton-Schema-Outcome", outcome)
	if d.Reason != "" && outcome == "abstained" {
		w.Header().Set("X-Baton-Schema-Abstain", d.Reason)
	}
	if d.Applied {
		w.Header().Set("X-Baton-Schema-Tools-Transformed", strconv.Itoa(d.ToolsTransformed))
	}
}

// toolSetFor returns the compiled authoritative contract for this request.
func (g *Gateway) toolSetFor(cc *chatContext) (*reliability.ToolSet, error) {
	if cc.toolSet != nil {
		return cc.toolSet, nil
	}
	return g.buildToolSet(cc)
}
