# Gateway latency and CPU

Local deterministic upstream, sequential p50/p95:

| Payload | Direct | Baton | LiteLLM |
|---|---:|---:|---:|
| 1 KiB | 0.89/2.06 ms | 1.34/2.41 ms | 18.32/25.65 ms |
| 10 KiB | 1.06/2.22 | 1.90/3.28 | 17.03/22.59 |
| 100 KiB | 1.67/3.39 | 4.03/6.85 | 17.80/22.53 |
| 1 MiB | 9.85/13.14 | 23.74/27.88 | 29.40/43.10 |

RSS during test: Baton ~18.1 MB, LiteLLM ~587 MB, mock ~14.5 MB. LiteLLM is a local one-worker Python proxy, so this is not a universal production comparison.
