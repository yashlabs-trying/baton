# Competitive comparison: LiteLLM (local)

LiteLLM 1.112.0 (pip, local venv), `litellm --config ... --num_workers 1`, same mock upstream, master key set (it
refuses to start without one). Same harness and payloads. Peak RSS is the running maximum of one long-lived process
across the whole sweep, so it carries over from earlier, heavier cells and is indicative only. Clean per-cell Baton
memory is in report 10.

| size | c | LiteLLM p50 | Baton P13 p50 | LiteLLM / Baton | LiteLLM peak RSS MiB | Baton peak RSS MiB |
|---|---:|---:|---:|---:|---:|---:|
| 1KiB | 1 | 13.34 ms | 0.43 ms | 31.2x | 530 | 19 |
| 1KiB | 8 | 108 ms | 1.22 ms | 88.0x | 530 | 19 |
| 10KiB | 1 | 15.20 ms | 0.51 ms | 29.6x | 589 | 126 |
| 10KiB | 8 | 107 ms | 1.92 ms | 55.6x | 589 | 33 |
| 100KiB | 1 | 15.87 ms | 1.54 ms | 10.3x | 643 | 151 |
| 100KiB | 8 | 124 ms | 8.11 ms | 15.3x | 643 | 41 |
| 1MiB | 1 | 32.30 ms | 8.50 ms | 3.8x | 838 | 938 |
| 1MiB | 8 | 304 ms | 29.99 ms | 10.1x | 838 | 102 |
| 4MiB | 1 | 107 ms | 24.44 ms | 4.4x | 1677 | 1053 |
| 4MiB | 8 | 808 ms | 101 ms | 8.0x | 1676 | 180 |
| 8MiB | 1 | 164 ms | 44.70 ms | 3.7x | 2531 | 579 |
| 8MiB | 8 | 1,217 ms | 194 ms | 6.3x | 2516 | 325 |
| 16MiB | 1 | 333 ms | 90.49 ms | 3.7x | 3538 | 1626 |
| 16MiB | 8 | 2,464 ms | 404 ms | 6.1x | 3523 | 543 |
| 32MiB | 1 | 606 ms | 176 ms | 3.4x | 3514 | 220 |
| 32MiB | 8 | 5,088 ms | 753 ms | 6.8x | 3042 | 1023 |

Notes: at 32 MiB c=1 the previous Baton build (644 ms) was slower than LiteLLM (606 ms); Phase 13 measured 176 ms. This is a one-worker
local comparison on 2 vCPUs, not a tuned production deployment of either system.

Schema behaviour (source inspection, litellm `b75475d2b6c6`): LiteLLM's Gemini path drops non-string enums, a silent
semantic weakening that Baton refuses, and uses `parametersJsonSchema` for root unions.
