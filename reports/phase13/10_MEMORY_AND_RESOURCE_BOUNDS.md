# Memory and resource bounds

Fresh gateway process per cell, so peak RSS is not inherited from earlier cells. RSS in MiB: idle after start, peak
during the 5 s cell, and 3 s after the cell.

| target | size | c | n | errors | idle | peak | after 3 s | p50 ms |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| baton_prev | 1MiB | 1 | 227 | 0 | 11.2 | 24.7 | 21.6 | 20.9 |
| baton_p13_final | 1MiB | 1 | 663 | 0 | 11.4 | 19.6 | 17.5 | 7.0 |
| baton_prev | 1MiB | 8 | 491 | 0 | 11.3 | 76.2 | 52.9 | 78.2 |
| baton_p13_final | 1MiB | 8 | 1432 | 0 | 11.4 | 53.3 | 26.3 | 26.1 |
| baton_prev | 8MiB | 1 | 32 | 0 | 11.4 | 78.0 | 74.0 | 158.8 |
| baton_p13_final | 8MiB | 1 | 115 | 0 | 11.5 | 50.2 | 40.2 | 41.5 |
| baton_prev | 8MiB | 8 | 76 | 0 | 11.3 | 428.7 | 270.2 | 529.0 |
| baton_p13_final | 8MiB | 8 | 222 | 0 | 11.5 | 278.2 | 237.4 | 175.3 |
| baton_prev | 32MiB | 1 | 10 | 0 | 11.3 | 284.5 | 264.5 | 588.4 |
| baton_p13_final | 32MiB | 1 | 32 | 0 | 11.4 | 152.9 | 148.4 | 155.1 |
| baton_prev | 32MiB | 8 | 23 | 0 | 11.3 | 1669.5 | 1357.9 | 2196.1 |
| baton_p13_final | 32MiB | 8 | 59 | 0 | 11.5 | 1028.9 | 588.3 | 708.7 |
| baton_prev | 8MiB | 64 | 112 | 0 | 11.3 | 2582.0 | 2211.7 | 3841.2 |
| baton_p13_final | 8MiB | 64 | 259 | 0 | 11.4 | 1736.4 | 1585.9 | 1332.4 |
| baton_p13_final_budget256 | 8MiB | 64 | 214 | 530 | 11.5 | 968.4 | 826.0 | 876.4 |

`baton_p13_final_budget256` is the same binary with `server.max_inflight_body_bytes: 268435456` under an 8 MiB x 64
load (512 MiB of demand). With the budget, 530 requests were refused with 503 and peak RSS was 968 MiB, against 1736 MiB without it. The budget counts request bodies only. Total per-request memory (IR strings, decode, forwarding, GC headroom) peaked at 3.8x the 256 MiB body budget, so operators should size the budget at roughly a quarter of the memory they can spare, and pair it with GOMEMLIMIT. Charging a per-request processing multiple is a deferred refinement.

Go returns freed heap to the OS lazily (background scavenger), so RSS after a burst decays slowly; see the after-3 s
column. Operators who need hard RSS ceilings should set GOMEMLIMIT together with the body budget (OPP-18, deferred).
