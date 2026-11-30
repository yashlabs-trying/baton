# Phase 1.5 — Architecture Audit

Date: 2026-11-29. Baseline artifacts: `BASELINE_MANIFEST.json` (pre-change) and
`AFTER_MANIFEST.json`. The repository has **no Git metadata**, so tree hashes are the
baseline identity.

## 1. Baseline snapshot

| Metric | Before | After | Delta |
|---|---:|---:|---:|
| Production Go files | 28 | 28 | 0 |
| Production LOC (all lines) | 8,594 | 8,501 | **-93 (-1.1%)** |
| Test Go files | 19 | 24 | +5 (benchmarks/load) |
| Test LOC | 3,259 | 3,710 | +451 |
| Test functions | 102 | 104 | +2 |
| Fuzz targets | 2 | 2 | 0 |
| Direct dependencies | 2 | 2 | **0** |
| Stripped binary | not captured | 11,370,788 B (11.37 MB) | — |
| Idle RSS (Linux, one process) | not captured | 12,456 KB | — |
| Git commit/branch | none | none | — |

Direct dependencies remain `gopkg.in/yaml.v3 v3.0.1` and
`modernc.org/sqlite v1.34.4`. No new services, databases, goroutine workers, or model
calls were added.

## 2. Request path traced

`handleChat` → auth/rate/gate/body limits → `DecodeOpenAIChatRequest` (scanner pass +
`encoding/json` + `ToAgentIR`) → tool/schema limits → `pathFor` → streaming or
non-streaming.

- Native: `runNative` → backend SSE → `sink.onNative` (text forwarded, tool deltas
  buffered in `callBuffer`) → `ValidateCalls` → `commitStream`.
- Raw: `runRaw` → `renderInputs` + Qwen renderer → `/v1/completions` → Hermes parser →
  buffered candidates → `ValidateCalls` → `commitStream`.
- Both: transaction state, session record (`finishTurn`), metrics, trace span.

Tool calls never reach the client before `Commit`; text may stream in `strict`.

## 3. Findings

| ID | Severity | Finding | Evidence | Action |
|---|---|---|---|---|
| A1 | P1 | Scanner materialized and unquoted every string value even though no caller uses value strings; keys were unquoted through a full `json.Unmarshal` per key. | `pprof` alloc: 166 MB `finishString` + 136 MB `unquoteJSONString`; admission scan 120 µs / 73 KB / 1,601 allocs for 8 tools. | **Fixed.** Values are validated but not stored; keys use a small strict unescaper. Admission decode 169→84–93 µs, 99→55 KB, 1,750→699 allocs; scanner 120→43 µs, 70 MB/s. |
| A2 | P2 | Request admission scans JSON once for duplicate keys and then decodes it again. | `BenchmarkScanOnly` vs `BenchmarkJSONUnmarshalOnly`: 43 vs 25 µs after A1. | Kept. Duplicate keys are a correctness requirement; alternatives add complexity. |
| A3 | P2 | Tool schemas are compiled on every turn. | `BuildToolSet` 69 µs / 62 KB / 949 allocs for 8 tools; 284 µs for 32. | **Rejected cache.** 0.02% of a 660 ms 7B turn; adds bounded-state/eviction complexity. |
| A4 | P2 | Raw renderer re-encodes tool definitions and arguments every turn. | `RenderQwen` 117 µs / 93 KB / 1,577 allocs for 8 tools. | **Rejected cache.** Same share as A3; no GPU-second benefit. |
| A5 | P2 | SQLite turn write is synchronous. | 160 µs, 2.4 KB, 62 allocs per turn (in-memory/WAL). | Kept. Only runs when a session ID exists; async worker would add shutdown/loss semantics for <0.2 ms. |
| A6 | P2 | Metrics expose a single mutex for all counters/histograms. | Not observed as a bottleneck in CPU profile; concurrency load remained error-free at 128. | Kept. Revisit only with a sustained real-GPU profile. |
| A7 | P2 | `fast` mode was accepted but identical to `strict`; `partial_batch`, `allow_type_coercion`, `require_all_calls_valid`, `require_no_delivery`, `health_interval`, `cache_events`, `reasoning`, `required_tools`, `sampling.n`, `chatContext.bodyLen`, unused transaction buffer APIs and no-op coercion code were present. | Deadcode + grep; no production behavior. | **Removed.** 93 production lines; configs/docs updated. |
| A8 | P3 | Test-only helpers (`MustCompile`, `SignalCount`, `Metrics.Value/Histogram/SetGauge`, transaction accessors) are unreachable from `main`. | `deadcode ./...`. | Kept: they support tests/benchmarks; the linker strips them from the binary. |
| A9 | P3 | ~60% of gateway CPU profile is HTTP/SSE flush and syscalls from the in-process test client/server. | `pprof -focus=baton`: flush/write ≈ 19% of samples; Baton scanner <5%. | Not a gateway defect; production writes are required. |
| A10 | P3 | No actual VCS baseline; no hash-pinned build reproducibility. | `git status` fails. | Manifest hashes recorded; initializing Git needs user approval. |

No new P0 correctness/security defect was found. The request duplicate-key last-wins
defect was already fixed in Phase 1 and has a regression test.

## 4. Memory and concurrency

Mock-backend load (in-process, 1,000 requests per level, gateway limits raised to 256;
`CONCURRENCY_MOCK.json`):

| Concurrency | Errors | p50 | p95 | p99 | RPS (mock) | Heap growth |
|---:|---:|---:|---:|---:|---:|---:|
| 1 | 0 | 0.23 ms | 0.41 ms | 0.76 ms | 3,886 | 0.96 MB |
| 8 | 0 | 0.24 ms | 1.32 ms | 1.88 ms | 19,891 | 1.13 MB |
| 32 | 0 | 1.62 ms | 5.80 ms | 18.13 ms | 12,854 | 1.33 MB |
| 64 | 0 | 2.61 ms | 15.26 ms | 20.73 ms | 14,469 | 1.64 MB |
| 128 | 0 | 6.85 ms | 21.56 ms | 29.06 ms | 14,369 | 2.29 MB |

After server close, goroutines returned to the baseline (2). These are mock numbers,
not inference throughput. With the shipped admission limits (64 global / 16 per
tenant), the same load returned 503s at 32/64/128 (`CONCURRENCY_MOCK_ADMISSION.json`),
which is the intended admission behavior rather than queueing.

## 5. Rejected changes

- Compiled-schema cache (A3), rendered-tool-prefix cache (A4), async SQLite (A5).
- Parser rewrite: current parser is 70 MB/s, linear, bounded; measured deficiencies
  were addressed by removing unnecessary work, not redesigning it.
- Merging native and raw pipelines: they differ in ownership of rendering/parsing and
  are separately justified.

## 6. Residual risks

- No Git history or signed commit; manifests are the current reproducibility anchor.
- `modernc.org/sqlite` is large at build time but keeps cgo out; not a runtime hot path.
- Metrics lock contention was not observed in a mixed real-GPU profile; no evidence to
  justify a sharded implementation.
- Unknown assertion keywords in JSON Schema still warn rather than fail; changing that
  would reject valid client schemas and needs a compatibility policy.
