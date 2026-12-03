# Baton Round 3.5 ? Strong-Model Qualification

- Worktree: `C:\Users\yashs\baton-intelligence-lab-round3-5`
- Branch: `research/final-intelligence-qualification-round3.5`
- Base: Round 3 `ba178db` / `intelligence-lab-live-round3`
- Local GPU: RTX 4000 Ada 20 GB, vLLM 0.10.2, Qwen2.5-7B-AWQ, 16,384 context
- Hosted: AICredits OpenAI Chat; Gemini 3.1 Flash Lite and Qwen3-30B-A3B
- Local GPU observed: 13:37?14:07 UTC (30.4 min); services stopped; **termination not confirmed**
- AICredits actual delta: **INR 17.937144**; credits **INR 173.66**; within the INR 70 campaign cap
- Composio: **INR 0**; no connected accounts
- Sealed 42-task holdout: **untouched**

## Key results
- **Strong models escape the local floor:** Gemini sanitized **12/12**, Qwen3-30B **11/12**.
- **Gemini sanitized tokens/success:** full 14,815 ? k8 8,108 ? k2 3,363; success unchanged 12/12.
- **Qwen3-30B tokens/success:** full 54,391 ? k8 15,015 ? k2 5,458; success unchanged 11/12.
- **Unsanitized Gemini full/k8:** 0/12 and 1/12 because Composio decoy names violated provider function-name rules; k2 avoided them. This is a provider-compatibility defect, not intelligence.
- **Adaptive policy:** no gain; confirmation 24/24 at 252,020 tokens (k8 behavior); generalization 2/60.
- **k2 required recall:** 78.3% overall, 60% multi-step; not a universal policy.
- **Guided JSON:** retained Round 3 replication 23/24 valid, 20/24 semantic; not integrated/cross-model qualified.
- **Not tested:** dependency expansion, selective restoration, combined Baton, cache/compute/latency, real enterprise workflows, cross-model guided generation, sealed holdout.

## Final policy
Preserve `round2_large_catalog_lexical_prune_v1` (k8). No production integration. k2/k4/k6, adaptive heuristic, JSON reminder, completion and typed-tool mechanisms are not promoted.

No credentials are included.
