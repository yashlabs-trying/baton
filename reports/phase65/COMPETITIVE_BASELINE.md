# Competitive baseline (actual Baton, matched CPU harness)

Date: 2026-11-30. No GPU. Gateway pinned to CPU0; mock/loadgen to CPU1.
Arms: direct mock, `goref` (Go reference, not Baton), Baton (baseline commit
`133bd40`), LiteLLM 1.111.1 minimal, LiteLLM resilience, LiteLLM Rust gateway.

LiteLLM wheel hash and provenance: `reports/phase65/raw/ENVIRONMENT.md`.
Method and harness: `benchmarks/claude_harness/` (vendored from the round-2
research package).

## 1. Functional / streaming integrity matrix (n=2 per cell)

Baseline before any Phase 6.5 code change:

| Mode (stream) | goref | LiteLLM B | Baton baseline |
|---|---|---|---|
| ok / tool / ptool / ptool_interleave | pass | pass | pass |
| **ptool_noindex (stream)** | 2/2 valid calls | **1 merged call, invalid JSON, 2/2 requests** | **HTTP 502, 2/2** |
| badargs | passes invalid args | passes invalid args | repairs and delivers valid args |
| notdone | incomplete stream | incomplete + error | incomplete stream surfaced |
| midrst | reset visible | incomplete + error | incomplete stream surfaced |
| e429 | 429 + Retry-After | 429, `llm_provider-retry-after` only | **502 gateway error** |
| e500 / e503 | 500 / 503 | 500 / 503 | **502 gateway error** |
| rst before response | 502 | 500 | 502 |

Raw: `raw/functional/functional_matrix_baseline.jsonl`.

The LiteLLM index-less corruption (W1) is reproduced. Baton does not corrupt the
client stream; it fails closed with 502 because two index-less calls are merged
into one slot by the backend decoder. Both are P0.

Baton also lost upstream error classes and `Retry-After` on 429/5xx before
delivery. This is B32/W3.

## 2. Non-stream overhead (1 KiB prompt, 20 s, 2 runs)

| Arm | conc | ok/s | p50 ms | p95 ms | p99 ms | CPU ms/req | RSS |
|---|---:|---:|---:|---:|---:|---:|---:|
| mock | 1 | 14,251 | 0.05 | 0.10 | 0.22 | — | — |
| goref | 1 | 4,305 | 0.20 | 0.35 | 0.51 | 0.146 | 13 MiB |
| Baton baseline | 1 | 3,142 | 0.274 | 0.494 | 0.725 | 0.223 | 17 MiB |
| Baton optimized | 1 | 3,666 | 0.229 | 0.416 | 0.636 | 0.192 | 17 MiB |
| LiteLLM B | 1 | 57.7 | 16.91 | 21.45 | 24.18 | 19.84 | 519 MiB |
| goref | 8 | 14,220 | 0.46 | 1.09 | 1.72 | 0.077 | 14 MiB |
| Baton optimized | 8 | 9,848 | 0.63 | 1.68 | 2.41 | 0.124 | 18 MiB |
| LiteLLM B | 8 | 69.3 | 114.5 | 126.7 | 131.5 | 16.80 | 511 MiB |

Baton adds 0.18 ms p50 over the mock at c=1, and 0.03 ms over goref. LiteLLM B is
~16.6 ms p50 and ~19.7 CPU ms/request.

## 3. Streaming (okslow: 200 ms TTFT, 64 chunks x 15 ms)

| Arm | conc | streams/s | p50 ms | p99 ms | TTFT p50 | CPU ms/stream | RSS |
|---|---:|---:|---:|---:|---:|---:|---:|
| goref | 50 | 39.1 | 1210 | 1224 | 217.6 | 2.08 | 16 MiB |
| Baton baseline | 50 | 38.9 | 1214 | 1235 | 218.4 | 5.00 | 25 MiB |
| Baton optimized | 50 | 38.7 | 1218 | 1234 | 219.4 | 6.70 | 25 MiB |
| LiteLLM B | 50 | 20.6 | 2378 | 2805 | 865.6 | 56.0 | 533 MiB |
| goref | 500 | 379.3 | 1258 | 1455 | 228.0 | 1.56 | 77 MiB |
| Baton baseline | 500 | 329.6 | 1341 | 1822 | 250.1 | 3.27 | 128 MiB |
| Baton optimized | 500 | 391.3 | 1253 | 1326 | 232.6 | 2.61 | 119 MiB |
| LiteLLM B | 500 | 0 | — | — | — | — | 726 MiB |

LiteLLM reproduces the goodput collapse: peak ~20.6 streams/s at c=50, 9.0 at
c=250, zero completed at c=500. Baton and goref stay linear to the client limit.

## 4. Open-loop overload (200 ms upstream)

| Arm | offered/s | ok/s | p50 ms | p99 ms | 200 | 503 | failures |
|---|---:|---:|---:|---:|---:|---:|---:|
| mock | 2,400 | 2,399.9 | 0.23 | 1.8 | 47,999 | 0 | 0 |
| Baton baseline | 2,400 | 2,325.6 | 201.3 | 385.2 | 46,992 | 1,006 | 0 |
| Baton optimized | 2,400 | 2,354.1 | 201.4 | 227.9 | 47,556 | 444 | 0 |
| LiteLLM B | 200 | 38.4 | 4,367 | 29,774 | 1,917 | 0 | 2,083 conn/timeout |
| LiteLLM B | 1,200 | 0 | — | — | 0 | 0 | 23,999 conn/timeout |

Baton's explicit 503 + `Retry-After` protects goodput (98% of peak) and bounds
p99; LiteLLM has no admission and collapses.

## 5. Retry amplification (OpenAI SDK, n=4 per cell)

| Arm | failure | SDK max_retries | attempts/logical | wall/logical | client error |
|---|---|---:|---:|---:|---|
| goref | dead 503 | 0 / 2 | 1.0 / 3.0 | 0.04 / 1.37 s | InternalServerError |
| Baton | dead 503 | 0 / 2 | 1.0 / 3.0 | 0.02 / 1.27 s | InternalServerError |
| LiteLLM C | dead 503 | 0 / 2 | 3.0 / **9.0** | 4.81 / **15.15 s** | InternalServerError |
| goref | dead 429 | 0 / 2 | 1.0 / 3.0 | 0.00 / 2.01 s | RateLimitError |
| Baton | dead 429 | 0 / 2 | 1.0 / 3.0 | 0.00 / 2.01 s | RateLimitError |
| LiteLLM C | dead 429 | 0 / 2 | 3.0 / **9.0** | 4.31 / **14.14 s** | RateLimitError |

Baton performs no hidden retry when regeneration is off and `max_retries=0`; the
three attempts are the SDK's own. `Retry-After` is preserved and honoured (2.01 s
for SDK retries). LiteLLM's resilience arm multiplies per fallback level.

## 6. Long sessions and large bodies (optimized Baton)

| Workload | goref | Baton | LiteLLM B |
|---|---|---|---|
| 20 sessions x 60 turns, +4 KiB/turn | 2.0 s, 14 MiB peak, p50 12→31 ms | 2.6 s, 39 MiB peak, p50 10→42 ms | 29.0 s, 533 MiB peak, p50 310→717 ms |
| 1 MiB prompts, c=4, 20 s | 146.6 req/s, p50 25 ms, 27 MiB | 69.8 req/s, p50 51 ms, 53 MiB | 39.8 req/s, p50 96 ms, 1,018 MiB |
| 4 MiB prompts, c=4, 20 s | 41.6 req/s, p50 92 ms, 95 MiB | 19.0 req/s, p50 203 ms, 149 MiB | 19.9 req/s, p50 193 ms, 873 MiB |

Baton is slower than the byte forwarder on large bodies because it decodes,
validates and re-encodes, but uses far less memory than LiteLLM and remains
bounded. No unbounded growth was observed.

## 7. Rust LiteLLM gateway

Supported non-stream, no-tools: 200/2. Tools, streaming, and streamed tools:
501/2. Recorded as **not supported**, not as failed. This confirms the Rust data
plane is not usable for agent traffic yet.

## 8. What the baseline establishes

1. W1 (index-less merge) is a real Baton defect, not only a LiteLLM defect.
2. Baton loses upstream status/Retry-After without the fix.
3. Baton's admission already prevents LiteLLM's goodput collapse.
4. Baton's per-request CPU is ~1.3x goref and ~1/100 of LiteLLM B.
5. LiteLLM's retry amplification reproduces at 9 attempts / 15 s.
