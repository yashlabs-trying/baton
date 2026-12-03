# Exact Stage C replication

Preregistered replication on the 28-task R partition, three repeats, exact Round 1 interventions.

| Condition | Units | Baseline success | Candidate success | Wins | Losses | Candidate tokens | Baseline tokens |
|---|---:|---:|---:|---:|---:|---:|---:|
| JSON reminder | 72 | 6 | 3 | 0 | 3 | 198612 | 244138 |
| Python-literal normalization | 72 | 6 | 9 | 3 | 0 | 244164 | 244138 |
| Lexical prune k=8 + restore | 12 | 0 | 3 | 3 | 0 | 108057 | 60117 |

- The JSON reminder **failed replication**: the same R_lr03 regression occurred in all three repeats (read app.log, then stopped without writing answer.json); R_dp01 produced a malformed `[&#34;regions&#34;: ...]` wrapper instead of JSON.
- Normalization recovered R_dp01 in all three repeats; no losses; one task family only.
- Lexical pruning recovered R_lc01 in all three repeats; no losses; only four lc tasks.
- Equal aggregate success is not statistical equivalence; the paired CIs are in `paired_statistics.json`.
