# 23: Future engineering backlog

Ordered by value per unit of risk.

1. **Run the Phase 10 GPU bundle** (report 20). Everything else in MASI
   depends on it.
2. **Fix native regeneration** to clear `RawBody` and re-encode from the IR,
   or remove native regeneration. It currently wastes a full inference per
   attempt. Gate the fix on its own live check, because it changes live
   behavior.
3. **Make the Gemini rejection deterministic and scope-aware.** Sort keys,
   report every offending keyword, and skip property names.
4. **Gemini Path A** (`parametersJsonSchema`): hosted probe first, including
   whether the AICredits relay forwards the field.
5. **ECMA `pattern` handling:** treat RE2-incompatible patterns as
   unenforced warnings instead of failing the request. That needs a policy
   decision, because it weakens validation.
6. **Validator:** scope `$defs` by document location; apply `$ref` siblings
   (draft 2019+).
7. **MASI transform cost:** a single-pass scanner instead of two strict
   decodes, and skip the full decode when the cheap top-level checks already
   abstain.
8. **Gemini Paths B and C**, behind explicit opt-in, reusing the MASI gate.
9. **Factorial prompt-vs-grammar runtime** for Qwen (report 21, step 1).
10. Housekeeping: the phase8 `schema_audit` panic, the conformance test
    writing a tracked report, and three unformatted files.
