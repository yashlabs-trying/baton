# Actual inference economics

## Stage C exact replication
| Condition | Tasks | Success | Tokens | Calls | Tokens/success |
|---|---:|---:|---:|---:|---:|
| Direct | 84 | 9 | 271,318 | 246 | 30,146 |
| JSON reminder | 72 | 3 | 198,612 | 180 | 66,204 |
| Normalization | 72 | 9 | 244,164 | 207 | 27,129 |
| Lexical prune (lc) | 12 | 3 | 108,057 | 33 | 36,019 |

## Confirmed catalog cohort (24 tasks)
| Condition | Success | Tokens | Calls | Tokens/success |
|---|---:|---:|---:|---:|
| Direct | 15/24 | 478,419 | 54 | 31,895 |
| Lexical prune | 24/24 | 252,020 | 72 | 10,501 |
| Field prune | 23/24 | 377,935 | 71 | 16,432 |
| Token-budget | 24/24 | 478,302 | 72 | 19,929 |
| Oracle (diagnostic) | 24/24 | 40,705 | 72 | 1,696 |

- The confirmed catalog policy reduces tokens per verified success by **67.1%** vs Direct and adds only 18 calls overall because of restore/extra turns.
- JSON reminder reduces tokens per success only by failing faster; it is not an efficiency win.
- Normalization is token-neutral and saves no calls in aggregate; its value is narrow recovery.
- Round 2 physical calls across all experiments: **2,125** (including 16 constrained-generation probes); AICredits/Composio: **INR 0**; GPU observed **63.35 min**, cost unavailable.
