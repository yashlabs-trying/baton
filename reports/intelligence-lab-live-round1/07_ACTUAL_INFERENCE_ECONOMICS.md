# Actual inference economics

All attempted episodes, including failures, are included. `D+` conditions use Direct + the lab intervention.

| Condition | Tasks | Success | Tokens | Calls | Tokens/success | Calls/success |
|---|---:|---:|---:|---:|---:|---:|
| Direct | 28 | 8 | 110,571 | 84 | 13,821 | 10.50 |
| JSON reminder | 24 | 11 | 99,842 | 70 | 9,077 | 6.36 |
| Python-literal normalization | 24 | 8 | 96,951 | 67 | 12,119 | 8.38 |
| Typed JSON tool | 24 | 8 | 123,134 | 75 | 15,392 | 9.38 |
| Completion contract | 28 | 8 | 141,577 | 95 | 17,697 | 11.88 |
| Compact schemas (lc) | 4 | 3 | 89,859 | 10 | 29,953 | 3.33 |
| Lexical prune + restore (lc) | 4 | 4 | 59,925 | 12 | 14,981 | 3.00 |
| Oracle subset (lc) | 4 | 4 | 6,535 | 12 | 1,634 | 3.00 |

- JSON reminder is the only general-purpose condition with both a higher success count and lower tokens/calls per success. Its 95% CI still includes zero and its task sample is 24; this is screening evidence only.
- Python-literal normalization is nearly token-neutral and saved no calls in aggregate; its value is one rescued episode plus no regression.
- Completion and typed-tool conditions consumed more resources without a defensible success gain.
- The large-catalog results are four-task upper bounds; do not compare their per-success means as if they generalized.
- Hosted and Composio expenditure was zero. GPU rental time is 58.8 minutes; per-task GPU time is not attributable.
