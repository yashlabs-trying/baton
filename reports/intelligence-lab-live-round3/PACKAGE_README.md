# Baton Intelligence Lab ? Round 3 Final Frontier

- Worktree: `C:\Users\yashs\baton-intelligence-lab-round3`
- Branch: `research/intelligence-frontier-round3`
- Preserved base: Round 2 `1d42a12` / `intelligence-lab-live-round2`
- Runtime: RTX 2000 Ada 16 GB, driver 595.91.07, CUDA 13.2, vLLM 0.10.2, Qwen2.5-7B-Instruct-AWQ, 16,384 context, Hermes
- GPU observed: 11:40?12:34 UTC (54.4 min); services stopped; **termination not confirmed**
- AICredits/Composio: **INR 0**; no hosted or external-account work
- Sealed 42-task holdout: **untouched**

## Results
- **Frozen lexical k8 did not generalize** to a constructed 60-task ambiguous/multi-step cohort: Direct **1/60**, k8 **2/60**, oracle **11/60**, k2 **4/60**. Even privileged oracle selection left 49/60 unsolved: model/tool orchestration is the floor.
- **Required-tool recall:** k2 78.3%, k4 96.7%, k6 98.3%, k8 100%, k12 100%.
- **Shortlist on homogeneous lookup confirmation (24 tasks):** k2 24/24 at **3,850 tokens/success**, k4 7,072, k6 8,473, k8 10,501, k12 16,610; oracle 1,696; full catalog 31,895.
  - k2 is not safe universally; k4/k6 still lose some multi-step recall. **No new K policy was frozen.**
- **Guided JSON independently replicated:** ordinary **0/24 raw valid, 0/24 semantic**; guided **23/24 valid, 20/24 semantic**. Four semantic/shape failures remain; tokens 1,572 vs 1,836.
- **Selective restoration, dependency expansion, cross-model, cache/compute and combined Baton arms: NOT TESTED.**
- **Final research policy:** preserve `round2_large_catalog_lexical_prune_v1`; do not promote k2/k4/k6 or guided JSON to production. No production integration.

## Contents
- `reports/`: 00?23 final reports and raw run directories.
- `evidence/`: machine-readable results, recall, guided replication, regressions, policy and resource manifests.
- `harness/`: lab harness, task generator inputs, configs and plans.
- `final-policy/`: frozen policy and production-integration proposal.
- `baton-intelligence-lab-live-round3.bundle`.

## Reproduction
Recreate the prepared lab, use the Round 3 authorization/plan, and keep the sealed holdout closed. Do not execute external enterprise or hosted models without separate authorization. See report 22 for the sealed qualification plan.

No credentials are included.
