# Gateway performance analysis

## Matched local results (WSL2, shared host, medians of 2)

| Workload | Minimal Go | LiteLLM 1.111.1 | Phase 6.6 | Unified default | Unified route |
|---|---:|---:|---:|---:|---:|
| 1 KiB p50 | 0.61 ms | 20.2 ms | 0.72 ms | 0.82 ms | 0.81 ms |
| 100 KiB p50 | 1.78 ms | 19.3 ms | 2.89 ms | 3.22 ms | 2.77 ms |
| 1 MiB p50 | 10.9 ms | 29.4 ms | 20.2 ms | 19.1 ms | 15.9 ms |
| 4 MiB p50 | 30.5 ms | 54.1 ms | 62.0 ms | 64.5 ms | 52.3 ms |
| c=64 p50 | 9.45 ms | 962 ms | 7.25 ms | 8.04 ms | 7.05 ms |
| c=64 goodput | 6074/s | 64/s | 7859/s | 6808/s | 7975/s |

The apparent unified advantage at 4 MiB and c=64 is not stable enough to claim;
the host is shared and 2 repetitions are used. The stable claims are:
LiteLLM is far slower/larger, and unified is not materially slower than 6.6.

## Matched Go microbenchmark

| Benchmark | 6.6 median | unified median | allocations |
|---|---:|---:|---:|
| No tools | 377.8 ?s | 343.6 ?s | 225 -> 226/227 |
| Tools | 491.4 ?s | 466.8 ?s | 404 -> 406 |

Interpretation: no material regression; +1?2 allocations. Do not call the
apparent 5?9% improvement a win.

## Component costs

- 4 MiB trusted compat prepare: 0.61?0.64 ms, 6.4 GB/s, 14 allocs.
- 4 MiB Groq splice: 2.4?2.8 ms, 0.16?0.23 MB.
- 4 MiB full decode/re-encode: ~60 ms, 20?26 MB.
- 8 MiB splice: 4.1?5.0 ms, 0.34?0.42 MB after buffer-pool cutoff fix.
- Provider lookup: 15?25 ns, zero allocations.
- Stream passthrough: ~0.2 ?s/event in isolated benchmark.

## Overload

At 10,000 rps open loop for 5 s: minimal Go 34,328 all-200; unified default
18,170 200 + 29,985 503; route 15,960 200 + 34,002 503. Baton rejects admission
with typed 503 rather than unbounded queueing.

## Honest limits

WSL loopback and a shared laptop inflate variance; p95/p99 tails include host
scheduling. Absolute values are not portable. Provider-hosted latency is absent
by design (mocks only).
