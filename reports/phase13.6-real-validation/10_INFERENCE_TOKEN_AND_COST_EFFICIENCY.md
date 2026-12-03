# Inference token and cost efficiency

| Workload | Arm | Success | Tokens/success | Cost/success |
|---|---|---:|---:|---:|
| Historical 16 | Direct | 1/16 | 10,455 | GPU rental not attributable |
| Historical 16 | Baton-MASI | 15/16 | 704 | GPU rental not attributable |
| Fresh 27 | Direct | 10/27 | 7,987.5 | GPU rental not attributable |
| Fresh 27 | Baton-MASI | 7/27 | 10,091 | GPU rental not attributable |
| Hosted 8 tasks | Direct | 7/8 | 3,031 | aggregate only |
| Hosted 8 tasks | LiteLLM | 6/8 | 3,942 | aggregate only |
| Hosted 8 tasks | Baton | 7/8 | 2,885 | aggregate only |

- Historical economics are strong because the success rate changes from 1/16 to 15/16; this is not a fair estimate for arbitrary tasks.
- Fresh economics are worse for Baton: more completion tokens and fewer successes.
- Hosted actual expenditure was â‚¹1.317184 for all 24 hosted runs; per-arm cost was not separable in the AICredits account. Per-success hosted figures are token efficiency, not billed monetary cost.
- Failed trajectories are included. Undefined metrics are left undefined, never zero.
- GPU rental minutes (55.3) are not GPU compute time; per-task GPU time was not attributable.

