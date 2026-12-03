# 07 Why MASI did not generalize

**What MASI fixes.** Qwen2.5-7B-AWQ with the Hermes template sometimes writes code into a string argument using doubled escapes. A literal backslash-n ends up in the file, producing `SyntaxError: unexpected character after line continuation character`. With the root `additionalProperties:false` removed from the tool schemas (the MASI representation), it emits real newlines. This was the cause of 13–15 of the 16 historical failures in every non-MASI arm.

**What happened on the fresh tasks.**
1. The failure never occurred. In the 108 fresh trajectories, no string argument has escaped indentation without a real line break.
2. MASI still rewrote every request, because the profile's applicability is "this model/runtime plus root-closed tools", and every task offers `write_file`. Each prompt lost 40–160 tokens.
3. Under greedy decoding, a different prompt gives a different trajectory. The divergences fell on fragile decisions: test-first vs write-first, and stopping after a passing scratch test or after `lookup_record`. None involves escaping.
4. The net effect was −3 tasks: 4 losses and 1 win, exact McNemar p = 0.375. That is statistically indistinguishable from zero and consistent with an outcome-neutral perturbation. In Phase 12's fresh partition the same perturbation was +1 (7 → 8).
5. Transport is not the explanation for MASI. Its two EOFs (c01, r03) changed no outcome against its own counterfactual: c01 passed anyway, and Direct fails r03.

**Explanations from spec §15:**

| Explanation | Verdict |
|---|---|
| Applicability too broad | **CONFIRMED** |
| Transformation changes unrelated tools | **CONFIRMED** (all tools) |
| Prompt changes in unintended ways | **CONFIRMED** (the whole tools block) |
| Tool-history encoding differs | REFUTED (Baton-off identical to Direct) |
| Original-contract validation rejects outputs | REFUTED (0 rejections) |
| Model cannot solve many fresh tasks | CONFIRMED (16/27 failed in every arm) |
| Transport contaminates | REFUTED for MASI, CONFIRMED for Baton-off |
| Helps one behaviour, harms another | PLAUSIBLE |
| Stochasticity | REFUTED at concurrency 1 (identical replays) |

**Consequence.** Narrowing by schema shape alone cannot separate the historical tasks from the fresh ones: both use the same tools. The predicate has to be conditioned on the failure itself (report 11).
