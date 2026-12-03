# Baton Intelligence Lab ? Live Discovery Round 1

- Branch: `research/intelligence-discovery-v1`
- Head: `672ed41`
- Base: Phase 13.7 `eebf085` (candidate `7fe994b`), Stage A lab `fe2e802`
- Transport safety fix: `9846f62`
- Runtime: RTX 2000 Ada 16 GB, vLLM 0.10.2, Qwen2.5-7B-Instruct-AWQ, 16,384 context, template `cd8e9439...527f`
- GPU observed: 08:51:00?09:49:49 UTC (58.8 min); services stopped; **termination not confirmed**
- AICredits/Composio spend: **INR 0**; no external account workflow
- Sealed 42-task holdout: **untouched**

## Headline
No production-ready intelligence mechanism was established. The strongest screening signal is an explicit JSON-content reminder in the `write_file` description: **11/24 vs 7/24** (5 wins, 1 regression, p=0.219, 9,077 vs 13,846 tokens/success). Large-catalog lexical pruning with restore reached **4/4 vs 2/4** on four `lc` tasks (diagnostic oracle also 4/4). Python-literal normalization recovered one task with no regression and no extra call. Native `guided_json`, typed JSON tool, completion feedback and failure-conditioned MASI produced no defensible fresh-task gain.

## Corrected-gateway note
The first B/C/E gateway run was invalid: the adapter used an empty key and returned 401 on 84 calls. It is preserved as `invalid_gateway_auth_run.jsonl` and excluded. The corrected rerun gives Direct/LiteLLM/Baton/MASI **8/28 each**.

## Files
- `reports/00...11`: concise reports.
- `evidence/`: machine-readable rows, trajectories, summaries, authorization, runtime, rankings.
- `reports/intelligence-lab/`: unchanged Stage A offline laboratory.
- `tools/intelligence_lab/json_constrained.py`: constrained JSON probe.
- No credentials are included.

## Reproduction
Use the committed `run_live_round1.sh`, `reports/intelligence-lab-live-round1-plan.json`, the auth manifest, and the service configs. See report 01 and 11. The sealed holdout must remain closed.
