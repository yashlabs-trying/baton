# Gateway-only overhead

> **Simulated upstream.** Every number on this page comes from a mock upstream
> that answers immediately. It measures the work a gateway does per request —
> parsing, validation, proxying — and nothing about inference speed. With a
> real 7B model on one GPU, all gateways delivered about 11 req/s at 32
> clients ([live results](live-inference.md)).

## Competitive comparison (Operation Ascension P1)

2-vCPU host; each gateway pinned to one core, mock upstream and load
generator to the other; 3 interleaved rounds × 10 s; medians; 0 failed
requests in 90 runs. Source:
`reports/ascension/05_PERFORMANCE_AND_COMPUTATIONAL_EFFICIENCY.md`, raw
`reports/ascension/evidence/competitive_local_benchmark_*.json*`.

| Scenario | Metric | Mock alone | Baton | Baton + tool catalog | Bifrost 2.7.0 | LiteLLM 1.112.1 |
|---|---|---:|---:|---:|---:|---:|
| 1 KiB, 1 client | added p50 vs mock | — | 0.23 ms | 0.24 ms | 0.72 ms | 18.6 ms |
| | gateway CPU per success | — | 0.24 ms | 0.25 ms | 0.93 ms | 23.3 ms |
| 1 KiB, 32 clients | req/s | 11,016 | 7,340 | 7,759 | 1,805 | 61 |
| | p99 | 7.5 ms | 11.2 ms | 10.9 ms | 50.3 ms | 590 ms |
| 1 KiB + 1 tool call, 32 clients | req/s | 10,660 | 5,853 | 5,710 | 1,407 | 61 |
| 64-chunk stream, 32 clients | streams/s | 1,004 | 653 | 897 | 362 | 19 |
| 1 MiB request, 8 clients | req/s | 545 | 354 | 358 | 84 | 41 |
| | gateway CPU per success | — | 3.3 ms | 3.3 ms | 14.0 ms | 29.5 ms |
| 200-tool catalog, 8 clients | req/s | 1,645 | 253 | 262 | 123 | 37 |
| Idle RSS after start | | — | 11.2 MiB | — | 321 MiB | 480 MiB |

<p align="center"><img src="../../assets/benchmarks/gateway_only_throughput.svg" alt="Gateway-only throughput, 1 KiB requests, 32 clients: mock alone 11,016, Baton 7,340, Bifrost 1,805, LiteLLM 61 requests per second" width="720"></p>

## Configuration differences that matter

- **Baton**: bearer auth on, metrics on, strict mode.
- **Bifrost**: default plugins (tracing, Prometheus, per-request cost
  calculation), config and log stores off, **auth off** (its auth needs a
  config store). Bifrost with its published high-throughput tuning was within
  5% of default. Its default path does more per request — those features are
  part of what a Bifrost deployment provides.
- **LiteLLM**: one worker, master key on. LiteLLM is normally deployed with
  several workers; this measures one.
- Bifrost publishes an overhead of about 11–59 µs measured inside its request
  path; the numbers here are end-to-end client-observed (including HTTP
  parsing on both sides) and are not comparable to that claim.
- TensorZero and Agentgateway were not built on this host and are not
  compared.

## Caveats

- Streaming rows are **low-confidence**: the mock core saturates near 1,000
  streams/s, and two Baton configurations with no streaming-relevant
  difference varied by 20–30% between runs.
- Absolute numbers depend on the host; compare arms within one table only.
- The 200-tool row is dominated by request decoding in every gateway.

## Release regression (0.3.0-rc.1 vs the qualification commit)

Same method, different host conditions (no CPU pinning), so absolute numbers
are lower than above. Pre-registered thresholds; 60/60 checks passed.

| Workload | Clients | Mock alone | `4433b7e` req/s | `0.3.0-rc.1` req/s | ratio | p50 ms | p99 ms |
|---|---|---|---|---|---|---|---|
| 1 KiB chat | 1 | 7,986 | 2,902 | 2,870 | 0.99 | 0.32 → 0.32 | 0.81 → 0.80 |
| 1 KiB chat | 32 | 21,843 | 7,893 | 8,215 | 1.04 | 3.65 → 3.52 | 10.56 → 9.78 |
| 1 KiB chat | 1000 | 19,676 | 5,998 | 6,170 | 1.03 | 168.5 → 162.0 | 280.7 → 300.2 |
| streamed tool call | 32 | 2,446 | 1,837 | 1,834 | 1.00 | 16.00 → 15.87 | 46.36 → 47.30 |
| 1 MiB body | 4 | 220 | 155 | 159 | 1.03 | 24.2 → 23.8 | 55.0 → 50.9 |
| 32 MiB body | 4 | 8 | 6.5 | 6.5 | 1.00 | 615 → 603 | 730 → 771 |

Full table: `reports/release-candidate/FINAL_BENCHMARKS.md`.

## Micro-benchmarks

```bash
make bench     # parser benchmarks and the hot-path latency tests
```
