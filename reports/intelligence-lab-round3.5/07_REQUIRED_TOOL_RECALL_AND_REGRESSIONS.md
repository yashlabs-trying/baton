# Required-tool recall and regressions

Offline required-tool recall on the 60-task cohort:

| K | All-required recall |
|---:|---:|
| 2 | 78.3% |
| 4 | 96.7% |
| 6 | 98.3% |
| 8 | 100% |
| 12 | 100% |

- k8 preserved 100% recall; k2 failed 21.7% overall and 40% of multi-step tasks.
- Strong-model pruning showed no success regression on the 12-task confirmation cohort.
- The adaptive rule produced no improvement and no observed regression on the confirmation; on the diverse cohort it remained at the model floor.
- No restoration-specific regression was measured because selective restoration was not run.
