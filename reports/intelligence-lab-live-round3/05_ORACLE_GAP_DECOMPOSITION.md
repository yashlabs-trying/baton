# Oracle gap decomposition

## Generalization cohort
| Arm | Success | Tokens | Calls | Tokens/success |
|---|---:|---:|---:|---:|
| Direct | 1/60 | 614,410 | 158 | 614,410.0 |
| Lexical k8 | 2/60 | 451,680 | 171 | 225,840.0 |
| k2 | 4/60 | 212,897 | 191 | 53,224.2 |
| Oracle | 11/60 | 147,218 | 210 | 13,383.5 |

- Even oracle selection did not reach 50% success; the remaining gap is mostly model/tool orchestration and task difficulty, not catalog tokens alone.
- On the homogeneous Round 2 confirmation cohort, the gap is more interpretable: full 31,895, k8 10,501, k2 3,850, oracle 1,696 tokens/success. k2 closes most token distance but loses required-tool recall on multi-step tasks.
