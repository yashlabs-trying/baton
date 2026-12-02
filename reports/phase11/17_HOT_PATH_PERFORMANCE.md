# Hot-path performance

Machine: 2 vCPU Intel Xeon @ 2.30 GHz (shared VM), 7 GiB RAM, go1.24.7. Baseline worktree `3c363a7` and head run interleaved, 6 rounds × 500 iterations (`evidence/perf_raw.txt`, `performance_summary.json`).

| Benchmark (in-process unless noted) | base median | head median | allocs/op base → head | B/op base → head | paired ratio min/med/max |
|---|---:|---:|---|---|---|
| GatewayNoTools (loopback HTTP) | 58.5 µs | 63.8 µs | 241 → 241 | 17,408 → 17,574 | 0.62 / 1.10 / 1.44 |
| GatewayTools (loopback HTTP) | 91.2 µs | 85.1 µs | 425 → 425 | 31,017 → 31,162 | 0.86 / 0.99 / 1.15 |
| MASI_A_Disabled_NonStream | 51.2 µs | 55.0 µs | 446 → 446 | 40,380 → 40,562 | 0.65 / 1.06 / 1.30 |
| MASI_A_Disabled_Stream | 53.6 µs | 54.6 µs | 484 → 484 | 44,104 → 44,289 | 0.77 / 1.00 / 1.56 |
| MASI_D_Applied_NonStream | 90.5 µs | 84.5 µs | 853 → 853 | 64,820 → 65,002 | 0.78 / 1.03 / 1.13 |
| P11 AgentLong (46 KB), context off | 764 µs | 746 µs | 1,056 → 1,056 | 580,414 → 580,594 | 0.89 / 1.01 / 1.20 |
| P11 AgentLong, context observe (10 rounds × 1,500) | 753 µs | 811 µs | 1,074 → 1,088 | 581,897 → 584,632 | 0.89 / 1.10 / 1.22 |

**Reading:** allocations are identical on every ordinary path; +~180 B/op comes from the larger admission/context structs. Timing differences are within this VM's run-to-run spread (paired ratios straddle 1.0). The observe path at head does more work (new headers, +14 allocs); a CPU profile attributes **~1.2%** of request CPU (~9 µs) to the whole Phase 11 hook, so the median delta above is mostly noise and GC variance.

**Profile of a 46 KB agent request (head, observe):** `DecodeOpenAIChatRequest` 36%, `ToAgentIR` 31% (per-message `RawMessage` content re-validated by `encoding/json.checkValid`), GC 11–19%. Gateway preparation grows ~13 µs/KB (soak B: 2.1 ms p50 below 256 KiB, 12.8 ms at 768–1024 KiB). These are the largest remaining gateway costs and the top performance backlog items (single-pass decode; incremental history reuse).

**MASI overhead:** historical preflight figures (54/92 µs) were not re-measured in isolation; the MASI benchmarks above show disabled ~51–55 µs and applied ~85–91 µs on this machine, consistent in shape with the historical numbers. No simplification of the MASI transform was attempted this phase.

**Phase 11 primitives:** `Pool.Select` 99–163 ns, 0 allocs; `ShapeOf` ~5 µs per 150 KB (30 GB/s; 0 allocs); `Table.Update` ~350 ns contended, 0 allocs.

Streaming TTFT/ITL with real engines: not measured (no GPU). Binary +64 KiB (+0.5%).
