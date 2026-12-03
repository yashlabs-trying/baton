# Direct vs LiteLLM vs Baton

### Historical 16-task causal partition

| Arm | Success | Tokens in+out | Tokens/success | Turns | Tool calls | Wall s | Gateway errors |
|---|---:|---:|---:|---:|---:|---:|---:|
| hist_baton_masi | 15/16 (93.8%) | 10564+1342 | 704.2666666666667 | 32 | 16 | 68.7 | 1 |
| hist_baton_off | 1/16 (6.2%) | 10778+1284 | 10778.0 | 32 | 16 | 70.5 | 2 |
| hist_direct | 1/16 (6.2%) | 10455+1235 | 10455.0 | 31 | 15 | 72.1 | 2 |
| hist_litellm | 1/16 (6.2%) | 11883+1392 | 11883.0 | 33 | 17 | 86.9 | 0 |

- Direct vs Baton-MASI: Baton wins **15**, Direct wins **1**, both-success **0**, both-failure **0**.
- LiteLLM vs Baton-MASI: Baton wins **15**, LiteLLM wins **1**.
- Baton-off vs Baton-MASI: Baton wins **15**, Baton-off wins **1**.
- The historical effect is reproducible on the fully integrated candidate and is caused by the MASI schema representation, because Baton-off and both non-MASI paths fail the same literal-escaping task family.
- On the fresh block the direction reverses: Direct/LiteLLM 10/27 vs Baton 7/27. The historical effect is real but **does not generalize** to the tested fresh set.
- LiteLLM's task outputs were byte-for-byte equivalent to Direct on this runner; no LiteLLM-specific intelligence effect was observed.
