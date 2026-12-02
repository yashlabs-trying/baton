# Final qualification verdict

**Causal: BIDIRECTIONAL CAUSAL MECHANISM CONFIRMED for the tested Qwen/vLLM historical runtime. Intelligence: NARROW TASK-SPECIFIC IMPROVEMENT. Efficiency: clear historical gain, fresh inconclusive. Safety: PASS WITH CONDITIONS. Competitive: INCONCLUSIVE. Profile: REMAIN DISABLED. Championship: DO NOT INITIATE.**

Live historical: A 2/16, D 2/16, E 15/16, F 15/16. A/F and D/E each +81.25 pp on paired tasks; E/F normalized inputs equal 16/16 and outcomes both 15/16. Production MASI applied 16/16 without a workaround. Fresh first 16: D 7/16 vs E 8/16; not significant. Escape/general 0/16 both.

Native prefix caching: 1,760/1,773 cached tokens on a repeated prompt; 2.33 s → 0.82 s. Baton preserved 1,216 cached tokens on a repeated prefix. Real multi-replica routing was NOT TESTED. Hosted Direct/Baton tool calls: 15/15 exact pairs across five models. Composio: 1,000 schemas, 0 connected accounts; external workflows BLOCKED.

GPU observed 34.12 min; service memory stopped at 1 MiB; **pod termination not confirmed**. AICredits actual delta ₹0.301566; no paid Composio. GPU provider cost is not available. No LiteLLM/Bifrost comparison, concurrency, soak or live cache-salt enforcement was completed. The candidate is not ready for the championship.
