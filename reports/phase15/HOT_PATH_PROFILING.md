# Phase 1.5 — Hot-Path Profiling

Date: 2026-11-29. Host: Intel i5-1155G7 (4C/8T), WSL2, Go 1.24.6 linux/amd64.
Artifacts: `gateway_cpu.prof`, `gateway_mem.prof`, `GATEWAY_CPU_TOP.txt`,
`GATEWAY_ALLOC_TOP.txt`, `CONCURRENCY_MOCK.json`, `CONCURRENCY_MOCK_ADMISSION.json`.

## 1. Admission and validation microbenchmarks

| Benchmark | Before | After |
|---|---:|---:|
| Decode request, 1 tool | 70–76 µs, 43 KB, 644 allocs | **37 µs, 28 KB, 293 allocs** |
| Decode request, 8 tools | 162–177 µs, 99 KB, 1,750 allocs | **84–93 µs, 55 KB, 699 allocs** |
| Decode request, 32 tools | 515–534 µs, 302 KB, 5,524 allocs | **256–262 µs, 160 KB, 2,073 allocs** |
| JSON-only unmarshal, 8 tools | 25–28 µs, 4.6 KB, 38 allocs | 25 µs (control) |
| Scanner-only, 8 tools | 116–125 µs, 73 KB, 1,601 allocs | **43 µs, 29.5 KB, 550 allocs** |
| BuildToolSet, 8 tools | 68–69 µs, 62 KB, 949 allocs | unchanged |
| RenderQwen, 8 tools | 113–124 µs, 93 KB, 1,577 allocs | unchanged |
| Validate one call | 3.2–3.3 µs, 2.3 KB, 44 allocs | unchanged |
| SQLite RecordTurn | 155–168 µs, 2.4 KB, 62 allocs | unchanged |

The request-decode improvement is 48–50% latency and 44% allocation reduction. It is
semantics-preserving: values were never consumed by any caller.

## 2. End-to-end gateway benchmarks (in-process mock backend)

| Benchmark | Before | After |
|---|---:|---:|
| No tools | 270 µs, 19.2 KB, 275 allocs | 257–275 µs, 17.4 KB, 231 allocs |
| Tools | 397 µs, 42.4 KB, 662 allocs | 365–395 µs, **31.4 KB, 413 allocs** |

The end-to-end time is dominated by httptest client/server and SSE flushing; the
allocation reduction is the measurable result. Real GPU hot-path from Phase 1 remains
+0.54 to +1.06 ms p95 versus direct vLLM.

## 3. CPU profile (`go test -bench BenchmarkGatewayTools -cpuprofile`)

Total samples 14.6 s over 10 s wall. `pprof -focus=baton`:

| Component | Cumulative |
|---|---:|
| `handleChat` | 37.6% |
| `handleStreaming` | 25.6% |
| `commitStream` | 15.3% |
| `runNative` / mock backend | 8.0% |
| HTTP/SSE flush and syscalls | ~34% of all samples |
| Scanner/parser | <5% |

The dominant cost in the benchmark is required SSE flush/syscall work plus the test
HTTP stack, not parsing or validation. Optimizing parser micro-paths further will not
move end-to-end latency for this shape.

## 4. Allocation profile

Before: 896 MB total in 10 s; `finishString`/`unquoteJSONString` and `encoding/json`
dominated. After the key/value change, request decode allocation fell from 99 KB to
55 KB per 8-tool request. Remaining top Baton allocations are JSON decode, key strings,
schema compilation, and SSE chunk marshaling. Schema/render caches were measured and
rejected (0.02% of a GPU turn; adds state).

## 5. Concurrency (mock backend)

1,000 requests per level, gateway concurrency raised to 256 to measure throughput
(not admission):

| Concurrency | Errors | p50 | p95 | p99 | RPS | Heap growth |
|---:|---:|---:|---:|---:|---:|---:|
| 1 | 0 | 0.23 ms | 0.41 ms | 0.76 ms | 3,886 | 0.96 MB |
| 8 | 0 | 0.24 ms | 1.32 ms | 1.88 ms | 19,891 | 1.13 MB |
| 32 | 0 | 1.62 ms | 5.80 ms | 18.13 ms | 12,854 | 1.33 MB |
| 64 | 0 | 2.61 ms | 15.26 ms | 20.73 ms | 14,469 | 1.64 MB |
| 128 | 0 | 6.85 ms | 21.56 ms | 29.06 ms | 14,369 | 2.29 MB |

Goroutines returned to the baseline (2) after each server close; no goroutine leak was
observed. With shipped admission limits, excess load is rejected with 503 rather than
queued unboundedly (`CONCURRENCY_MOCK_ADMISSION.json`).

These are mock-backend numbers. Do not present them as inference throughput.

## 6. Binary and idle memory

- Stripped binary: 11,370,788 bytes (11.37 MB).
- Idle RSS after startup with a local config: 12,456 KB.
- Startup includes SQLite open and profile registry/template digest verification.

## 7. Profiling commands

```bash
go test ./internal/gateway -run '^$' -bench 'BenchmarkGateway(NoTools|Tools)' \
  -benchtime 3s -cpuprofile reports/phase15/gateway_cpu.prof \
  -memprofile reports/phase15/gateway_mem.prof
go tool pprof -top -nodecount=25 reports/phase15/gateway_cpu.prof
BATON_LOAD=1 go test ./internal/gateway -run TestMockConcurrencyLoad -v
```

A real-GPU concurrency and mutex/block profile remains dependent on a new GPU pod.
