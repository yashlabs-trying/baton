# 21 Gateway performance preservation

**Setup.** Local 2-vCPU workspace with client, gateway and a Go mock co-located on loopback. Drive mode, 4 s cells, two repetitions. Data: `evidence/performance_samples.jsonl`.

| Size, concurrency | Direct rps | 13.6 rps | 13.7 rps |
|---|---|---|---|
| 1 KiB, c1 | 9,802 / 8,997 | 2,229 / 2,375 | 1,954 / 2,548 |
| 1 KiB, c64 | 33,698 / 23,350 | 4,155 / 4,529 | 4,158 / 5,024 |
| 100 KiB, c64 | 2,868 / 2,657 | 823 / 778 | 892 / 857 |
| 1 MiB, c1 | 221 / 199 | 71 / 63 | 73 / 69 |
| 1 MiB, c64 | 666 / 612 | 185 / 158 | 180 / 176 |

All 9 size × concurrency cells had zero errors in every arm.

**Preservation.** 13.7 is within run-to-run noise of 13.6 in every cell, in both directions, so Phase 13 performance is preserved.

**Transport microbenchmark** (1 KiB keep-alive POST, three paired runs):
- 13.7 adds 6 allocations and 353 bytes per request for the three `httptrace` hooks;
- time is within noise (head 25.8–30.5 µs vs base 27.9–32.6 µs).

**Direct-path proximity: target not met.** Against a mock that does no work, Baton reaches 10–30% of Direct's throughput, because decoding, validation and the extra hop share 2 vCPUs with the client and the mock. With 13.6's 44 ms Python mock it reached 89% / 81% / 80% (13.6 report 11). The ≥95% target holds only when upstream latency dominates.

**Healthy qualification.** 214,816 measured requests, 0 errors (report 05).

**Not run:** 500 / 1,000 concurrency, soak tests, and 4–32 MiB cells.
