# Phase 3 — Hot-Path Performance

Date: 2026-11-29. CPU host: Intel i5-1155G7 / WSL2. GPU numbers are from Phase 1.5.

## 1. Current measurements

| Measurement | Value |
|---|---:|
| Admission decode, 8 tools | 84–93 µs, 55 KB, 699 allocs (Phase 1.5) |
| Admission decode, 1 tool | 37 µs, 28 KB, 293 allocs |
| Scanner | ~70 MB/s |
| Gateway mock benchmark, tools | 365–395 µs, 31.4 KB, 413 allocs |
| GPU gateway overhead p95 | +0.54 to +1.06 ms |
| Stripped binary | 11.47 MB |
| Idle RSS | 12.7 MB |
| Mock concurrency 128 | p95 21.6 ms, 14.4k rps, 0 errors at raised limits |

## 2. Phase 2 protocol adapters

Anthropic/Responses add boundary JSON decode and SSE encode. The shared execution,
validation, commit, session and metrics paths are unchanged. Conformance tests pass, but
the adapters were not separately benchmarked on GPU after Phase 1.5 because the pod was
released. No claim of a protocol-specific overhead regression or improvement is made.

## 3. Profiles

CPU profile remains dominated by HTTP/SSE flush/syscalls in the in-process test harness;
Baton parsing is <5%. The largest measured Baton allocation source was scanner value
materialization; it was removed in Phase 1.5. Remaining allocations are JSON decode, key
strings, schema compilation, and SSE marshaling.

## 4. Healthy path discipline

- No model calls in the gateway.
- No extra recovery work on valid output.
- Native path does not invoke the renderer.
- Sessions are optional and skipped without a session ID.
- No synchronous external telemetry.

## 5. Missing

- Adapter microbenchmarks and a post-Phase-2 GPU hot-path run.
- Mutex/block profiles under sustained real inference.
- Tokenizer-level prompt accounting.
