package gateway

import (
	"net/http"
	"strconv"

	"github.com/yashlabs-opensource/baton/internal/affinity"
	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

// execInfo is the per-request Phase 11 state: the request shape, the session
// or prefix-group key, and the replica placement. It is zero (inactive) when
// neither context observation nor a replica pool is configured, so the
// transparent path does no extra work.
type execInfo struct {
	active    bool
	key       affinity.Key
	keySource string
	shape     affinity.Shape
	routed    bool
	route     backend.RouteResult
}

// Estimate sources. Every token figure Baton reports carries one of these;
// none is a tokenizer result.
const (
	// Anchored to the backend's own prompt_tokens for this session's previous
	// turn, plus the byte delta at the session's learned marginal rate.
	estSessionCalibrated = "session_calibrated"
	// Anchored to the backend's count, with the delta at the default rate
	// (marginal rate not yet learned).
	estSessionAnchored = "session_anchored"
	// No backend observation yet: 4 bytes/token rule of thumb.
	estByteHeuristic = "byte_heuristic"
)

const defaultBytesPerTokenX100 = 400

// estimateInputTokens returns an input-token estimate and its source. Prompt
// tokens are affine in content bytes: a fixed chat-template and tool-rendering
// overhead plus a marginal rate. The estimate therefore anchors on the last
// backend-reported count for the session and adds only the byte delta, at the
// session's learned marginal rate when known.
func estimateInputTokens(bytes int, e affinity.Entry, known bool) (int, string) {
	if !known || e.ObservedPromptTokens <= 0 {
		return (bytes*100 + defaultBytesPerTokenX100 - 1) / defaultBytesPerTokenX100, estByteHeuristic
	}
	rate, src := int64(defaultBytesPerTokenX100), estSessionAnchored
	if e.BytesPerTokenX100 > 0 {
		rate, src = int64(e.BytesPerTokenX100), estSessionCalibrated
	}
	t := int64(e.ObservedPromptTokens) + (int64(bytes)-int64(e.ObservedInputBytes))*100/rate
	if t < 0 {
		t = 0
	}
	return int(t), src
}

// observeExecution computes the request shape once, resolves the session or
// prefix-group key, emits advisory context signals (observe mode) and pins a
// replica (pool backends). It never changes the request.
func (g *Gateway) observeExecution(w http.ResponseWriter, cc *chatContext, sessionID string, inferred bool) {
	pool, _ := cc.backend.(*backend.Pool)
	observe := g.cfg.Context.Mode == "observe" && g.profile != nil
	if g.sessions == nil || (!observe && pool == nil) {
		return
	}
	ir := cc.ir
	x := &cc.exec
	x.active = true
	x.shape = affinity.ShapeOf(ir)
	switch {
	case sessionID != "" && !inferred:
		x.key, x.keySource = affinity.SessionKey(sessionID), "session"
	case sessionID != "":
		x.key, x.keySource = affinity.SessionKey(sessionID), "inferred_session"
	default:
		x.key, x.keySource = affinity.PrefixGroupKey(cc.identity.Tenant, ir.Model, x.shape, ir), "prefix_group"
	}
	e, known := g.sessions.Get(x.key)
	est, src := estimateInputTokens(x.shape.InputBytes, e, known)
	reserve := 0
	if ir.Sampling.MaxTokens != nil && *ir.Sampling.MaxTokens > 0 {
		reserve = *ir.Sampling.MaxTokens
	}

	if observe {
		h := w.Header()
		h.Set("X-Baton-Context-Estimate", strconv.Itoa(est))
		h.Set("X-Baton-Context-Estimate-Source", src)
		if lim := g.profile.ContextLimit; lim > 0 {
			h.Set("X-Baton-Context-Remaining", strconv.Itoa(lim-est-reserve))
		}
		h.Set("X-Baton-Session-Key-Source", x.keySource)
		if x.shape.InputBytes > 0 {
			h.Set("X-Baton-Context-Tool-Share", strconv.FormatFloat(float64(x.shape.ToolBytes)/float64(x.shape.InputBytes), 'f', 3, 64))
		}
		stable := "unknown"
		if known && e.Turns > 0 {
			stable = "true"
			change := ""
			switch {
			case e.LastPrefixTool != x.shape.ToolsHash:
				change = "tools"
			case e.LastPrefix != x.shape.PrefixHash:
				// The prefix hash covers tools and leading system messages;
				// tools are unchanged, so the system/developer text moved.
				change = "system"
			}
			if change != "" {
				stable = "false"
				h.Set("X-Baton-Prefix-Change", change)
				g.metrics.Inc("baton_prefix_changes_total", telemetry.Labels{"part": change})
			}
			h.Set("X-Baton-Context-Growth-Bytes", strconv.Itoa(x.shape.InputBytes-int(e.LastInputBytes)))
			if e.CacheObserved && e.ObservedPromptTokens > 0 {
				h.Set("X-Baton-Cache-Last-Observed", strconv.Itoa(int(e.ObservedCachedTokens))+"/"+strconv.Itoa(int(e.ObservedPromptTokens)))
			}
		}
		h.Set("X-Baton-Prefix-Stable", stable)
	}

	if pool != nil {
		pref := -1
		if known {
			pref = int(e.LastReplica)
		}
		cost := int64(est + reserve)
		if reserve == 0 {
			cost += 512 // unbounded output: reserve a nominal decode share
		}
		hint, placed := pool.Place(backend.RouteHint{Key: x.key.Route64(), Cost: cost, Preferred: pref, Pinned: -1})
		x.route = placed
		x.routed = true
		cc.ctx = backend.WithRoute(cc.ctx, hint, &x.route)
		w.Header().Set("X-Baton-Replica", placed.Name)
		w.Header().Set("X-Baton-Route", placed.Reason)
		g.metrics.Inc("baton_route_decisions_total", telemetry.Labels{"replica": placed.Name, "reason": placed.Reason})
	}

	shape := x.shape
	g.sessions.Update(x.key, func(e *affinity.Entry) {
		e.Turns++
		e.LastInputBytes = clamp32(shape.InputBytes)
		e.LastPrefix = shape.PrefixHash
		e.LastPrefixTool = shape.ToolsHash
	})
	g.metrics.SetGauge("baton_tracked_execution_sessions", float64(g.sessions.Len()), nil)
}

// recordExecution stores what the backend actually reported for this turn
// and where it ran. Only backend-sourced usage calibrates estimates.
func (g *Gateway) recordExecution(cc *chatContext, u *protocol.Usage) {
	x := &cc.exec
	if !x.active || g.sessions == nil {
		return
	}
	bytes := x.shape.InputBytes
	routed, replica := x.routed, x.route.Replica
	g.sessions.Update(x.key, func(e *affinity.Entry) {
		if u != nil && u.Source == "backend" && u.PromptTokens > 0 {
			// Learn the marginal rate from two consecutive observations.
			db := int64(bytes) - int64(e.ObservedInputBytes)
			dt := int64(u.PromptTokens) - int64(e.ObservedPromptTokens)
			if e.ObservedPromptTokens > 0 && db >= 64 && dt > 0 {
				r := db * 100 / dt
				if r < 100 {
					r = 100
				}
				if r > 1600 {
					r = 1600
				}
				e.BytesPerTokenX100 = uint16(r)
			}
			e.ObservedPromptTokens = clamp32(u.PromptTokens)
			e.ObservedInputBytes = clamp32(bytes)
			e.CacheObserved = u.CacheObserved
			e.ObservedCachedTokens = clamp32(u.CachedTokens)
		}
		if routed {
			e.LastReplica = int16(replica)
		}
	})
	if u != nil && u.Source == "backend" && u.CacheObserved && u.PromptTokens > 0 {
		lbl := telemetry.Labels{"replica": x.route.Name}
		g.metrics.Add("baton_backend_cached_prompt_tokens_total", float64(u.CachedTokens), lbl)
		g.metrics.Add("baton_backend_observed_prompt_tokens_total", float64(u.PromptTokens), lbl)
	}
}

func clamp32(n int) int32 {
	if n > 1<<31-1 {
		return 1<<31 - 1
	}
	if n < 0 {
		return 0
	}
	return int32(n)
}
