# Gateway performance — Stage C

Matched environment: WSL2 Ubuntu, Intel i5-1155G7 (8 threads), Go 1.27 Linux,
one loopback mock, sequential arms, 2 repetitions per cell. Medians reported.
The host is shared; differences below ~10–15% are not treated as reliable.

## Arms

| Arm | Meaning |
|---|---|
| A | Minimal Go byte-forward reference (`goref`) |
| B | LiteLLM 1.111.1 proxy (`hosted_vllm`) |
| C | Phase 6.6 Baton (`81d38f4`) |
| D | Unified Baton, single-backend path (provider optimizations unused) |
| E | Unified Baton, provider route through the native compatibility engine |

## Latency and goodput (non-stream unless marked)

| Workload | A | B LiteLLM | C 6.6 | D unified | E unified route |
|---|---:|---:|---:|---:|---:|
| 1 KiB p50 | 0.61 ms | 20.2 ms | 0.72 ms | 0.82 ms | 0.81 ms |
| 100 KiB p50 | 1.78 ms | 19.3 ms | 2.89 ms | 3.22 ms | 2.77 ms |
| 1 MiB p50 | 10.9 ms | 29.4 ms | 20.2 ms | 19.1 ms | 15.9 ms |
| 4 MiB p50 | 30.5 ms | 54.1 ms | 62.0 ms | 64.5 ms | 52.3 ms |
| 1 KiB stream p50 | 1.31 ms | 42.6 ms | 1.95 ms | 2.31 ms | 2.23 ms |
| c=64 p50 / ok RPS | 9.45 ms / 6074 | 962 ms / 64 | 7.25 ms / 7859 | 8.04 ms / 6808 | 7.05 ms / 7975 |

LiteLLM is 25–57× slower at small/medium bodies, does not complete useful
concurrency, and holds ~580–636 MB peak RSS versus 34–61 MB for Baton arms.

## Efficiency

| Arm | CPU ms/request (1 KiB) | CPU ms/request (c=64) | Peak RSS |
|---|---:|---:|---:|
| A | 0.50 | 0.45 | 29–49 MB |
| C 6.6 | 0.625 | 0.45 | 37–59 MB |
| D unified | 0.75 | 0.53 | 38–61 MB |
| E unified route | 0.725 | 0.48 | 34–53 MB |
| B LiteLLM | 20.2 | 14.7 | ~600 MB |

## Matched Go gateway microbenchmark (Linux, count=5 / count=3)

| Benchmark | Phase 6.6 median | Unified median | Allocs |
|---|---:|---:|---:|
| No tools | 377.8 µs | 343.6 µs | 225 → 226/227 |
| Tools | 491.4 µs | 466.8 µs | 404 → 406 |

The apparent improvement is inside host noise. The defensible claim is **no
material regression**, with **+1–2 allocations** per request.

## Compatibility engine

| Operation | 4 MiB | 8 MiB | Allocs |
|---|---:|---:|---:|
| OpenAI zero-copy prepare | 0.61–0.64 ms (6.4 GB/s) | 1.3–1.6 ms | 14 / 768 B |
| Groq rewrite + drop | 2.4–2.8 ms | 4.1–5.0 ms | 7,361; 0.34–0.42 MB at 8 MiB |
| Full decode + re-encode comparator | ~60 ms | ~60 ms | 7,417; 43–46 MB |
| Provider lookup (1/78/1000) | 15–25 ns | — | 0 |

The 4 MiB path remains bounded by ingress parse, not compatibility. The fast
path avoids ~60 ms and ~20–46 MB of transient allocation versus full re-encode.

## Overload and large bodies

At an open-loop 10,000 rps for 5 s:

| Arm | 200 | 503 | ok RPS |
|---|---:|---:|---:|
| A | 34,328 | 0 | 4,020 |
| D | 18,170 | 29,985 | 2,806 |
| E | 15,960 | 34,002 | 2,501 |

Baton rejects excess admission with 503 instead of unbounded queueing; p99 falls
because rejected requests terminate early.

## Caveats

- WSL loopback and the shared host inflate variance; absolute values are not
  portable. Relative ordering is stable across repetitions.
- CPU/RSS are process samples; LiteLLM proxy is a Python process tree.
- Linux binaries used the build-only x/sys substitution noted in Stage A.
