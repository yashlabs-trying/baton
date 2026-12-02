package affinity

import "time"

// Evidence is how much Baton actually knows about a session's prefix being
// reusable on the replica that served its previous turn. Levels are ordered;
// estimates are never reported as observations.
type Evidence uint8

const (
	// EvidenceUnknown: no usable state (new session, changed prefix, the
	// replica restarted, or the knowledge is older than the warm horizon).
	EvidenceUnknown Evidence = iota
	// EvidencePlacement: the previous turn ran on this replica in its
	// current epoch. Residency is assumed, not observed.
	EvidencePlacement
	// EvidenceObserved: additionally, the backend reported cached prompt
	// tokens for the previous turn (reuse actually happened then).
	EvidenceObserved
	// EvidenceTelemetry: additionally, fresh backend telemetry shows the
	// replica in the same epoch with KV-cache utilisation below the
	// pressure threshold since then. Still aggregate, not per-prefix.
	EvidenceTelemetry
)

func (e Evidence) String() string {
	switch e {
	case EvidencePlacement:
		return "placement"
	case EvidenceObserved:
		return "observed"
	case EvidenceTelemetry:
		return "telemetry"
	}
	return "unknown"
}

// CacheView is what the replica pool can say about a replica right now.
type CacheView struct {
	Epoch          uint32
	TelemetryFresh bool
	KVUsage        float64 // 0..1, or <0 when unknown
}

// Confidence weights per level and the pressure rule. They are deliberately
// coarse, documented constants rather than learned values: every one of them
// is a hypothesis for live qualification (report 20).
const (
	confPlacement = 0.50
	confObserved  = 0.85
	confTelemetry = 0.95
	confEvicted   = 0.25
	kvPressure    = 0.95 // KV utilisation at or above this halves confidence
	kvCalm        = 0.85 // below this, fresh telemetry supports residency
)

// Reuse is the outcome of AssessReuse.
type Reuse struct {
	Level      Evidence
	Confidence float64
	// Tokens is the reusable prompt tokens credited to routing (see the
	// note in AssessReuse); Confidence is reported, not routed on.
	Tokens int64
}

// AssessReuse estimates how many prompt tokens of this request the session's
// previous replica can serve from cache. prefixStable must already include
// "tools and leading system text unchanged and the conversation only grew".
// horizon bounds how long placement knowledge stays useful; confidence
// decays linearly to zero over it.
func AssessReuse(e Entry, known, prefixStable bool, now time.Time, horizon time.Duration, view CacheView) Reuse {
	if !known || !prefixStable || e.LastReplica < 0 || e.ObservedPromptTokens <= 0 || e.LastCompletedAt == 0 {
		return Reuse{}
	}
	if view.Epoch != e.ReplicaEpoch {
		return Reuse{} // the replica restarted since: its cache is gone
	}
	age := now.Sub(time.Unix(0, e.LastCompletedAt))
	if horizon <= 0 {
		horizon = 10 * time.Minute
	}
	if age >= horizon {
		return Reuse{}
	}
	level, conf := EvidencePlacement, confPlacement
	if e.CacheObserved && e.ObservedCachedTokens > 0 {
		level, conf = EvidenceObserved, confObserved
		if view.TelemetryFresh && view.KVUsage >= 0 && view.KVUsage < kvCalm {
			level, conf = EvidenceTelemetry, confTelemetry
		}
	}
	if e.EvictionSuspected && conf > confEvicted {
		conf = confEvicted
	}
	if view.TelemetryFresh && view.KVUsage >= kvPressure {
		conf /= 2
	}
	if age > 0 {
		conf *= 1 - float64(age)/float64(horizon)
	}
	// Routing credit. Evidence invalidates; it does not discount. Scaling
	// warm credit by confidence made sticky placements look expensive and
	// lost caches in every cachesim scenario (Phase 13.5, report 05), so
	// valid evidence credits the whole previous prompt, as Phase 11 did.
	// Confidence is reported, not routed on.
	//
	// A suspected eviction lowers confidence (reported) but not the credit:
	// the turn that observed the eviction recomputed and re-cached the whole
	// prompt on this replica, while every other replica is cold. Reducing
	// the credit lost caches under pressure (cachesim S7).
	return Reuse{Level: level, Confidence: conf, Tokens: int64(e.ObservedPromptTokens)}
}

// ObserveReuse updates eviction suspicion after a turn that was placed for
// reuse: observed cached tokens below half of the expected reuse suggest the
// prefix was evicted (or only partly reused); at least half clears it.
func ObserveReuse(e *Entry, expected int64, cachedTokens int, cacheObserved bool) (evicted bool) {
	if !cacheObserved || expected <= 0 {
		return false
	}
	if int64(cachedTokens)*2 < expected {
		e.EvictionSuspected = true
		return true
	}
	e.EvictionSuspected = false
	return false
}
