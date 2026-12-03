# 20 Enterprise memory and fairness

**Size-aware memory admission (`2fdc95e`).**
- A request (new or queued) that fits the free budget may overtake a head waiter that does not fit.
- Each head can be overtaken at most `server.memory_admission.max_bypass` times (default 32; -1 restores strict FIFO), and only while it has waited less than `max_wait/2`.
- After that the queue is strict FIFO again, so a large request can still gather the memory it needs.
- `max_tenant_waiters` (default 0, unlimited) caps the queue slots one tenant may hold.
- `max_waiters` and `max_wait` are unchanged, so no queue is unbounded.

**Measurement.** The Phase 13.5 mixed workload, unchanged: chat 1 KiB ×16, stream 10 KiB ×8, agent 1 MiB ×16, large 8 MiB ×48; 15 s per run; mock upstream at 200 ms; 1 GiB budget, cost factor 4, `max_wait` 2 s. Three runs each:

| Configuration | 1 MiB successes | 1 MiB p50 (ms) | 1 MiB p99 (ms) | 8 MiB successes | Peak RSS (MiB) |
|---|---|---|---|---|---|
| 13.6 FIFO | 179 / 214 / 222 | 1,216 / 1,155 / 1,097 | 3,542 / 1,800 / 1,759 | 328 / 436 / 459 | 1,102 / 1,077 / 1,015 |
| **13.7 size-aware** | **327 / 324 / 396** | **718 / 727 / 580** | **1,482 / 1,564 / 1,125** | 394 / 427 / 434 | 1,128 / 1,043 / 1,086 |
| 13.7 strict-FIFO control | 211 / 221 / 223 | 1,149 / 1,076 / 1,107 | 1,897 / 2,032 / 1,566 | 420 / 459 / 446 | 1,007 / 1,102 / 1,050 |

**Results:**
- 1 MiB successes rose by 70% and median latency fell by about 40%.
- Chat and stream traffic is exempt from charging and unchanged.
- 8 MiB successes are 5% below the strict-FIFO control. Bypass gives the large class less priority, but it stays within the 13.6 range.
- Peak RSS stays within run-to-run noise.

**Tests:** `phase137_memadmit_test.go` covers bypass, bounded bypass, aging and the tenant cap; it passes 20 repetitions and the race detector.

**Not measured:** fairness across several tenants under load. The cap exists, but no run used it.
