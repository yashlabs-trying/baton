# 14 Context and token optimization

Measured on the 13.6 fresh trajectories. Data: `evidence/context_optimization_results.jsonl`; tool: `tools/phase13_7/context/analyze.py`. Characters are converted at 4 per token, and tool outputs are the runner's 1,000-character copies, so these are lower bounds.

| Arm | Prompt tokens | Tool schemas re-sent | Unused-tool schemas | Observation masking, keep latest 1 |
|---|---:|---:|---:|---:|
| Direct | 79,875 | ~39% | ~18% | ~3.3% |
| Baton-MASI | 70,637 | ~39% | ~18% | ~2.5% |

**Conclusions:**
- On this workload the re-sent tool catalog dominates. vLLM's prefix cache absorbs most of its compute (1,184 of about 1,190 tokens hit on repeats), but hosted providers bill it.
- Observation masking is small here because the tasks are short. The published evidence is stronger for long agent runs.
- Baton does not prune tools or mask observations silently. Both change what the model sees, so they need a **client-authorized context contract**: the client declares the allowed tool subset or masking policy per conversation. Without one, Baton forwards the context unchanged.
- **Cache awareness:** any such decision must be fixed for the whole conversation. Changing the tools block mid-conversation invalidates the cached prefix.

**Status:** measured, not implemented. Arms and endpoints are in the live bundle for a later phase. No savings are claimed.
