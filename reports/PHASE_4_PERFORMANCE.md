# Phase 4 — Extreme performance engineering

Date: 2026-11-30. Environment: Intel i5-1155G7 (8 logical CPUs), Windows 11 +
WSL2 Ubuntu, Go 1.27. All measurements use an in-process mock backend; they are
gateway-overhead measurements, not inference throughput. No GPU was started.

## 1. Instrumentation added

| Metric | Meaning |
|---|---|
| `baton_gateway_prebackend_ms` | gateway work before upstream headers (existing) |
| `baton_gateway_postbackend_ms` | validation/commit after upstream completion (existing) |
| `baton_upstream_ms{path}` | upstream call duration, new |
| `baton_inflight_requests` | admitted requests currently executing, new |
| `baton_ttft_ms` | first client-visible content, existing |
| `baton_request_duration_ms` | end-to-end, existing |

## 2. Hot path (5,000 requests, Linux/WSL, in-process mock)

`reports/phase4/HOTPATH_linux.json`:

| Metric | Value |
|---|---:|
| p50 end-to-end (client + httptest included) | 0.343 ms |
| p95 | 0.797 ms |
| p99 | 1.977 ms |
| mean | 0.434 ms |
| gateway pre-backend mean | 0.065 ms |
| gateway post-backend mean | 0.090 ms |
| allocations | 17,643 B / 223 objects per request |
| goroutines before/after | 6 / 6 |
| heap growth over 5,000 requests | +0.74 MB |

Incremental gateway work (pre + post) is **~0.15 ms mean**, below the provisional
sub-millisecond target. Windows runs show a coarser timer (many 0-value sub-ms
samples); `reports/phase4/HOTPATH.json` records the caveat and the same ~0.07 ms
pre+post mean.

Aggregate Go benchmarks (`BenchmarkGatewayNoTools`, `BenchmarkGatewayTools`,
httptest + client included, Linux): 224 and 401 allocations/op after optimization,
down from 228 and 405.

## 3. Concurrency sweep (Linux/WSL, 0 errors throughout)

`reports/phase4/CONCURRENCY_SWEEP_linux.json`:

| Concurrency | Requests | Errors | RPS | p50 ms | p95 ms | p99 ms |
|---:|---:|---:|---:|---:|---:|---:|
| 1 | 200 | 0 | 2,619 | 0.335 | 0.683 | 0.921 |
| 10 | 200 | 0 | 12,143 | 0.341 | 3.62 | 5.09 |
| 50 | 200 | 0 | 6,184 | 3.41 | 23.35 | 28.68 |
| 100 | 400 | 0 | 10,281 | 6.95 | 21.06 | 25.70 |
| 250 | 1,000 | 0 | 7,635 | 17.54 | 99.44 | 109.02 |
| 500 | 2,000 | 0 | 7,488 | 53.63 | 136.80 | 221.88 |
| 1,000 | 4,000 | 0 | 8,652 | 71.21 | 300.38 | 430.88 |

Heap after the 1,000-level run: 15.1 MB; goroutines returned to 2; no unbounded
growth. These numbers show harness/hardware saturation at the loopback listener,
not a gateway failure. Windows shows loopback connection refusals at 500/1,000
(`CONCURRENCY_SWEEP_windows.json`); WSL/Linux is the authoritative sweep. The same
Windows backlog limit was later fixed in BatonBench's mock with a 256-deep listener.

## 4. Optimizations applied

1. **Unified admission** removed a duplicated Chat admission implementation.
2. **Cached protocol adapters** removed per-request closure allocations.
3. **Slice-backed tool-call buffer** replaced a `map[int]*pendingCall` on the hot
   path; tool-call indices are small integers.
4. **Buffered SSE terminator handling** in BatonBench only (harness fix, not Baton).

Rejected as speculative or low-value: compiled-schema cache, rendered-prefix cache,
async SQLite writes, metrics sharding, a new worker pool, or a rewrite of the
bounded parser. Each was either <0.02% of a model turn or would add lifecycle
complexity without measured benefit.

## 5. Reproduction

```bash
BATON_BENCH=1 go test ./internal/gateway -run TestHotPathPhase4 -count=1
BATON_LOAD=1 BATON_LOAD_FULL=1 go test ./internal/gateway -run TestConcurrencySweep -count=1
go test ./internal/gateway -run '^$' -bench 'BenchmarkGateway' -benchmem
```

On Windows, use the compiled-binary workaround in `docs/REPRODUCTION.md` §11.

## 6. Verdict

**GO for gateway processing overhead** (0.15 ms mean, sub-ms median on Linux) and
**CONDITIONAL for end-to-end proxy throughput** (extra hop doubles Python-mock work;
BatonBench sequential RPS ratio 0.73 in the final run, 0.40–0.74 across runs).
No inference throughput claim. GPU overhead re-measurement and LiteLLM comparison
remain for qualification.
