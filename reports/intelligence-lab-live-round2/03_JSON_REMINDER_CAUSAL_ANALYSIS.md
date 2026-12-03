# JSON reminder causal analysis

## Exact intervention
The reminder was appended to the `write_file` tool description only; no system/user instruction was changed. The reminder makes representation requirements more salient but also adds tokens and changes the tool-selection prompt.

## Round 2 screening variants
| Variant | Success | Tokens/success | Calls/success |
|---|---:|---:|---:|
| Direct | 7/24 | 14,414 | 9.71 |
| Original reminder | 11/24 | 9,078 | 6.36 |
| Minimal reminder | 10/24 | 9,893 | 6.90 |
| Precise JSON/Python distinction | 9/24 | 10,585 | 7.00 |
| Parameter-level reminder | 11/24 | 10,519 | 6.45 |
| Python-literal normalization | 8/24 | 12,613 | 8.50 |

The screening signal is real on this cohort but is not stable on the R partition. The best screening variant (original/parameter) does not justify production: original Stage C was negative. The likely cause is task-specific attention/stop behavior, not a general formatting repair: R_lr03 stopped before the final write, and R_dp01 produced a different malformed wrapper.

**Verdict: PROMISING SCREENING ONLY; EXACT REPLICATION FAILED. Reject for production.**
