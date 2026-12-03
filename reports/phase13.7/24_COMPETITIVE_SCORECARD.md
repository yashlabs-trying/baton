# 24 Competitive scorecard

Machine-readable: `evidence/competitive_scorecard.json`. No live measurement was taken in 13.7, so live rows are the 13.6 numbers and new rows are local or offline.

| Dimension | Direct | LiteLLM | Baton 13.6 | Baton 13.7 | Basis |
|---|---|---|---|---|---|
| Fresh 27 tasks | 10 | 10 | MASI 7, off 8 | transparent = Direct expected (off transport-corrected 10); recover expected 10 | 13.6 live + identity / offline |
| Historical 16 tasks | 1 | 1 | MASI 15 | recover 16 expected (offline P12) | offline |
| Transport race, 2,000 req | 341 fail | 0 (hidden retries, ~1 s each) | 335 fail | **0 fail, exactly-once upstream** | real-stack reproduction |
| Unsafe duplicate inference (fixture D) | n/a | not measured | 600 | **0** | fixture |
| Gateway throughput (local) | reference | ~60 rps (13.6, 1 worker) | 13.6 | = 13.6 | local |
| 1 MiB under mixed load | n/a | n/a | 205 mean | **349 mean** | local |
| Schema oracle (191k instances, 2 dialects) | none | none | propertyNames gap | **0 disagreements** | oracle |

Baton beats LiteLLM on gateway throughput and on visible, accounted transport recovery. Matched real-workload superiority over Direct or LiteLLM is **not demonstrated**: it needs the live holdout.
