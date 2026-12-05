# Live inference results — overview

All results in this directory except Phase C (escape-safety corpus, CPU-only)
and the Phase E retention table (selection mechanics, capture upstream) come
from live generations on one GPU. No simulated-backend measurement is used as
a live result anywhere in this qualification.

## Run summary

| Phase | What ran live | Requests / runs | Pod time (UTC, pod clock) |
|---|---|---|---|
| A Preflight | vLLM 0.34.0 up, 6 gateway instances + LiteLLM + Bifrost healthy, environment and hashes recorded | — | 03:12–03:26 |
| B Agent correctness | 7 arms × 30 tasks × 2 reps, interleaved | 420 agent runs, 1,103 model turns | 03:26–03:40 |
| D Competitive | Direct / Baton / Bifrost / LiteLLM, c = 1–32, 2 rounds | 1,520 streamed requests | 03:40–03:49 |
| E Tool selection (live) | 36 BFCL queries × 4 sizes × 3 modes | 432 requests | 03:49–04:01 |
| G Reliability | keep-alive bursts, upstream down, timeout, disconnect, malformed, limits | ~750 requests | 03:49–04:01 (G1–G6), 04:01 (G3/G4 re-run isolated) |
| F Cache | 30 cold/warm pairs × 4 arms + 20 tenant trials | 300 requests | 04:01–04:08 |
| H Stress + shutdown | 10 min mixed load through Baton, SIGTERM under load, restart | see `RELIABILITY_RESULTS.md` | 04:08–04:19 |

Phase G1–G6 ran while Phase E was running; G3/G4 (which read vLLM's running
request count) were re-run alone at 04:01 because E's requests contaminated
the count. Only the isolated results are reported for G3/G4.

## Headline numbers

| Question | Answer | Report |
|---|---|---|
| Does Baton change agent outcomes? | No (transparent: 0 wins / 0 losses in 60 paired runs vs Direct) | AGENT_CORRECTNESS |
| Does the escape repair help? | Yes for this model: 20/60 → 32/60 verified, 0 losses, pre-registered rule met; off by default because of single-line false repairs | AGENT_CORRECTNESS, ESCAPE_REPAIR_SAFETY |
| Does `parallel_tool_calls=false` help? | Slightly: 20/60 → 22/60 (one task, both reps), same through Baton (S2) as Direct (F) | AGENT_CORRECTNESS |
| Latency overhead on live inference? | +1 ms TTFT at c=1; within noise of Bifrost at c=4–32; LiteLLM +24 to +256 ms | COMPETITIVE_BENCHMARK |
| Throughput? | Same as Direct and Bifrost (GPU-bound); LiteLLM −21% at c=32 | COMPETITIVE_BENCHMARK |
| Cache? | Identical to Direct; no Baton cache effect; tenant isolation works when enabled | CACHE_RESULTS |
| Tool selection? | Only option that answers above ~16k tokens of tools; retention below the 99% target | TOOL_SELECTION |
| Failures? | One P1 (strict-mode 502 on invalid model tool calls), no P0 | FAILURE_ROOT_CAUSES |

## GPU budget

Pod start ≈ 03:12, GPU work finished ≈ 04:19 (pod clock): about 67 minutes,
inside the 60–90 minute target and the 120-minute cap. The pod is an RTX 2000
Ada; at RunPod's typical $0.2–0.5/h for that card the incremental cost is
under $0.60, inside the $3 cap. The exact hourly price was not visible to the
session; check the RunPod billing page for the precise figure. No additional
paid resources were provisioned. Model weights were downloaded once.
