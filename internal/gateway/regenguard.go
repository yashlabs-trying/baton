package gateway

import (
	"crypto/sha256"
	"encoding/json"

	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/reliability"
)

// regenGuard stops regenerations that cannot be expected to change the
// outcome, so a failing request does not spend further physical inference
// calls (Phase 13.5, reliability.regeneration.suppress_ineffective):
//
//   - repeated_identical_failure: this attempt produced exactly the same
//     invalid calls (names and argument bytes, in order) as an earlier
//     attempt of the same request; the model is reproducing one output.
//   - deterministic_repeat: the regenerated request would be identical to a
//     request already sent, sampling is greedy or seeded, AND the operator
//     attested a batch-invariant runtime (regeneration.deterministic_runtime).
//     Phase 13.7 correction: temperature 0 / top_k 1 / seed alone do not make
//     a dynamically batched server reproducible (vLLM and SGLang document
//     batch-size-dependent numerics and ship opt-in batch-invariant modes),
//     so on an unattested runtime one identical regeneration is allowed and
//     repeated_identical_failure stops the next.
//
// State is per request: at most a few 32-byte fingerprints. Nothing is
// computed until a regeneration is about to happen.
type regenGuard struct {
	enabled bool
	// deterministic: the runtime is attested batch-invariant.
	deterministic bool
	failures      map[[32]byte]bool
	requests      map[[32]byte]bool
}

func newRegenGuard(enabled, deterministicRuntime bool) *regenGuard {
	return &regenGuard{enabled: enabled, deterministic: deterministicRuntime}
}

func failureFingerprint(o reliability.Outcome) [32]byte {
	h := sha256.New()
	h.Write([]byte(o.Code))
	for _, c := range o.Calls {
		h.Write([]byte{0})
		h.Write([]byte(c.Name))
		h.Write([]byte{0})
		h.Write(c.Arguments)
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func requestFingerprint(ir *protocol.Request) [32]byte {
	h := sha256.New()
	b, _ := json.Marshal(ir)
	h.Write(b)
	h.Write([]byte{0})
	h.Write(ir.RawBody)
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func deterministicSampling(s protocol.Sampling) bool {
	return (s.Temperature != nil && *s.Temperature == 0) || (s.TopK != nil && *s.TopK == 1) || s.Seed != nil
}

// check is called after attempt `sent` failed with `outcome`, before `next`
// would be sent. It returns "" to allow the regeneration or the reason to
// suppress it.
func (r *regenGuard) check(sent *protocol.Request, outcome reliability.Outcome, next *protocol.Request) string {
	if !r.enabled {
		return ""
	}
	if r.failures == nil {
		r.failures, r.requests = map[[32]byte]bool{}, map[[32]byte]bool{}
	}
	r.requests[requestFingerprint(sent)] = true
	ff := failureFingerprint(outcome)
	if r.failures[ff] {
		return "repeated_identical_failure"
	}
	r.failures[ff] = true
	if r.deterministic && deterministicSampling(next.Sampling) && r.requests[requestFingerprint(next)] {
		return "deterministic_repeat"
	}
	return ""
}
