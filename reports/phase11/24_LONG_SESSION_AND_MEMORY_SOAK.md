# Long-session and memory soak

Test: `internal/gateway/phase11_soak_test.go` (`BATON_SOAK=1`, ~42 s). Replicas are in-process mocks, so this measures gateway memory, bounds and preparation latency only. Output: `session_resource_results.jsonl`.

- **A — 200 concurrent sessions × 50 turns:** 10,000 requests; heap growth +0.09 MB; goroutine delta 0; in-flight load returned to 0; 99.95% sticky placement on later turns.
- **B — 8 sessions × 500 turns to ~1 MiB:** latency scales with body size (decode-dominated); heap 0.63 MB after GC.
- **C — 200,000 distinct sessions, cap 4,096:** never exceeded the cap; heap flat (+0.17 MB) from 50k to 200k.

No leak was found in Phase 11 state. The pre-existing budget tracker (FIFO eviction) and SQLite store were not soaked in this phase.
