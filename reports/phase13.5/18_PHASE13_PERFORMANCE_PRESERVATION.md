# Phase 13 performance preservation

End-to-end p50 (ms), client-observed time to last byte, non-streaming, mock upstream without delay. A = pre-Phase-13,
B = Phase 13 candidate, C = Phase 13.5 with new mechanisms off (defaults), D = Phase 13.5 with memory admission
(accounting, never throttling at this load) and the openapi dialect, E = direct, F = LiteLLM 1.112.0 (one worker).
All measurements are local: one 2-vCPU, 8 GiB cloud workspace (go1.24.7) with client, gateway and mock upstream co-located on loopback. No GPU, no paid API, no live model inference.

| size | c | E direct | A | B | C | D | F LiteLLM |
|---|---:|---:|---:|---:|---:|---:|---:|
| 1KiB | 1 | 0.09 | 0.51 | 0.40 | 0.38 | 0.49 | 19.74 |
| 1KiB | 8 | 0.15 | 1.40 | 1.20 | 1.29 | 1.16 | 136.84 |
| 1KiB | 64 | 1.53 | 12.04 | 11.72 | 10.80 | 11.06 | 871.14 |
| 100KiB | 1 | 0.46 | 3.87 | 2.11 | 1.91 | 2.06 | 20.05 |
| 100KiB | 8 | 2.48 | 18.24 | 10.49 | 10.33 | 9.42 | 171.65 |
| 100KiB | 64 | 13.88 | 105.11 | 60.58 | 58.22 | 58.36 | 1117.15 |
| 1MiB | 1 | 3.76 | 29.42 | 12.98 | 12.73 | 13.41 | 41.01 |
| 1MiB | 8 | 18.44 | 106.18 | 47.35 | 55.66 | 45.89 | 316.40 |
| 1MiB | 64 | 77.31 | 752.34 | 370.83 | 312.89 | 381.91 | 2535.99 |
| 8MiB | 1 | 44.73 | 256.99 | 97.35 | 90.81 | 84.14 | 234.52 |
| 8MiB | 8 | 130.12 | 742.58 | 320.08 | 278.21 | 325.76 | 1725.14 |
| 8MiB | 64 | 624.40 | 4903.88 | 2027.98 | 1937.41 | 1966.33 | - |
| 32MiB | 1 | 146.47 | - | 310.89 | 283.97 | 272.62 | - |
| 32MiB | 8 | 576.37 | - | 1079.15 | 1174.94 | 1309.40 | - |

Gateway-added p50 over direct, B vs C vs D:

| size | c | B added | C added | D added | C vs B |
|---|---:|---:|---:|---:|---:|
| 1KiB | 1 | 0.31 | 0.29 | 0.40 | -6.7% |
| 1KiB | 8 | 1.04 | 1.14 | 1.00 | +9.6% |
| 100KiB | 1 | 1.65 | 1.45 | 1.60 | -12.5% |
| 100KiB | 8 | 8.01 | 7.85 | 6.94 | -2.0% |
| 1MiB | 1 | 9.23 | 8.97 | 9.65 | -2.8% |
| 1MiB | 8 | 28.91 | 37.22 | 27.45 | +28.7% |
| 8MiB | 1 | 52.62 | 46.07 | 39.41 | -12.4% |
| 8MiB | 8 | 189.97 | 148.10 | 195.64 | -22.0% |
| 32MiB | 1 | 164.42 | 137.50 | 126.15 | -16.4% |
| 32MiB | 8 | 502.78 | 598.57 | 733.02 | +19.1% |

In-process handler (interleaved A/B rounds, B = Phase 13 head vs C = Phase 13.5 head, median µs and KB/op):

| benchmark | B µs | C µs | change | B KB | C KB |
|---|---:|---:|---:|---:|---:|
| 1KiB/nostore | 46.3 | 49.0 | +5.8% | 32 | 32 |
| 100KiB/nostore | 833.2 | 836.4 | +0.4% | 597 | 597 |
| 1MiB/nostore | 5448.1 | 5676.0 | +4.2% | 3647 | 3647 |

The first 8-round run put 1 KiB at +5.8%, just over the 5% budget. Allocations were identical, so the cell
was repeated as 16 paired interleaved rounds: median paired change -4.0% (range
-25.2% to 6.0%), Phase 13.5 faster in 12/16 rounds. Both runs are in the
evidence; no regression is shown. Single end-to-end runs vary by about ±15% cell to cell. Cells marked invalid in
performance_preservation.jsonl (pre-Phase-13 and LiteLLM at the largest sizes) were OOM-killed because all six
processes shared one 8 GiB cgroup; isolated runs of those configurations are in Phase 13 report 09. New per-request work on the default path: one nil check (admission), a dialect
flag in the schema-cache key, and nothing for regeneration unless it is about to happen.
