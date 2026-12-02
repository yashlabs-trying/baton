# Size and concurrency sweep

Harness: `tools/phase13/loadharness` (local mock upstream; targets run one at a time; 4 s cells after a one-request-
per-worker warm-up). Sizes 1 KiB to 32 MiB; concurrency 1, 8, 64, 256, 1000. Cells where size x concurrency
exceeds 512 MiB in flight are skipped and recorded as skipped (8 GiB machine). All measurements: one cloud workspace, 2 vCPU Intel Xeon @ 2.30 GHz (SHA-NI, AVX2), 8 GiB RAM, Linux, go1.24.7.
Client, gateway and mock upstream share the same two cores, so absolute concurrency numbers are CPU-bound and
comparative only. No GPU was rented, no paid API was called, and no live model inference was run.

## p50 latency, c=1 (main sweep, includes LiteLLM)
| size | direct | previous | Phase 13 | LiteLLM |
|---|---:|---:|---:|---:|
| 1KiB | 0.10 ms | 0.41 ms | 0.43 ms | 13.34 ms |
| 10KiB | 0.10 ms | 0.68 ms | 0.51 ms | 15.20 ms |
| 100KiB | 0.17 ms | 3.14 ms | 1.54 ms | 15.87 ms |
| 1MiB | 0.62 ms | 21.87 ms | 8.50 ms | 32.30 ms |
| 4MiB | 2.03 ms | 73.01 ms | 24.44 ms | 107 ms |
| 8MiB | 3.27 ms | 152 ms | 44.70 ms | 164 ms |
| 16MiB | 5.70 ms | 305 ms | 90.49 ms | 333 ms |
| 32MiB | 13.62 ms | 644 ms | 176 ms | 606 ms |

## p50 latency, c=8 (main sweep)
| size | direct | previous | Phase 13 | LiteLLM |
|---|---:|---:|---:|---:|
| 1KiB | 0.15 ms | 1.31 ms | 1.22 ms | 108 ms |
| 10KiB | 0.23 ms | 2.81 ms | 1.92 ms | 107 ms |
| 100KiB | 0.50 ms | 13.09 ms | 8.11 ms | 124 ms |
| 1MiB | 2.42 ms | 74.14 ms | 29.99 ms | 304 ms |
| 4MiB | 9.08 ms | 288 ms | 101 ms | 808 ms |
| 8MiB | 16.40 ms | 563 ms | 194 ms | 1,217 ms |
| 16MiB | 33.95 ms | 1,139 ms | 404 ms | 2,464 ms |
| 32MiB | 74.56 ms | 2,149 ms | 753 ms | 5,088 ms |

## Throughput and tail, final sweep (previous vs Phase 13 final)
| size | c | prev rps | final rps | change | prev p95 ms | final p95 ms | prev err | final err |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| 1KiB | 1 | 2109.2 | 2253.7 | +6.9% | 0.8 | 0.6 | 0 | 0 |
| 1KiB | 8 | 4489.6 | 4945.6 | +10.2% | 4.4 | 3.7 | 0 | 0 |
| 1KiB | 64 | 5600.1 | 5307.5 | -5.2% | 25.6 | 28.5 | 0 | 0 |
| 1KiB | 256 | 3692.2 | 4366.8 | +18.3% | 133.7 | 120.0 | 0 | 0 |
| 1KiB | 1000 | 3082.5 | 3367.9 | +9.3% | 541.7 | 466.8 | 0 | 0 |
| 10KiB | 1 | 1240.8 | 1702.3 | +37.2% | 1.9 | 1.0 | 0 | 0 |
| 10KiB | 8 | 2475.5 | 3273.0 | +32.2% | 7.3 | 5.9 | 0 | 0 |
| 10KiB | 64 | 2448.1 | 3584.5 | +46.4% | 59.6 | 41.8 | 0 | 0 |
| 10KiB | 256 | 2227.3 | 3396.4 | +52.5% | 239.7 | 160.6 | 0 | 0 |
| 10KiB | 1000 | 2181.7 | 3292.6 | +50.9% | 745.3 | 474.2 | 0 | 0 |
| 100KiB | 1 | 301.8 | 613.6 | +103.3% | 5.6 | 3.4 | 0 | 0 |
| 100KiB | 8 | 500.4 | 990.9 | +98.0% | 35.2 | 16.4 | 0 | 0 |
| 100KiB | 64 | 581.1 | 1115.2 | +91.9% | 235.7 | 129.6 | 0 | 0 |
| 100KiB | 256 | 569.1 | 1175.8 | +106.6% | 922.0 | 423.4 | 0 | 0 |
| 100KiB | 1000 | 566.7 | 1040.8 | +83.7% | 2456.5 | 1411.2 | 0 | 0 |
| 1MiB | 1 | 39.4 | 132.4 | +236.5% | 38.2 | 10.9 | 0 | 0 |
| 1MiB | 8 | 79.4 | 187.5 | +136.1% | 186.3 | 93.6 | 0 | 0 |
| 1MiB | 64 | 92.5 | 235.9 | +155.1% | 1356.5 | 551.8 | 0 | 0 |
| 1MiB | 256 | 95.2 | 305.3 | +220.8% | 4516.5 | 1444.3 | 20 | 0 |
| 4MiB | 1 | 12.6 | 41.0 | +224.3% | 94.9 | 31.5 | 0 | 0 |
| 4MiB | 8 | 26.0 | 81.2 | +211.8% | 449.5 | 186.7 | 0 | 0 |
| 4MiB | 64 | 29.5 | 85.9 | +190.7% | 3226.0 | 1387.8 | 0 | 0 |
| 8MiB | 1 | 6.0 | 23.7 | +295.1% | 203.3 | 55.1 | 0 | 0 |
| 8MiB | 8 | 13.8 | 43.2 | +213.5% | 897.0 | 301.2 | 0 | 0 |
| 8MiB | 64 | 14.6 | 38.5 | +162.9% | 4764.4 | 2296.0 | 0 | 0 |
| 16MiB | 1 | 3.4 | 11.5 | +232.2% | 345.5 | 110.8 | 0 | 0 |
| 16MiB | 8 | 6.5 | 20.0 | +205.5% | 1501.3 | 520.6 | 0 | 0 |
| 32MiB | 1 | 1.4 | 5.7 | +298.6% | 900.1 | 208.2 | 0 | 0 |
| 32MiB | 8 | 3.4 | 10.3 | +199.8% | 2638.4 | 917.6 | 0 | 0 |

The main sweep used the Phase 13 build at b6e4ffe (before the 4x growth fix and schema cache); the final sweep uses
the candidate. LiteLLM 1.112.0 ran locally as a one-worker proxy (the default `litellm` CLI) with the same mock
upstream; it is a local comparison, not a statement about tuned multi-worker LiteLLM deployments.
