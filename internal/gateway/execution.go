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
	seq       uint64
	// Phase 13.5 cache evidence: the replica the evidence refers to and the
	// full reusable prefix (previous prompt tokens) a warm placement expects.
	evidence    affinity.Evidence
	evidenceRep int
	reusable    int64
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
	x.seq = g.seq.Add(1)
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
	est, src := affinity.EstimateInputTokens(x.shape.InputBytes, e, known)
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
		prefixStable := known && e.Turns > 0 && e.LastPrefix == x.shape.PrefixHash && e.LastPrefixTool == x.shape.ToolsHash && x.shape.InputBytes >= int(e.LastInputBytes)
		if known && prefixStable {
			pref = int(e.LastReplica)
		}
		out := int64(reserve)
		if out == 0 {
			out = 512 // unbounded output: reserve a nominal decode share
		}
		cost := int64(est) + out
		// Warm cost: only the input added since the session's last
		// backend-observed turn is new work where that prefix is cached.
		// A changed tool catalog or leading system/developer message breaks
		// the reusable prefix; do not claim a warm placement for it.
		var warm int64
		x.evidenceRep = -1
		if known && e.LastReplica >= 0 {
			v := pool.CacheView(int(e.LastReplica))
			reuse := affinity.AssessReuse(e, known, prefixStable, g.now(), g.cfg.Backend.Routing.WarmHorizon,
				affinity.CacheView{Epoch: v.Epoch, TelemetryFresh: v.TelemetryFresh, KVUsage: v.KVUsage})
			x.evidence = reuse.Level
			if reuse.Level > affinity.EvidenceUnknown {
				x.evidenceRep, x.reusable = int(e.LastReplica), int64(e.ObservedPromptTokens)
			}
			if pool.Policy() == backend.PolicyCompletion {
				// Warmth is credited only with evidence in the replica's
				// current epoch, discounted by confidence.
				pref = -1
				if reuse.Level > affinity.EvidenceUnknown {
					pref = int(e.LastReplica)
					warm = cost - reuse.Tokens
					if warm < out {
						warm = out
					}
				}
			}
		}
		if pool.Policy() != backend.PolicyCompletion && prefixStable && e.ObservedPromptTokens > 0 && pref >= 0 {
			if d := int64(est) - int64(e.ObservedPromptTokens); d > 0 {
				warm = d + out
			} else {
				warm = out
			}
		}
		w.Header().Set("X-Baton-Cache-Evidence", x.evidence.String())
		g.metrics.Inc("baton_cache_evidence_total", telemetry.Labels{"level": x.evidence.String()})
		hint, placed := pool.Place(backend.RouteHint{Key: x.key.Route64(), Cost: cost, WarmCost: warm, Preferred: pref, Pinned: -1})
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
	var epoch uint32
	if pool, ok := cc.backend.(*backend.Pool); ok && routed {
		epoch = pool.Epoch(replica)
	}
	now := g.now().UnixNano()
	evicted := false
	g.sessions.Update(x.key, func(e *affinity.Entry) {
		if x.seq <= e.LastCompletedSeq {
			return
		}
		e.LastCompletedSeq = x.seq
		backendUsage := u != nil && u.Source == "backend" && u.PromptTokens > 0
		if backendUsage && routed && replica == x.evidenceRep && x.reusable > 0 {
			evicted = affinity.ObserveReuse(e, x.reusable, u.CachedTokens, u.CacheObserved)
		} else if routed && replica != int(e.LastReplica) {
			e.EvictionSuspected = false // new replica: earlier suspicion is moot
		}
		if backendUsage {
			affinity.Observe(e, bytes, u.PromptTokens, u.CachedTokens, u.CacheObserved)
		}
		if routed {
			e.LastReplica = int16(replica)
			e.ReplicaEpoch = epoch
			e.LastCompletedAt = now
		}
	})
	if evicted {
		g.metrics.Inc("baton_cache_eviction_suspected_total", telemetry.Labels{"replica": x.route.Name})
	}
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
