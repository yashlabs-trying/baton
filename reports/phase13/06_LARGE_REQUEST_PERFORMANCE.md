# Large-request performance

Gateway-added latency = Baton p50 minus direct-to-mock p50 for the same cell (client-observed time to last byte,
loopback, non-streaming). Final sweep, c=1:

| size | previous added | Phase 13 added | change |
|---|---:|---:|---:|
| 1KiB | 0.33 ms | 0.32 ms | -2.4% |
| 10KiB | 0.54 ms | 0.39 ms | -26.7% |
| 100KiB | 2.95 ms | 1.07 ms | -63.6% |
| 1MiB | 22.96 ms | 6.65 ms | -71.0% |
| 4MiB | 75.07 ms | 21.41 ms | -71.5% |
| 8MiB | 159 ms | 37.91 ms | -76.2% |
| 16MiB | 282 ms | 78.10 ms | -72.3% |
| 32MiB | 693 ms | 160 ms | -76.9% |

Spec target: a 70-90% reduction of gateway-added large-body cost. Measured: 1MiB 71.0%, 4MiB 71.5%, 8MiB 76.2%, 16MiB 72.3%, 32MiB 76.9%.
The target is met for every large size (1-32 MiB; smallest reduction 71.0% at 1MiB). The 1 MiB result in the earlier main sweep (Phase 13 build before the 4x growth fix and
schema cache) was 62.9%.

Per-commit ablation (in-process handler, median ms; last column is the 1 MiB change vs baseline):

| commit | mechanism | 1 KiB | 100 KiB | 1 MiB | 8 MiB | 1 MiB vs base |
|---|---:|---:|---:|---:|---:|---:|
| 5e36c6a | baseline | 0.056 | 2.331 | 20.952 | 137.353 | +0.0% |
| 516a4b5 | fix: split UTF-8 | 0.058 | 2.334 | 20.431 | 141.198 | -2.5% |
| 6cf88b7 | scanner fast path + UnquoteString | 0.061 | 2.190 | 20.157 | 137.868 | -3.8% |
| 69f1b0d | single pass + skeleton decode | 0.060 | 1.886 | 13.077 | 88.413 | -37.6% |
| e4e30df | ToAgentIR unquote, no json.Valid | 0.058 | 1.526 | 11.131 | 68.848 | -46.9% |
| 9c4fc0b | UnquoteString one pass | 0.055 | 1.355 | 9.142 | 60.201 | -56.4% |
| f21404e | Content-Length body read + budget | 0.051 | 1.078 | 7.787 | 45.525 | -62.8% |
| c77cd3d | streamed prompt hash (store only) | 0.054 | 1.138 | 7.900 | 44.052 | -62.3% |
| b6e4ffe | SWAR plain-run | 0.052 | 0.987 | 6.473 | 40.192 | -69.1% |
| f42ecd5 | 4x body growth snap | 0.052 | 1.006 | 5.274 | 35.460 | -74.8% |
| c2d46e0 | compiled-schema cache | 0.043 | 0.843 | 5.994 | 35.438 | -71.4% |

Bytes allocated per request (MB):

| commit | mechanism | 1 KiB | 100 KiB | 1 MiB | 8 MiB |
|---|---:|---:|---:|---:|---:|
| 5e36c6a | baseline | 0.04 | 1.55 | 13.72 | 107.39 |
| 516a4b5 | fix: split UTF-8 | 0.04 | 1.55 | 13.72 | 107.39 |
| 6cf88b7 | scanner fast path + UnquoteString | 0.04 | 1.55 | 13.72 | 107.39 |
| 69f1b0d | single pass + skeleton decode | 0.05 | 1.28 | 8.68 | 66.99 |
| e4e30df | ToAgentIR unquote, no json.Valid | 0.04 | 1.21 | 7.77 | 59.61 |
| 9c4fc0b | UnquoteString one pass | 0.04 | 1.21 | 7.77 | 59.61 |
| f21404e | Content-Length body read + budget | 0.04 | 0.87 | 5.62 | 34.61 |
| c77cd3d | streamed prompt hash (store only) | 0.04 | 0.87 | 5.62 | 34.61 |
| b6e4ffe | SWAR plain-run | 0.04 | 0.87 | 5.62 | 34.61 |
| f42ecd5 | 4x body growth snap | 0.04 | 0.87 | 3.92 | 27.67 |
| c2d46e0 | compiled-schema cache | 0.03 | 0.60 | 3.65 | 27.40 |

Ablation note: `c77cd3d` (streamed prompt hash) only affects store-enabled requests, so it shows no change on this
no-store benchmark. Adjacent-commit differences below about 10% are within this machine's run-to-run noise.
