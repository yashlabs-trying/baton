# Executive verdict

**Causal: BIDIRECTIONAL CAUSAL MECHANISM CONFIRMED for the tested historical Qwen runtime. Intelligence: NARROW TASK-SPECIFIC IMPROVEMENT. Efficiency: strong historical, fresh inconclusive. Gateway: BATON ADVANTAGE in local HTTP measurements. Competitive: agent head-to-head INCONCLUSIVE. Profile: REMAIN DISABLED. Championship: DO NOT INITIATE.**

Live GPU historical 16: A 2/16, D 2/16, E 15/16, F 15/16. A/F and D/E each had 14 transformed wins, 1 loss, 1 tie-success. Production MASI activated 16/16 without a qualification workaround; E/F normalized inputs equal 16/16. Fresh 16: D 7/16, E 8/16 (E +2 wins, D +1, 6 ties-success, 7 ties-failure; not significant). Escape/general: 0/16 both.

Native prefix caching: 1,760/1,773 cached tokens on a repeated prompt; 2.33 s ? 0.82 s. Baton preserved 1,216 cached tokens on a repeated prefix. No multi-replica routing test.

Local head-to-head with a deterministic upstream: at 1 KiB, direct 0.89 ms p50, Baton 1.34 ms, LiteLLM 18.32 ms; at 1 MiB, 9.85 / 23.74 / 29.40 ms. At 500 concurrency: Baton 687 rps p95 111 ms vs LiteLLM 65 rps p95 6.86 s. Baton RSS ~18 MB vs LiteLLM ~587 MB. This is a local Python LiteLLM proxy, not a universal production comparison.

Hosted AICredits: 5 models, 15/15 exact Direct/Baton tool-call pairs; 24/24 hosted agent tasks across 3 models, Direct and Baton. Composio: 1,000 schemas, 82,261 tools, **0 connected accounts**; real external workflows BLOCKED. Actual hosted account delta ?1.4155; no paid Composio.

GPU: RTX A5000 24 GB, vLLM 0.10.2, Qwen2.5-7B-AWQ, template matched; measured 34.12 min, GPU memory stopped at 1 MiB. Provider billing is not exposed. **Pod termination is not confirmed ? user must terminate.**
