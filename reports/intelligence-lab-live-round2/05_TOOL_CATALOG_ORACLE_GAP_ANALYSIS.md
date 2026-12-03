# Tool-catalog oracle gap analysis

Independent confirmation cohort, 24 large-catalog lookup tasks, catalogs 25/50/75 tools.

| Condition | Success | Tokens | Calls | Tokens/success | Calls/success |
|---|---:|---:|---:|---:|---:|
| Direct full catalog | 15/24 | 478,419 | 54 | 31,894.6 | 3.60 |
| Lexical prune k=8 + restore | 24/24 | 252,020 | 72 | 10,500.8 | 3.00 |
| Oracle sufficient subset | 24/24 | 40,705 | 72 | 1,696.0 | 3.00 |

- The oracle gap is largely **prompt-catalog token expenditure** and decision simplification: oracle uses about 6.2x fewer tokens per success than lexical pruning and 18.8x fewer than full catalog on this cohort.
- Physical calls are essentially equal (3.0 per success); the dominant difference is prompt context, not extra model turns.
- This is a **retrieval-quality opportunity**, not a claim that a deployable selector can reach oracle performance.
- The oracle has privileged `oracle_tools`; it is diagnostic only.
