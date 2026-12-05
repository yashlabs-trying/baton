# Final benchmarks — release candidate 0.3.0-rc.1

Two kinds of numbers, never to be mixed:

1. **Live GPU inference** — a real model generating tokens. Only these say
   anything about inference latency or throughput.
2. **Gateway-only** — a mock upstream that answers instantly. These measure the
   gateway's own CPU cost and are a regression gate, not an inference result.

## 1. Live GPU inference (final qualification, unchanged code paths)

vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ, one RTX 2000 Ada 16 GB, gateway on the
same pod, streaming, ~740 prompt tokens, 96 output tokens, 2 interleaved
rounds. Source: `reports/final-qualification/COMPETITIVE_BENCHMARK.md`,
measured on Baton `4433b7e`.

| c | Direct TTFT p50 | Baton | Bifrost 2.7.0 | LiteLLM 1.112.1 | Throughput Direct / Baton / Bifrost / LiteLLM (req/s) |
|---|---|---|---|---|---|
| 1 | 38 ms | 39 ms | 40 ms | 62 ms | 0.46 / 0.46 / 0.46 / 0.46 |
| 8 | 112 ms | 110 ms | 113 ms | 188 ms | 3.42 / 3.42 / 3.42 / 3.16 |
| 32 | 242 ms | 280 ms | 256 ms | 498 ms | 11.35 / 11.39 / 11.41 / 9.00 |

Streams complete: 1,520 / 1,520. Gateway RSS under load: Baton 20–27 MiB,
Bifrost 289–303 MiB, LiteLLM 550 MiB.

**Not re-measured live for this release candidate.** The RC changes only
what happens after a model's output fails validation, the status codes of
deadlines and limits, and an opt-in repair rule. For valid output the request,
streaming and transport code paths are unchanged apart from one added branch
after validation and the error-status mapping, and the gateway-only regression
gate below shows no performance change. A
live re-run needs GPU access, which was requested but not available during
this sprint (`RELEASE_CANDIDATE_VERDICT.md`).

## 2. Gateway-only regression gate: RC vs the frozen qualification commit

`scripts/apex_final_verify.sh` (BASE_REF=4433b7e), same host, same run,
binaries built identically; arm order randomized each repetition; mock
upstream `mockvllm`; 3 repetitions × 10 s per point; medians shown. Host:
2 vCPU, gateway, mock and load generator share the CPUs (so absolute numbers
are CPU-bound and low). Preregistered thresholds
`tools/apex/perf_thresholds.json` (throughput ≥ 0.95×, p50 ≤ 1.05× + 0.2 ms,
p99 ≤ 1.15× + 1 ms). Raw: `raw/gate_run1_perf_fuzz/`.

**Gate result: PASS, 60/60 checks, 0 failed requests in 162 samples.**

| Workload | c | Mock alone (req/s) | 4433b7e (req/s) | RC (req/s) | RC / 4433b7e | p50 ms 4433b7e → RC | p99 ms 4433b7e → RC |
|---|---|---|---|---|---|---|---|
| 1 KiB chat | 1 | 7,986 | 2,902 | 2,870 | 0.989 | 0.32 → 0.32 | 0.81 → 0.80 |
| 1 KiB chat | 8 | 22,122 | 7,335 | 7,607 | 1.037 | 0.86 → 0.87 | 4.67 → 3.67 |
| 1 KiB chat | 32 | 21,843 | 7,893 | 8,215 | 1.041 | 3.65 → 3.52 | 10.56 → 9.78 |
| 1 KiB chat | 128 | 20,316 | 7,224 | 7,351 | 1.018 | 16.21 → 15.93 | 43.54 → 42.49 |
| 1 KiB chat | 1000 | 19,676 | 5,998 | 6,170 | 1.029 | 168.5 → 162.0 | 280.7 → 300.2 |
| streamed tool call | 32 | 2,446 | 1,837 | 1,834 | 0.998 | 16.00 → 15.87 | 46.36 → 47.30 |
| 1 MiB body | 4 | 220 | 155 | 159 | 1.025 | 24.2 → 23.8 | 55.0 → 50.9 |
| 32 MiB body | 4 | 8 | 6.5 | 6.5 | 1.000 | 615 → 603 | 730 → 771 |

Other gate checks: idle RSS 10.0 → 10.3 MiB (1.03×); RSS after the
32 MiB-body load 512 → 560 MiB median (1.09×, limit 1.15×; dominated by
request buffers, overlapping ranges across repetitions); 120-tool catalog
selection on vs off p50 7.3 vs 8.7 ms; structured-output observation adds
< 0.5 ms p50. Selector benchmarks: `raw/gate_run1_perf_fuzz/bench_*.txt`.

**No performance regression.** All differences are within run-to-run spread
and on both sides of 1.0.

## Methodology notes

- The gateway-only numbers on this 2-vCPU host are lower than the Priority One
  numbers (7,340 req/s at c=32 with CPU pinning) because nothing is pinned
  here; compare RC with 4433b7e within this table only.
- Gateway-only throughput is an upper bound on gateway work, not on inference:
  a GPU serving a 7B model delivers ~11 req/s at c=32 in the live table.
