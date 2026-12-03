# 05 — Performance and simplicity

Hardware: 2 vCPU, 7 GiB, Linux, Go 1.24.7. Medians of 5 runs (selector, store) or 3
runs (gateway) on an idle machine. Raw data: `evidence/performance_samples.jsonl`.
"Stub build" means the package was compiled with the compile-only yaml stub. The
measured code is real, but these are in-process handler numbers, not binary-level.

## Tool-catalog selector (same hardware, same catalogs, baseline vs final)

| Tools | Baseline µs | Final, cold index µs | Final, warm index µs | Warm speedup | Baseline B/op → warm | allocs |
|---|---|---|---|---|---|---|
| 20 | 176.5 | 269.7 | **6.8** | 26× | 133,369 → 2,024 | 289 → 29 |
| 100 | 826.7 | 1,233.3 | **24.8** | 33× | 635,585 → 3,528 | 1,331 → 31 |
| 500 | 4,742.2 | 6,499.9 | **138.6** | 34× | 3.15 MB → 9,800 | 6,537 → 33 |
| 1,000 | 11,620.7 | 13,142.3 | **302.5** | 38× | 6.30 MB → 22,728 | 13,045 → 35 |
| 5,000 | 51,129.2 | 70,675.3 | **1,951.4** | 26× | 31.4 MB → 114,137 | 65,072 → 39 |

The cold path is 1.1–1.5× slower than the old selector. That's the price of exact
`json.dumps` emulation, which equivalence requires, and it is paid once per catalog
per tenant. Optimizations, each measured: (1) the cached immutable inverted index
replaces per-request tokenization; (2) the SHA-256 catalog digest was 60% of
warm-path CPU and 80% of allocations, so it was replaced by a keyed 128-bit
`maphash` (5000 tools: 3.47 ms → 1.95 ms).

## Integrated catalog overhead (in-process handler, stub build)

| Request | off | warm | cold |
|---|---|---|---|
| 60 tools | 400.8 µs | 431.6 µs (+7.7%) | 720.2 µs |
| 120 tools | 861.8 µs | 839.9 µs (noise) | 1,398.2 µs |

The default `reliability.max_tools=128` rejects larger catalogs before pruning.

## Session path

| Item | Before | After |
|---|---|---|
| `RecordTurn` | SQLite: 182–214 µs, 61 allocs (historical log, 8-core host, **not matched**) | 0.74–0.83 µs, 7 allocs |
| Handler with sessions, 1 MiB (in-process, stub build) | 9.09 ms | **5.66 ms** (−38%) |
| Handler with sessions, 8 MiB | 62.5 ms | **39.0 ms** (−38%) |

The last two rows are the measured problem behind the prompt-HMAC change: the hash
covered the whole conversation (~3 ms per MiB) and is only written to the optional
journal. Sessions now cost the same as no sessions.

## Size and complexity

| Metric | Start | Final | Change |
|---|---|---|---|
| Upload / source archive | 62.0 MB zip, 229 MB, 2,891 files | 2.7 MB zip, 10.6 MB, 647 files | −96% |
| Module dependencies | 2 direct + 13 indirect | 1 direct + 0 | −14 |
| Production LOC (internal + cmd) | 26,108 | 27,153 | +4.0% |
| Production packages | 19 | 19 | 0 |
| Test LOC | 13,752 | 15,170 | +10% |
| Gateway binary | 19.66 MB (go1.27, dirty, unstripped) | 12.55 MB unstripped / **8.69 MB stripped** (go1.24.7, yaml stub; real yaml.v3 ≈ +0.3 MB) | ≈ −54% stripped |
| Mutable per-session selector state | bounded map (4,096 × TTL) | none | removed |

Why production LOC grew: the removals (old selector plus session state, 280 lines;
SQLite store, 229) were smaller than what equivalence and safety needed. That's the
`json.dumps` emulation (~330), the index cache (~150), Gemini name translation (~200),
the structured-output contract (~120) and the replacement store (~210). Every added
line backs a measured or tested property. Nothing was compressed to win a line count.

## Not measured (blocked: the binary cannot run here)

Direct-vs-Baton throughput, binary-level small and large latency, streaming
throughput, the concurrency sweep (1–1,000), idle RSS and LiteLLM comparison. The
soak's in-process numbers (about 1,100 successful requests/s, p50 13 ms, p99 79 ms
uncontended with 32 workers) characterize stability, not product performance.
