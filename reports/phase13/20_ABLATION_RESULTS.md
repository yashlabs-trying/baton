# Ablation results

Two ablations:
1. Per commit (in-process handler; identical benchmark code and payload built at every commit; 4 samples per cell).
   See the table in report 6. Each mechanism's contribution is the step between adjacent rows.
2. Phase 13 enabled vs disabled end to end: the previous build (baseline binary) and the candidate run the same
   config against the same mock (reports 6 and 9). Opt-in mechanisms ablated separately: the body budget (report 10)
   and the closed_objects relaxation (report 16, regime counts).

Disabling individual default-on mechanisms at runtime:
- The schema cache turns off with `reliability.schema_cache_entries: 0`.
- Exact Gemini translation has no switch. Each rewrite is equivalence-preserving (oracle-verified), so there is
  nothing to trade off.
- Parser and body changes are code-path replacements verified by differential tests rather than switches.
