# 13: Gemini compatibility opportunity

**Phase 10 implements nothing for Gemini.** Coverage recovered so far: 0.
This report reclassifies the Phase 8/9 strict rejections so the next step
can be sized. Gemini adaptation is a *compatibility* problem. The Qwen
profile is a *behavior* problem. They share only the safety pieces: the
completeness gate and the validation barrier.

## Rejection set, reproduced

`tools/phase10/masi_corpus` replays the Phase 8 audit subset (the first 1,000
corpus records) through the current `compat` Gemini path. It gets 618
accepted and 382 rejected, matching Phase 8 and 9. Those 382 records are
**316 unique schemas by content**. The earlier audits counted duplicates.

**The per-keyword split in earlier reports is not reproducible.**
`cleanSchema` returns the first unsupported key it reaches while ranging over
a Go map, which is in random order. Five runs of the Phase 8 audit tool gave
additionalProperties = 258, 260, 263, 258, 262
(`evidence/gemini_audit_nondeterminism.txt`). Phase 8 reported 261/120/1 and
Phase 9 reported 259/122/1. Totals are stable; the split is not.

## Reclassification (unique schemas, n = 316)

| Path | Count | Meaning |
|---|---:|---|
| C: `additionalProperties:false` only, fully validatable | 167 | Generation approximation with original enforcement, opt-in |
| B+C: nullable `anyOf` [X, null] plus `additionalProperties:false`, fully validatable | 52 | `nullable:true` rewrite (needs provider confirmation) plus C |
| A candidate: only `additionalProperties:true` | 3 | Probably representable as-is; live check needed |
| Other: general unions, refs, unenforced keywords | 94 | Needs `parametersJsonSchema` (Path A) or stays unsupported |
| Keyword-named properties (false positives) | 0 | The walker *can* misfire on properties named `if`, `not`, … ; none in this subset |

**Upper bound with B and C enabled: 219 of 316 (69%).** That is an upper
bound, not a result. It assumes Gemini treats `nullable` as equivalent to
`anyOf [X,null]`, that operators accept weaker generation guidance for
Gemini, and that the quality trade-off is measured.

## Path A

The current Gemini REST reference documents `parametersJsonSchema`, and its
`Schema` type lists `anyOf`, `additionalProperties`, `ref`/`defs`. That could
represent all 316 exactly. A public developer-forum report describes
`MALFORMED_FUNCTION_CALL` regressions when `additionalProperties` appears
there, and Baton's live Gemini route goes through an OpenAI-compatible relay
(AICredits) that may not pass the field through. **Path A needs hosted
testing before any code.** It's in the backlog, with B and C behind it.
