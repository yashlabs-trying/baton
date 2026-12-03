# 05 Transport fault-injection results

Raw evidence: `evidence/transport_fault_results.jsonl` (38 rows) and `evidence/actual_dispatch_accounting.jsonl`.

## Raw TCP fixtures (baseline `d2d42d4` vs fixed, same program)

| Scenario | Reps | Baseline client failures | Fixed client failures | Baseline upstream duplicates | Fixed duplicates |
|---|---:|---:|---:|---:|---:|
| A stale race, max_retries=0 | 1,000 | 1,000 | **0** | 0 | 0 |
| A stale race, max_retries=2 | 300 | 0 | 0 | 0 | 0 |
| D fresh, full request then close, retries=2 | 300 | 300 | 300 | **600** | **0** |
| D reused, close after 1.5 s, retries=2 | 30 | 0 (via retry) | 30 | **30** | **0** |
| J malformed response, retries=2 | 100 | 100 | 100 | 200 | 0 |
| E headers then close | 300 | 300 | 300 | 0 | 0 |
| F SSE cut | 300 | 300 | 300 | 0 | 0 |
| H deadline, I restart, K 64-way pool, M shared health | 270 + 3,840 + 1,000 | as designed | as designed | 0 | 0 |

**Trade-off:** in D-reused, the baseline "succeeded" only by running inference twice. The fixed transport returns the error with `X-Baton-Dispatch: dispatched_unknown`, so the caller decides whether to retry.

## Real ssh + uvicorn stack

| Run | Requests | Failures | Upstream executions | Replays |
|---|---:|---:|---:|---:|
| Baton 13.6 | 2,000 | 335 | 1,665 | 0 |
| **Baton 13.7** | 2,000 | **0** | 2,000 (exactly once each) | 432 |
| Direct (OpenAI SDK) | 2,000 | 341 | 1,659 | n/a |
| 13.7, replay off (ablation) | 150 | 13 | 137 | 0 |
| 13.7, replay off, idle 800 ms (ablation) | 150 | 0 | 150 | 0 |
| 13.7, replay on, idle 800 ms | 150 | 0 | 150 | 0 |

A replayed request had a median latency of 202 ms, against 166 ms for a normal fresh dial; LiteLLM's hidden retries cost about 980 ms.

## Healthy qualification

`tools/phase13/loadharness`, local Go mock, 1 KiB / 10 KiB / 100 KiB at concurrency 1 / 8 / 64 / 256:
- **214,816** measured requests (215,803 including warm-up);
- **0 errors** and 0 replays;
- the upstream count equals the gateway count exactly (215,803).

Zero observed failures does not prove the error rate is zero. At this sample size the 95% upper bound is about 1.4 × 10⁻⁵ per request.
