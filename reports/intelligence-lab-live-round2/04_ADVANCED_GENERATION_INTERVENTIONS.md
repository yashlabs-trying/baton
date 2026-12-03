# Advanced generation interventions

## Screening (24 paired JSON-artifact tasks)
| Variant | Success | Tokens | Calls |
|---|---:|---:|---:|
| Direct | 7/24 | 100,898 | 68 |
| Original reminder | 11/24 | 99,856 | 70 |
| Minimal reminder | 10/24 | 98,927 | 69 |
| Precise distinction | 9/24 | 95,265 | 63 |
| Parameter-level reminder | 11/24 | 115,711 | 71 |
| Python-literal normalization | 8/24 | 100,905 | 68 |

- Minimal and precise reminders reduce tokens but do not beat the original success count.
- Parameter placement is no better and costs more tokens.
- None of these variants is an independently replicated improvement.
- The negative Stage C result is the controlling evidence.
