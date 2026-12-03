# Tool catalog intelligence

The large-catalog (`lc`) family had four screening tasks and a large tool catalog. Results:

| Condition | Success | Tokens | Calls | Tokens/success |
|---|---:|---:|---:|---:|
| Direct full catalog | 2/4 | 52,344 | 8 | 26,172 |
| Compact schema annotations | 3/4 | 89,859 | 10 | 29,953 |
| Lexical prune k=8 + restore | 4/4 | 59,925 | 12 | 14,981 |
| Oracle sufficient subset (diagnostic) | 4/4 | 6,535 | 12 | 1,634 |

- Lexical pruning gave **+50 pp** and reduced tokens/success by about 43% versus the four-task baseline, but it uses 12 physical calls versus 8 because all four tasks needed a restore or extra action.
- Oracle subset is a **diagnostic upper bound only**; it is not a deployable policy.
- Compact annotation removal did **not** reduce tokens/success in this cohort (29,953 vs 26,172) and increased calls; do not promote it.
- These are four tasks, one repeat. Required-tool recall across unseen tasks is unresolved. Full-catalog fallback behaviour must be tested before any production claim.
- Real Composio execution was not attempted; the schemas were local fixtures and no external account was connected.

**Classification: lexical pruning = PROMISING SCREENING RESULT; compact schemas = NO MEASURABLE BENEFIT in this screen.**
