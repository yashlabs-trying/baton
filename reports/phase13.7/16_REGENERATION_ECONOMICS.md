# 16 Regeneration economics

**Correction, commit `24ce8c2`.** The Phase 13.5 `deterministic_repeat` rule assumed that temperature 0, top_k 1 or a seed means an identical regeneration reproduces the same output. Batched vLLM and SGLang servers do not guarantee this; both document batch-dependent numerics and offer opt-in batch-invariant modes. The rule now also requires `reliability.regeneration.deterministic_runtime: true`, the operator's attestation of such a mode.

| Variant | Identical regeneration after a failure |
|---|---|
| Disabled (`suppress_ineffective: false`) | All attempts run |
| 13.5 rule | Suppressed whenever sampling looks greedy (unproven) |
| **13.7 runtime-qualified** | Suppressed only on an attested runtime |
| 13.7 unattested | One identical regeneration allowed; `repeated_identical_failure` stops the next |
| Changed request (MASI recovery, corrective regeneration) | Never suppressed (different fingerprint) |

**Evidence on determinism:**
- Recorded replays at concurrency 1 were identical: 13.6 Direct vs Baton-off on 23/23 tasks, and Phase 12 A = D and E = F.
- That does not show determinism under concurrent batching, which nobody measured.

**Economics:**
- An identical greedy regeneration adds at most one call per failing request, and the correction bounds it there.
- Its value is p × (value of the flipped success), where p is the flip rate under the deployment's concurrency.
- p is unmeasured. The live bundle includes it as a secondary endpoint (repeat-request runs at concurrency 8).

Regeneration is off by default, so no default behaviour changes.

**Tests:** `phase135_regenguard_test.go`, extended to 6 cases covering streaming and non-streaming.
