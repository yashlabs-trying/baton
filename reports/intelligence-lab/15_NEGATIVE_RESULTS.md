# 15 — Negative results

**Status:** complete for the offline and historical evidence. File: `evidence/negative_results.jsonl`.

| ID | Kind | Negative finding | Evidence |
|---|---|---|---|
| G7b | Historical live | MASI always-on does not generalize to fresh tasks | 13.6: 7/27 vs Direct 10/27, McNemar p = 0.375 |
| C1a | Offline exact | Observation masking saves only 1.4% (keep 2) or 3.9% (keep 1) of prompt tokens on these tasks | OX06 |
| O04 | Offline exact | Masking *increases* uncached prefill tokens: +18.4% (keep 2), +4.1% (keep 1) | OX12 |
| T6a | Offline exact | Deferred discovery costs +144% tokens at 5 tools; it breaks even only around 10 tools | OX03 |
| E9a | Historical | The compute-offload nudge has no target: 4 of 7 wrong values came after `run_python` | OX09 |
| G5a | Offline exact | No history-representation fix is needed: vLLM renders parsed argument objects, 347/347 exact | OX01 |
| E5a | Literature | Intrinsic self-correction does not help reasoning | Huang et al. 2023 |
| G1/G2 | Offline exact | Reordering properties or tools has zero token effect. Any benefit must come from quality, which is untested. | OX04 |
| Trajectory logs | Measurement | Historical logs cannot reproduce exact usage, because assistant prose was not logged and outputs were truncated | OX01 (20/66 exact) |
| Template authorization | Harness | The initial authorization template was accepted as valid. Fixed; no inference or spend resulted. | Report 12 |

No intervention has been shown to help on live inference in this lab. That is not a negative result: it is untested.
