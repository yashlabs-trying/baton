# Live inference results

Final GPU qualification, December 2026. vLLM 0.34.0 serving
Qwen2.5-7B-Instruct-AWQ on one NVIDIA RTX 2000 Ada 16 GB; gateways on the same
pod. Baton build: `0.2.0-ascension-fq` (commit `21cfcbb`; Go code identical to
the frozen qualification commit `4433b7e`). **Release `0.3.0-rc.1` was not
re-run live** ([why that is acceptable, and what stands in for it](stress-and-regression.md)).
Setup details: [methodology](methodology.md#live-inference-final-qualification-phase-d).

Sources: `reports/final-qualification/COMPETITIVE_BENCHMARK.md`,
`CACHE_RESULTS.md`, `RELIABILITY_RESULTS.md`, raw data in
`reports/final-qualification/raw/`.

## Streaming latency and throughput (Phase D)

Both rounds pooled. ΔTTFT is the difference in median TTFT from Direct.

| Clients | Arm | OK / sent | req/s | TTFT p50 / p95 / p99 (ms) | ΔTTFT p50 | E2E p50 (ms) | Gateway CPU ms/req | Gateway RSS MiB |
|---|---|---|---|---|---|---|---|---|
| 1 | Direct | 20/20 | 0.46 | 38 / 41 / 43 | — | 2155 | — | — |
| 1 | Baton | 20/20 | 0.46 | 39 / 41 / 42 | +1 | 2156 | 31.0 | 20 |
| 1 | Bifrost | 20/20 | 0.46 | 40 / 45 / 46 | +3 | 2156 | 55.5 | 296 |
| 1 | LiteLLM | 20/20 | 0.46 | 62 / 71 / 76 | +24 | 2191 | 158.5 | 550 |
| 4 | Direct | 24/24 | 1.79 | 56 / 74 / 74 | — | 2228 | — | — |
| 4 | Baton | 24/24 | 1.78 | 71 / 77 / 77 | +15 | 2244 | 20.4 | 20 |
| 4 | Bifrost | 24/24 | 1.78 | 72 / 81 / 82 | +16 | 2246 | 47.9 | 296 |
| 4 | LiteLLM | 24/24 | 1.70 | 126 / 144 / 151 | +70 | 2343 | 121.7 | 550 |
| 8 | Direct | 48/48 | 3.42 | 112 / 125 / 126 | — | 2335 | — | — |
| 8 | Baton | 48/48 | 3.42 | 110 / 123 / 124 | −2 | 2333 | 14.6 | 22 |
| 8 | Bifrost | 48/48 | 3.42 | 113 / 124 / 124 | +1 | 2334 | 33.8 | 289 |
| 8 | LiteLLM | 48/48 | 3.16 | 188 / 225 / 230 | +76 | 2511 | 112.7 | 550 |
| 16 | Direct | 96/96 | 6.50 | 155 / 189 / 191 | — | 2446 | — | — |
| 16 | Baton | 96/96 | 6.48 | 173 / 225 / 226 | +18 | 2463 | 15.6 | 23 |
| 16 | Bifrost | 96/96 | 6.46 | 166 / 197 / 212 | +11 | 2465 | 31.1 | 290 |
| 16 | LiteLLM | 96/96 | 5.59 | 297 / 383 / 436 | +142 | 2803 | 95.9 | 551 |
| 32 | Direct | 192/192 | 11.35 | 242 / 320 / 339 | — | 2806 | — | — |
| 32 | Baton | 192/192 | 11.39 | 280 / 301 / 352 | +38 | 2794 | 14.7 | 27 |
| 32 | Bifrost | 192/192 | 11.41 | 256 / 349 / 353 | +14 | 2772 | 27.3 | 303 |
| 32 | LiteLLM | 192/192 | 9.00 | 498 / 696 / 762 | +256 | 3484 | 73.2 | 552 |

Every request in every arm completed: 1,520/1,520 streams ended with
`[DONE]`, finish reason `length`, 96 output tokens and no error frame.

**Reading it.**

- Direct, Baton and Bifrost are tied on throughput (within 0.5% at every
  concurrency): the GPU is the bottleneck.
- Baton's and Bifrost's TTFT differences are within run-to-run spread. Bifrost
  had the lower median at 16 and 32 clients; Baton had the lower p95 at 32.
  At 1 client, the cleanest comparison, Baton adds 1 ms.
- LiteLLM, run as a default single-worker proxy, added 24–256 ms TTFT and
  delivered 21% less throughput at 32 clients. A multi-worker LiteLLM
  deployment was not measured.
- Gateway CPU includes idle background CPU over the run, so low-concurrency
  values are inflated for every gateway.

## Prefix cache (Phase F)

30 cold/warm pairs per arm with a unique ~2,475-token prefix, cache hits read
from vLLM's own counters.

| Arm | Cold TTFT p50 | Warm TTFT p50 | Warm cache hits |
|---|---|---|---|
| Direct | 1025 ms | 49.5 ms | 2,432 / 2,477 tokens |
| Baton | 1026 ms | 50.5 ms | 2,432 / 2,477 |
| Bifrost | 1027 ms | 51.8 ms | 2,432 / 2,478 |
| LiteLLM | 1049 ms | 72.7 ms | 2,432 / 2,478 |

The cache benefit is vLLM's and identical through every gateway; Baton does
not improve cache hit rates. With `cache_isolation: tenant`, another tenant's
hits on the same prefix fell from 2,432 tokens to 0 while each tenant kept its
own reuse.

## Failure handling (Phase G) and stress (Phase H)

| Test | Result on the qualification build | Release candidate |
|---|---|---|
| Keep-alive race (bursts after ~5 s idle) | not reproduced live at this sample size: 4 s pool 239/240 (the one error on the client→Baton hop), 90 s pool 240/240, Direct 237/240 | reproduced through an SSH tunnel: 23/960 failures with a 90 s pool, 0/960 with the 4 s default |
| Upstream down | 502 `backend_unreachable`, `X-Baton-Dispatch: not_dispatched` | unchanged |
| Backend timeout | upstream generation cancelled within 1.5 s; status was 502 | now 504 `timeout` (fault-matrix tested) |
| Client disconnect mid-stream | vLLM running requests 1 → 0 in 0.22 s (Direct: 0.22 s) | unchanged |
| Malformed, unauthenticated, oversized | 400 / 401 / 413 with typed codes; no credential echoed | unchanged |
| Per-tenant concurrency | excess requests shed with `Retry-After`; status was 503 | now 429 (fault-matrix tested) |
| Invalid model tool calls | 18 events returned as 502 in strict mode | now delivered unchanged and flagged by default (replay-tested) |
| Credential leak scan | 0 hits in every Baton, Bifrost, LiteLLM and vLLM log | repeated on the release container: 0 hits |
| 10-minute mixed stress, 12 workers | 5,020/5,020 OK; RSS 20.2 → 22.5 MiB flat; threads and FDs constant | in-process and network soaks, see [stress](stress-and-regression.md) |
| SIGTERM under load | 8/8 in-flight streams completed; process exited 1.6 s later | unchanged |
| Restart | ready 36 ms after launch | unchanged |

## Limits of this evidence

One model, one GPU type, one host, about 70 minutes of live load, and the
qualification build rather than the release build. Reproduce it for your own
setup: [reproducibility](reproducibility.md).
