# Combined intelligence experiments

24 large-catalog tasks, one repeat:

| Policy | Success | Tokens | Tokens/success | Calls |
|---|---:|---:|---:|---:|
| Direct | 10/24 | 217,635 | 21,763.5 | 44 |
| Lexical prune | 23/24 | 248,335 | 10,797.2 | 71 |
| Field prune | 22/24 | 356,358 | 16,198.1 | 70 |
| JSON reminder | 9/24 | 189,803 | 21,089.2 | 43 |
| JSON + lexical | 23/24 | 241,416 | 10,496.3 | 70 |
| JSON + field | 21/24 | 347,705 | 16,557.4 | 67 |

- No additive gain: lexical alone 23/24; adding JSON 23/24 but one regression (N_lc00). JSON alone 9/24.
- The JSON reminder is not a tool-catalog intervention and should not be activated on catalog-only requests.
- The strongest combined policy remains lexical pruning alone; normalization is a separate artifact-surface mechanism.
