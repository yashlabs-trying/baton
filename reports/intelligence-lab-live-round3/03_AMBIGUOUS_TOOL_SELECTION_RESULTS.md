# Ambiguous tool-selection results

| Arm | Success | Tokens | Calls |
|---|---:|---:|---:|
| Direct full catalog | 1/60 | 614,410 | 158 |
| Frozen lexical k8 | 2/60 | 451,680 | 171 |
| Oracle subset | 11/60 | 147,218 | 210 |
| k2 shortlist | 4/60 | 212,897 | 191 |

- Ambiguous and similar families were **0/10** in all arms; the model did not reliably execute the intended lookup/write even with the oracle tool list.
- The k8 policy produced **2 wins, 1 loss** vs Direct (p=1.0); not a generalization success.
- The oracle produced **11 wins, 1 loss** (p=0.0063), showing headroom but also that 49/60 tasks remained unsolved with privileged tools. This is a model/orchestration floor.
- Do not interpret k8's 100% offline required-tool recall as solved task intelligence; selection availability is not enough.
