# Enterprise gateway performance

Deterministic Python mock upstream, same host, loopback; 50 sequential + 400 requests at 64 concurrency.

| Payload | Arm | Seq p50 | Seq p95 | RPS at 64 | p95 at 64 |
|---|---:|---:|---:|---:|---:|
| 1 KiB | Direct | 43.98 ms | 44.25 ms | 682.1 | 72.8 ms |
| 1 KiB | Baton | 44.00 ms | 44.91 ms | 607.5 | 133.9 ms |
| 1 KiB | LiteLLM | 56.92 ms | 62.18 ms | 62.1 | 1,046.8 ms |
| 100 KiB | Direct | 43.99 ms | 44.22 ms | 595.8 | 89.0 ms |
| 100 KiB | Baton | 44.05 ms | 47.92 ms | 483.4 | 163.2 ms |
| 100 KiB | LiteLLM | 16.64 ms | 21.07 ms | 59.1 | 1,147.4 ms |
| 1 MiB | Direct | 46.01 ms | 48.11 ms | 226.5 | 223.4 ms |
| 1 MiB | Baton | 51.89 ms | 52.71 ms | 181.5 | 392.3 ms |
| 1 MiB | LiteLLM | 23.89 ms | 25.97 ms | 43.9 | 1,496.7 ms |

- Baton's 1 KiB sequential overhead is close to Direct; at 1 MiB it adds about 6 ms. Concurrency throughput is far above one-worker LiteLLM but below Direct.
- LiteLLM's sequential 1 KiB/100 KiB result is anomalous (keepalive/upstream behavior), so do not treat it as a clean latency ranking.
- 4/8/16-32 MiB, 500/1,000 concurrency, CPU/allocs and RSS were not measured in this campaign. Phase 13 reports preserve earlier performance evidence; this is not a new extreme-scale qualification.
