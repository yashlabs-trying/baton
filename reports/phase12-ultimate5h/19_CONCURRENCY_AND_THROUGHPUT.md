# Concurrency and throughput

Local small-request concurrency:

| Load | Direct | Baton | LiteLLM |
|---|---:|---:|---:|
| 128 | 822 rps, p95 53 ms | 761 rps, p95 58 ms | 60.5 rps, p95 2.18 s |
| 500 | 728 rps, p95 68 ms | 687 rps, p95 111 ms | 64.7 rps, p95 6.86 s |

All requests succeeded. No 1,000-concurrency or long overload run.
