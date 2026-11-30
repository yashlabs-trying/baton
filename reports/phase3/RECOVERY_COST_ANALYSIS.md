# Phase 3 — Recovery Cost Analysis

Date: 2026-11-29. Controlled runs: 7B AWQ, seed 123, T=0, 50 tasks.

## 1. Cost decomposition

| Condition | Success | Turns | Recovery | Wall s | GPU-s/success |
|---|---:|---:|---:|---:|---:|
| A native | 40/50 | 130 | 0 | 86.2 | 2.16 |
| B direct raw, no recovery | 40/50 | 130 | 0 | 85.8 | 2.14 |
| E raw, no recovery | 40/50 | 130 | 0 | 85.4 | 2.14 |
| B + R4 | 48/50 | 147 | 10 | 107.8 | 2.25 |
| E + R4 | 47/50 | 147 | 10 | 106.2 | 2.26 |

- Recovery adds **17 turns** and **~21 GPU-seconds**.
- Marginal cost: ~2.6–3.0 GPU-s per recovered task.
- Unsuccessful recovery: E has 1 R5 and 2 semantic failures; those turns are cost without
  task success.
- Initial failed generation is not separately observable in tokens on the raw path;
  vLLM completions did not return usage. This is **unavailable**, not estimated.
- Prefill/decode split and cached-token reuse are unavailable; only service elapsed time
  is measured.

## 2. Necessary vs avoidable

The extra turns are productive agent turns after a valid recovery, not gateway retry
storms. There is no evidence of redundant gateway regeneration within a response (one
attempt max, pre-delivery). The avoidable portion is the failed initial turn caused by a
model formatting error.

## 3. Cheaper interventions evaluated/not evaluated

| Candidate | Status |
|---|---|
| Native structured generation | Not tested on this model/endpoint; BLOCKED |
| Restricted single-quote repair | Offline parse 10/10; not implemented (semantics/authorization) |
| Shorter defect-specific instruction | Prototyped, not live-validated; reverted |
| Prefix-preserving recovery | Prefix analysis shows normal turns preserve prefix; recovery appends at the end, invalidating only the suffix. Native backend cache behavior not measured. |
| Execution-mode selection | Static profile can choose raw; no automatic runtime selector justified yet |

## 4. Conclusion

Recovery is a real but paid improvement: +7 tasks for +5–6% GPU-s/success on this suite.
The 1.85 target is not met and cannot be reached by gateway CPU micro-optimization. A
cheaper prevention/repair must be validated on sealed tasks before adoption.
