package affinity

import (
	"testing"
	"time"
)

func TestAssessReuseLevelsAndInvalidation(t *testing.T) {
	now := time.Unix(10000, 0)
	base := Entry{LastReplica: 1, ObservedPromptTokens: 10000, LastCompletedAt: now.Add(-time.Minute).UnixNano(), ReplicaEpoch: 3}
	view := CacheView{Epoch: 3, KVUsage: -1}
	h := 10 * time.Minute
	if r := AssessReuse(base, true, true, now, h, view); r.Level != EvidencePlacement || r.Tokens != 10000 || r.Confidence >= confObserved {
		t.Fatalf("placement: %+v", r)
	}
	obs := base
	obs.CacheObserved, obs.ObservedCachedTokens = true, 8000
	ro := AssessReuse(obs, true, true, now, h, view)
	if ro.Level != EvidenceObserved {
		t.Fatalf("observed: %+v", ro)
	}
	rt := AssessReuse(obs, true, true, now, h, CacheView{Epoch: 3, TelemetryFresh: true, KVUsage: 0.4})
	if rt.Level != EvidenceTelemetry || rt.Confidence <= ro.Confidence {
		t.Fatalf("telemetry: %+v vs %+v", rt, ro)
	}
	rp := AssessReuse(obs, true, true, now, h, CacheView{Epoch: 3, TelemetryFresh: true, KVUsage: 0.97})
	if rp.Confidence >= ro.Confidence {
		t.Fatalf("KV pressure must lower confidence: %+v", rp)
	}
	ev := obs
	ev.EvictionSuspected = true
	if r := AssessReuse(ev, true, true, now, h, view); r.Confidence > confEvicted || r.Tokens != 10000 {
		t.Fatalf("eviction suspicion not applied: %+v", r)
	}
	for name, c := range map[string]struct {
		e      Entry
		stable bool
		v      CacheView
	}{
		"restart epoch":  {obs, true, CacheView{Epoch: 4}},
		"prefix changed": {obs, false, view},
		"too old":        {func() Entry { e := obs; e.LastCompletedAt = now.Add(-h).UnixNano(); return e }(), true, view},
		"no observation": {Entry{LastReplica: 1}, true, view},
	} {
		if r := AssessReuse(c.e, true, c.stable, now, h, c.v); r.Level != EvidenceUnknown || r.Tokens != 0 {
			t.Errorf("%s: want unknown, got %+v", name, r)
		}
	}
	// Linear decay with age.
	young := AssessReuse(obs, true, true, now, h, view)
	old := obs
	old.LastCompletedAt = now.Add(-8 * time.Minute).UnixNano()
	if r := AssessReuse(old, true, true, now, h, view); r.Confidence >= young.Confidence || r.Tokens != young.Tokens {
		t.Fatalf("no decay: %+v vs %+v", r, young)
	}
}

func TestObserveReuse(t *testing.T) {
	e := Entry{}
	if !ObserveReuse(&e, 10000, 1000, true) || !e.EvictionSuspected {
		t.Fatal("low cached tokens must suspect eviction")
	}
	if ObserveReuse(&e, 10000, 9000, true) || e.EvictionSuspected {
		t.Fatal("confirming turn must clear suspicion")
	}
	if ObserveReuse(&e, 10000, 0, false) {
		t.Fatal("unreported cache usage is not evidence")
	}
}
