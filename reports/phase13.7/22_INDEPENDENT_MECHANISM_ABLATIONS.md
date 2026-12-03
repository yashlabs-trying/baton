# 22 Independent mechanism ablations

Data: `evidence/ablation_results.json`. Each mechanism is switched off on the same build, so the measured effect is its own.

| Mechanism | On | Off (same build) | Baseline (13.6) |
|---|---|---|---|
| Stale replay (real stack, 150 req) | 0 failures, 15 replays | **13 failures** (replay off) | 13 failures |
| Idle timeout 800 ms vs server 1 s | 0 failures, 0 replays (replay off) | 13 (90 s) | 13 |
| Unsafe-retry stop (fixture D, retries=2) | 0 duplicates | n/a (behaviour change) | 600 duplicates |
| Size-aware admission (1 MiB successes) | 327 / 324 / 396 | 211 / 221 / 223 (`max_bypass: -1`) | 179 / 214 / 222 |
| MASI recover vs always-on (offline) | historical 16/16, P12 fresh 9/16, 13.6 fresh unchanged | always-on 15/16, 8/16, −3 | n/a |
| Regeneration attestation | unattested, varying output: 4 calls | attested: 2 calls (suppressed) | 13.5: 2 calls without attestation |
| patternProperties | 582/582 | 580/582 | 580/582 |

**Interactions:**
- Replay and idle timeout are each sufficient on their own here. Replay is the safety net for upstreams whose keep-alive is unknown.
- MASI recovery and the regeneration guard do not interact: a recovery request is a changed request.
