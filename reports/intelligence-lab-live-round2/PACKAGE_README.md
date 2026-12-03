# Baton Intelligence Lab ? Round 2

- Worktree: `C:\Users\yashs\baton-intelligence-lab-round2`
- Branch: `research/intelligence-discovery-round2`
- Base/tag: Round 1 `c6e96a8` / `intelligence-lab-live-round1`
- Runtime: RTX A5000 24 GB, driver 595.112.07, CUDA 13.2, vLLM 0.10.2, Qwen2.5-7B-Instruct-AWQ (AWQ 4-bit, Hermes, 16,384 context)
- GPU observed: 10:09?11:12 UTC (63.35 min); services stopped; **termination not confirmed**
- AICredits/Composio spend: **INR 0**; no hosted/cross-model run; no external account execution
- Sealed 42-task holdout: **untouched**

## Headline
The dominant result is **large-catalog tool pruning with restoration**:
- discovery: 24/24 vs 10/24; 10,594 vs 21,764 tokens/success
- independent confirmation: 24/24 vs 15/24; 10,501 vs 31,895 tokens/success (-67.1%), 3.0 vs 3.6 calls/success
- diagnostic oracle: 1,696 tokens/success (not deployable)

JSON reminder **failed exact Stage C replication**: 3/72 vs 6/72, 0 wins/3 losses. Python-literal normalization replicated narrowly: 3 wins/0 losses, all R_dp01. Targeted guided JSON produced 7/8 valid+semantic vs 0/8 raw valid ordinary (one transient API error). Combined JSON+pruning gave no additive gain and one regression. Cross-model, dependency expansion and cache computation were not tested.

## Contents
- `reports/`: 23 required reports.
- `evidence/`: machine-readable results, trajectories, paired statistics, frozen policy, manifests.
- `harness/`: research harness, interventions, configs and plans.
- `baton-intelligence-lab-live-round2.bundle`: full branch history.

No credentials are included. Do not open the sealed holdout. The frozen policy is research-only, not production.
