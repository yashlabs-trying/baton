# Context and session benchmarks

## Accuracy on real token counts

See report 12: MAE 54.15% (byte heuristic, n=166), 8.50% (anchored, n=159), 2.75% (calibrated, n=29; p50 0.65%, max 18.56%) on 354 Phase 10.7 requests with vLLM-reported `prompt_tokens`. Synthetic affine engine (unit test): anchored 1.6% and calibrated 0.1% error — this only confirms the arithmetic.

## Sessions and memory (local mock replicas)

| Scenario | Result |
|---|---|
| 10-turn / 50-turn | A: 200 concurrent sessions × 50 turns = 10,000 requests; heap +0.09 MB after GC; goroutines +0; 200 tracked; 99.95% of later turns sticky; residual pool load 0; p50 582 µs; p99 816 ms (200 goroutines on 2 vCPUs: CPU saturation, not a lock) |
| 500-turn | B: 8 sessions × 500 turns, bodies up to ~1 MiB; prep p50 2.1 / 6.4 / 10.0 / 12.8 ms per 256 KiB bucket; 8 tracked; heap 0.63 MB after GC |
| session expiry / bound | C: 200,000 distinct sessions, cap 4,096 → max tracked 4,096; heap growth flat at +0.17 MB from 50k to 200k |
| tenant isolation | tenant-scoped keys and salts tested (report 18) |
| large tool catalogs | `ShapeOf` linear in tool bytes; tool share exposed as a header |

100-turn runs were not separately executed; the 50- and 500-turn runs bracket them. Budget correctness: non-streaming usage fix (report 13).
