# 09 — Context intelligence experiments (C1–C10)

**Status:** offline results complete. Quality is **PENDING LIVE**.

## OX06 / OX12: observation masking vs prefix caching

These are 27 Direct trajectories reconstructed with the exact tokenizer. They are a lower bound: the logs stored observations truncated to 1,000 characters.

| Policy | Prompt tokens | Block-reusable | Uncached (recomputed) | Uncached vs full |
|---|---:|---:|---:|---:|
| full history | 65,418 | 44,272 | 21,146 | 0% |
| mask all but last 2 observations | 64,496 (−1.4%) | 39,456 | 25,040 | **+18.4%** |
| mask all but last 1 | 62,855 (−3.9%) | 40,832 | 22,023 | **+4.1%** |

**Original finding (O04).**
- Masking rewrites earlier messages, so the token prefix shared with the previous call ends at the first masked observation.
- On short-observation agent tasks, the few tokens saved are outweighed by losing the prefix cache.
- Net prefill compute *rises* under a prefix-caching runtime.

**Scope.** The SWE-bench result (Lindenbauer et al.) concerns long observations, where the saving is far larger. These two findings do not contradict each other: masking pays only when the observations being removed are larger than the prefix it invalidates.
- A cache-aligned variant (C1b) masks in batches every k turns. Its cost model is in `offline_experiments.py`.
- Whether it preserves task quality is untested.

**Other measurements (OX12):**
- Repeated identical observations: 12 occurrences, 509 tokens in total across 4 arms × 27 tasks. Negligible for these tasks (C2a).
- JSON observations: 19, with 59 tokens saved by minification (C7a). Negligible.

## Live experiments planned

| Condition | Hypotheses | Families | Notes |
|---|---|---|---|
| `observation_mask` keep=2 | C1a, O04 | lr, cf | Measures whether quality holds and whether cached_tokens confirms the cache penalty |

**Not planned live:**
- C9a (LLMLingua): eliminated, because it requires an extra LLM and rewrites content lossily.
- C5a, C6a, C8a: ADVANCE_LOW.
