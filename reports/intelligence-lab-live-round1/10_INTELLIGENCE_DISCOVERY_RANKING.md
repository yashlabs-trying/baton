# Intelligence discovery ranking

| Rank | Mechanism | Result | Classification |
|---:|---|---|---|
| 1 | JSON reminder in `write_file` description | 11/24 vs 7/24; 5 wins/1 loss; 9,077 vs 13,846 tokens/success | PROMISING SCREENING |
| 2 | Lexical prune k=8 + restore | 4/4 vs 2/4 on lc; 14,981 vs 26,172 tokens/success | PROMISING SCREENING (4 tasks) |
| 3 | Oracle subset | 4/4 vs 2/4; 1,634 tokens/success | DIAGNOSTIC UPPER BOUND |
| 4 | Python-literal normalization | 8/24 vs 7/24; 1 win/0 loss; zero extra calls | PROMISING SCREENING (weak) |
| 5 | Native guided JSON | 6/8 semantic both; structural saturation | NO MEASURABLE BENEFIT |
| 6 | Typed JSON tool | 8/24 vs 7/24; 7 wins/6 losses; +26k tokens | NO MEASURABLE BENEFIT |
| 7 | Completion contract | 8/28 both; +31k tokens; 9 triggers no rescue | NEGATIVE ECONOMICS |
| 8 | Compact schemas | 3/4 vs 2/4; tokens/success worse | NO MEASURABLE BENEFIT |
| 9 | Failure-conditioned MASI | 8/28 parity | NO FRESH BENEFIT |
| 10 | Baton/LiteLLM transparent | 8/28 parity after auth correction | NO INTELLIGENCE DIFFERENCE |

**No mechanism is production-ready.** JSON reminder and pruning are the only candidates worth a larger independent replication. The historical MASI effect remains separate and narrow.
