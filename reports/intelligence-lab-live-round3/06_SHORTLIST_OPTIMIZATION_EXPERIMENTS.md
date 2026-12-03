# Shortlist optimization experiments

Round 2 confirmation cohort, 24 homogeneous large-catalog lookups:

| K | Success | Tokens | Calls | Tokens/success | Required recall (diverse cohort, offline) |
|---:|---:|---:|---:|---:|---:|
| full | 15/24 | 478,419 | 54 | 31,895 | 100% |
| 2 | 24/24 | 92,409 | 72 | 3,850 | 78.3% |
| 4 | 24/24 | 169,717 | 72 | 7,072 | 96.7% |
| 6 | 24/24 | 203,342 | 72 | 8,473 | 98.3% |
| 8 (frozen) | 24/24 | 252,020 | 72 | 10,501 | 100% |
| 12 | 24/24 | 398,644 | 72 | 16,610 | 100% |
| oracle | 24/24 | 40,705 | 72 | 1,696 | Oracle |

- k2 is the strongest efficiency variant on homogeneous lookup tasks: **3.04x fewer tokens/success than frozen k8** and **8.3x fewer than full catalog**.
- k2 is **not safe universally**: 78.3% all-required recall, 60% on multi-step; it did only 4/60 on the diverse cohort (though better than k8's 2/60).
- k4/k6 preserve higher recall but still miss some multi-step required tools.
- No adaptive confidence/K policy was validated; no new K policy is frozen.
