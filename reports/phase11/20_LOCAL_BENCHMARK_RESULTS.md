# Local benchmark results

All on the 2-vCPU VM described in report 17; raw samples in `performance_samples.jsonl`, `evidence/perf_raw.txt`, `evidence/perf_observe_raw.txt`.

| Measurement | Result | Label |
|---|---|---|
| Ordinary gateway paths (5 pre-existing benchmarks) | allocations unchanged; +~180 B/op; timing within noise (paired ratio medians 0.99–1.10) | local, interleaved |
| Long agent request, context off | 764 → 746 µs median | local |
| Long agent request, context observe | hook ≈1.2% of request CPU (pprof); +14 allocs/op | local |
| 3-replica pool + observe + session header | ~694 µs vs ~690 µs context-off in the same run | local (single run) |
| Placement decision | 99 ns (2 replicas), 163 ns (8); 0 allocs | microbenchmark |
| Request fingerprint (`ShapeOf`) | ~5 µs / 150 KB; 0 allocs | microbenchmark |
| Session table update | ~350 ns contended; 0 allocs | microbenchmark |
| Session memory | 121.4 B/session (100k) | heap measurement |
| Cancellation release | p50 117–148 µs | loopback |
| Gateway prep vs body size | 2.1 → 12.8 ms p50 from <256 KiB to ~1 MiB | soak B |

Payload range covered: ~1 KB (fixtures) to ~1 MiB (soak B). No real-engine latency was measured.
