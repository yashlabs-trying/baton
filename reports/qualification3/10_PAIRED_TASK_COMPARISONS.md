# Paired task comparisons

Source: frozen Q2 (`evidence/analysis/pairwise_tests.json`), exact McNemar.

| Comparison | Both | A only | B only | Neither | Delta pp | p |
|---|---:|---:|---:|---:|---:|---:|
| Baton native vs direct native | 52 | 0 | 0 | 108 | 0.0 | ? |
| LiteLLM vs direct native | 49 | 33 | 3 | 75 | +18.75 | 2.3e-7 |
| LiteLLM vs Baton native | 49 | 33 | 3 | 75 | +18.75 | 2.3e-7 |
| Baton raw vs Baton native | 52 | 26 | 0 | 82 | +16.25 | 3.0e-8 |
| Baton raw vs direct raw | 51 | 27 | 1 | 81 | +16.25 | 2.2e-7 |
| Direct raw vs direct native | 46 | 6 | 6 | 102 | 0.0 | 1.0 |
| Repair vs no-repair | 78 | 0 | 0 | 82 | 0.0 | ? |

## Interpretation

- Native parity is exact, not merely equal aggregate.
- Raw advantage is replicated but not causally isolated: the direct-raw control
  used object history, while an 80-task encoded-history ablation scores higher.
- Repair is a no-op on this corpus.
- LiteLLM's +18.75 pp vs native is real in this sample; its mechanism is the
  subject of 11/14 and is not yet resolved.

## Statistics caveats

Q2 is development-visible. These are not fresh Q3 evidence. No equivalence is
claimed from the 0.0 delta; it is exact task-level parity in this sample.
