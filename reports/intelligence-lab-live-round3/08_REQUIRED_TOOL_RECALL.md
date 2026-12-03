# Required tool recall

Offline evaluation against the frozen generalization cohort (required-tool metadata never used by the selector):

| K | All-required recall |
|---:|---:|
| 2 | 78.3% |
| 4 | 96.7% |
| 6 | 98.3% |
| 8 | 100% |
| 12 | 100% |

By family: k2 multistep 60%, similar 70%, ambiguous 90%, long-horizon 90%, cross-app 100%. k8 was 100% in all five families.
The frozen k8 policy is recall-safe on this cohort but its task success remained 2/60; recall is necessary, not sufficient.
