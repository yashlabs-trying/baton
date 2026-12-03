package gateway

import (
	"net/http"
	"strconv"

	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
	"github.com/yashlabs-opensource/baton/internal/toolselect"
)

// applyToolCatalog runs the explicitly authorized large-catalog policy.
//
// The model-facing subset is a pure function of the first user message and
// the authorized catalog, so it is identical on every turn of an episode
// (sticky) without session state. When the history shows a call to an
// authorized tool that the subset hides, the full catalog is sent instead
// (research restore semantics: next turn, no extra inference, no replay).
// ir.OriginalTools always keeps the full authorized catalog for validation.
func (g *Gateway) applyToolCatalog(w http.ResponseWriter, ir *protocol.Request, tenant string) {
	tc := g.cfg.ToolCatalog
	opt := toolselect.Options{MinTools: tc.MinTools, K: tc.K, Core: tc.Core}
	h := w.Header()
	var d toolselect.Decision
	if len(ir.Tools) < tc.MinTools {
		d.Reason = toolselect.ReasonBelowMinimum
	} else if ir.ToolChoice != nil && ir.ToolChoice.Mode != protocol.ToolChoiceAuto && ir.ToolChoice.Mode != "" {
		// Research qualified tool_choice=auto only. A named or forced choice
		// could require a tool the shortlist hides, so keep the full catalog.
		d.Reason = "tool_choice_not_auto"
	} else if cat, reason, _ := g.toolIndex.Get(tenant, ir.Tools); reason != "" {
		d.Reason = reason
	} else {
		d = cat.Plan(ir, opt)
	}
	switch {
	case d.Restored:
		h.Set("X-Baton-Tool-Catalog", toolselect.PolicyVersion)
		h.Set("X-Baton-Tool-Catalog-Restored", "true")
		g.metrics.Inc("baton_tool_catalog_restored_total", telemetry.Labels{"tenant": tenant})
	case d.Applied:
		original := ir.Tools
		ir.OriginalTools = original
		ir.Tools = d.Selected
		// The model-facing tools changed, so the original body bytes can no
		// longer be forwarded verbatim.
		ir.RawBody = nil
		h.Set("X-Baton-Tool-Catalog", toolselect.PolicyVersion)
		h.Set("X-Baton-Tool-Catalog-Selected", strconv.Itoa(len(d.Selected)))
		h.Set("X-Baton-Tool-Catalog-Original", strconv.Itoa(len(original)))
		g.metrics.Inc("baton_tool_catalog_applied_total", telemetry.Labels{"tenant": tenant})
	default:
		g.metrics.Inc("baton_tool_catalog_abstained_total", telemetry.Labels{"tenant": tenant, "reason": d.Reason})
	}
}
