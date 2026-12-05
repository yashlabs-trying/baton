# Competitive live benchmark — Phase D

Live inference only. Every number below came from real generations by
Qwen2.5-7B-Instruct-AWQ on vLLM 0.34.0 (RTX 2000 Ada 16 GB, prefix caching on,
CUDA graphs on). The gateways ran on the same pod as vLLM and the load
generator (CPU contention is shared by all arms equally).

Raw: `raw/phaseD_stream.jsonl.gz` (every request: TTFT, ITL, E2E, tokens,
finish reason, full text), `raw/phaseD_summary.json`, GPU samples
`raw/phaseD_gpu_util.csv`. Script: `raw/scripts/streambench.py`.

## Setup

| Item | Value |
|---|---|
| Arms | Direct vLLM · Baton 0.2.0-ascension-fq (21cfcbb), transparent config · Bifrost 2.7.0 (1b9b36d, CGO build) · LiteLLM 1.112.1 (proxy, 1 worker, default settings) |
| Not run | TensorZero and Agentgateway: not installed/operational on the pod; per the brief they were skipped |
| Workload | streaming chat, ~740-token prompt (system context + story request), `max_tokens 96`, temperature 0, `stream_options.include_usage` |
| Concurrency | 1, 4, 8, 16, 32 closed-loop workers; n = 10, 12, 24, 48, 96 requests per run |
| Rounds | 2; arm order shuffled per (round, concurrency), seed 20261205 |
| Correctness | a request counts only if it ends with `[DONE]`, carries a finish reason, has no error frame and non-empty text |
| Gateway CPU / RSS | `/proc` utime+stime of the gateway process tree over the run, divided by successful requests (includes the gateway's idle background CPU during the run, so low-concurrency values are inflated for every gateway) |

## Results (both rounds pooled)

| c | Arm | OK / sent | RPS | out tok/s | TTFT p50 / p95 / p99 (ms) | ΔTTFT p50 vs Direct | ITL p50 / p99 (ms) | E2E p50 / p99 (ms) | Gateway CPU ms/req | Gateway RSS MiB |
|---|---|---|---|---|---|---|---|---|---|---|
| 1 | Direct | 20/20 | 0.46 | 45 | 38 / 41 / 43 | — | 22.3 / 22.4 | 2155 / 2166 | — | — |
| 1 | Baton | 20/20 | 0.46 | 45 | 39 / 41 / 42 | +1 | 22.3 / 22.3 | 2156 / 2157 | 31.0 | 20 |
| 1 | Bifrost | 20/20 | 0.46 | 44 | 40 / 45 / 46 | +3 | 22.3 / 22.3 | 2156 / 2162 | 55.5 | 296 |
| 1 | LiteLLM | 20/20 | 0.46 | 44 | 62 / 71 / 76 | +24 | 22.2 / 22.3 | 2191 / 2206 | 158.5 | 550 |
| 4 | Direct | 24/24 | 1.79 | 172 | 56 / 74 / 74 | — | 22.9 / 22.9 | 2228 / 2249 | — | — |
| 4 | Baton | 24/24 | 1.78 | 171 | 71 / 77 / 77 | +15 | 22.9 / 22.9 | 2244 / 2251 | 20.4 | 20 |
| 4 | Bifrost | 24/24 | 1.78 | 171 | 72 / 81 / 82 | +16 | 22.8 / 22.9 | 2246 / 2252 | 47.9 | 296 |
| 4 | LiteLLM | 24/24 | 1.70 | 163 | 126 / 144 / 151 | +70 | 22.8 / 22.8 | 2343 / 2375 | 121.7 | 550 |
| 8 | Direct | 48/48 | 3.42 | 328 | 112 / 125 / 126 | — | 23.4 / 23.7 | 2335 / 2355 | — | — |
| 8 | Baton | 48/48 | 3.42 | 328 | 110 / 123 / 124 | −2 | 23.4 / 23.7 | 2333 / 2350 | 14.6 | 22 |
| 8 | Bifrost | 48/48 | 3.42 | 328 | 113 / 124 / 124 | +1 | 23.4 / 23.7 | 2334 / 2355 | 33.8 | 289 |
| 8 | LiteLLM | 48/48 | 3.16 | 303 | 188 / 225 / 230 | +76 | 23.4 / 23.6 | 2511 / 2569 | 112.7 | 550 |
| 16 | Direct | 96/96 | 6.50 | 624 | 155 / 189 / 191 | — | 24.2 / 24.8 | 2446 / 2492 | — | — |
| 16 | Baton | 96/96 | 6.48 | 622 | 173 / 225 / 226 | +18 | 24.1 / 24.8 | 2463 / 2481 | 15.6 | 23 |
| 16 | Bifrost | 96/96 | 6.46 | 621 | 166 / 197 / 212 | +11 | 24.2 / 24.8 | 2465 / 2507 | 31.1 | 290 |
| 16 | LiteLLM | 96/96 | 5.59 | 537 | 297 / 383 / 436 | +142 | 24.4 / 25.0 | 2803 / 2987 | 95.9 | 551 |
| 32 | Direct | 192/192 | 11.35 | 1090 | 242 / 320 / 339 | — | 27.0 / 28.1 | 2806 / 2855 | — | — |
| 32 | Baton | 192/192 | 11.39 | 1093 | 280 / 301 / 352 | +38 | 26.7 / 27.9 | 2794 / 2861 | 14.7 | 27 |
| 32 | Bifrost | 192/192 | 11.41 | 1096 | 256 / 349 / 353 | +14 | 26.4 / 28.0 | 2772 / 2848 | 27.3 | 303 |
| 32 | LiteLLM | 192/192 | 9.00 | 864 | 498 / 696 / 762 | +256 | 27.0 / 28.2 | 3484 / 3674 | 73.2 | 552 |

Every request in every arm streamed correctly: 1,520/1,520 completed with
`[DONE]`, finish reason `length`, 96 output tokens, no error frames. GPU
"utilization" (nvidia-smi) was 96–99% for every arm at every concurrency; that
counter only says a kernel was resident, so it does not separate the arms.

## Reading the numbers

- **Direct, Baton and Bifrost are statistically tied on live inference.**
  Throughput is identical within 0.5% at every concurrency (the GPU is the
  bottleneck). TTFT differences between Baton and Bifrost are within the
  run-to-run spread (e.g. at c=32 Baton's p50 is 24 ms worse than Bifrost's,
  its p95 48 ms better). At c=1, the cleanest point, Baton adds +1 ms TTFT and
  Bifrost +3 ms.
- **LiteLLM costs real latency and throughput on this hardware.** TTFT p50
  +24 ms at c=1, +256 ms at c=32; throughput −7% at c=8, −14% at c=16, −21% at
  c=32. LiteLLM's Python proxy (1 worker) saturates a CPU core before the GPU
  saturates. More workers would change this; the default configuration was
  measured because that is what the earlier comparison used.
- **Resource footprint is Baton's clearest win:** 20–27 MiB RSS vs 289–303 MiB
  (Bifrost) and 550 MiB (LiteLLM); 15–31 ms of CPU per request vs 27–56 ms
  (Bifrost) and 73–159 ms (LiteLLM).
- **ITL is set by the GPU.** All arms are within 0.6 ms of each other.

## Successful agent tasks per GPU-hour and cost per task (from Phase B)

Phase B ran two agent loops concurrently on the GPU. Per-arm wall time per
verified success: A 12.4 s, C 11.5 s, D 7.76 s, E 7.71 s. At the observed
two-stream occupancy that is ≈ 580 (A), ≈ 930 (D) verified successes per
GPU-hour on this task mix. Pod price was not available to the session; at an
assumed $0.28/h for an RTX 2000 Ada, cost per verified task is ≈ $0.00048 (A)
and ≈ $0.00030 (D). The difference comes from the repair making more tasks
succeed, not from gateway speed. These figures are specific to this task mix
and are not a general throughput claim.

## Relation to the earlier simulated benchmark

The Priority One benchmark (mock upstream, 2 vCPU host) measured 7,340 req/s
for Baton vs 1,805 for Bifrost and 61 for LiteLLM at c=32. That measured
gateway-only work, with no inference. It does **not** imply any gateway is
faster at inference: with a real model on one GPU, the three gateways deliver
the same 11.4 req/s that vLLM delivers directly, except LiteLLM, which loses
21% at c=32. No speed-up claim over Direct vLLM is supported.

## Other observations

- Bifrost forwards `max_tokens` with an apparent floor of 16: a request with
  `max_tokens: 8` returned 16 tokens (finish `length`). It did not matter for
  this workload (96 tokens), but it is a request-fidelity difference.
