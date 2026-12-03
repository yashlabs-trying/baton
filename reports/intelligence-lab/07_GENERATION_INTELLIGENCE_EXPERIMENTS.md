# 07 — Generation intelligence experiments (G1–G10, §14)

**Status:** offline results complete. **All quality effects are PENDING LIVE.**

## Offline results

**OX04: exact per-request cost of representation variants.** Measured on a d02 request with the 4 core tools (Qwen2.5 tokenizer).

| Variant | Prompt tokens | Δ |
|---|---:|---:|
| baseline | 403 | 0 |
| strip root `additionalProperties:false` (G3a, MASI schema half) | 383 | −20 |
| remove all descriptions (G4a, upper bound) | 354 | −49 |
| reverse property order (G1) | 403 | 0 |
| add `write_json` typed tool (G6b) | 481 | +78 |
| compact system prompt | 383 | −20 |

**Reading the table:**
- Reordering (G1, G2) is free in tokens. Any benefit would have to show up in quality, which is untested.
- Adding the typed tool costs 78 tokens on every call. At about 3.85 calls per episode that is roughly 300 tokens per episode. G6b must therefore raise success by enough to beat this in tokens per verified success.

**OX07: typed-artifact counterfactual (§14).** Of 18 fresh non-JSON artifacts:
- 12 are the correct value written as a lossless Python literal (l01–l03 in every arm);
- 4 are r01 prose;
- 2 are MASI-only wrong shapes (d04/d05).

If the same value had been emitted through a typed field (G6b), or normalized (M14a), 3 tasks would have flipped in each arm. That is +3/27 = **+11 pp per arm as an upper bound**. It is a counterfactual: the model may emit different values through a different tool.

**MASI recover (G7a).** 13.7 estimated offline that recover mode is at least as good as always-on in every partition. It moves to live screening as arm E.

## Live experiments planned (Stage B)

| Condition | Hypotheses | Families | Level |
|---|---|---|---|
| `python_literal_json` | M14a, O11 | ja, lr, dp, tc, er, lc | 2 |
| `json_reminder` | M14b | same | 2 |
| `typed_json_tool` | G6b, O01 | same | 3 |
| `strip_root_ap_false` | G3a | all | 1 |
| `required_first` | G1a | all | 2 |
| Baton MASI recover | G7a | all (cf is the target) | 1 |

**Not planned:**
- G8 (reasoning budget): Qwen2.5-7B has no reasoning mode. It is relevant only to hosted reasoning models.
- G6a (grammar-constrained arguments): cannot fix string content (§14); low priority.

**Risks to watch:**
- `python_literal_json` must abstain on lossy literals (tuples, sets, non-string keys). Unit-tested.
- `typed_json_tool` adds a tool the client must implement, so it is Level 3.
