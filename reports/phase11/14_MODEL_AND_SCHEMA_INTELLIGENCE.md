# Model and schema intelligence

## Why the historical partition improved and fresh tasks barely did

Recorded Phase 10.7 results (not re-run): historical D 1/16 → E 15/16; fresh D 8/16 → E 9/16. Failure classes (`evidence/floor_limited_failure_classes.json`):

| Partition | Arm D | Arm E |
|---|---|---|
| fresh | 7 literal-backslash SyntaxErrors, 1 other, 8 success | 4 literal-backslash, 1 escape semantics, 2 other, 9 success |
| escape | 8 literal-backslash SyntaxErrors, 8 wrong escape semantics | same 8 + 8 |
| general | 15 "key name missing", 1 wrong sum | 9 "key name missing", 4 value 0, 2 invalid JSON, 1 wrong sum |

Historical tasks fail almost entirely through one mechanism (literal `\n` in multi-line `content`), which removing root `additionalProperties:false` changed. Fresh tasks still fail through the same literal-backslash class but less often under MASI (7 → 4), plus other errors MASI does not touch.

## Why general and escape scored 0/16

- **General:** the prompt says e.g. "Set q3_config_081.json value to 801 and enabled to true; keep name." The model calls `write_file` without `read_file` and drops the existing `name` key (transcript inspected). This is a read-modify-write reasoning failure of the 7B model, identical across arms. The verifier is correct; the harness stops after the model declares completion (median 2 turns).
- **Escape:** tasks require literal backslashes in Python source; the model emits wrong escape levels in both arms. MASI does not and must not rewrite escapes.

Neither partition can detect MASI improvement or regression; both need calibrated replacements (backlog), keeping genuinely hard tasks.

## Can MASI applicability be predicted?

Not from available evidence. One model, one runtime, one mechanism, floor-limited controls. Deterministic rules (root `additionalProperties:false` + multi-line string fields + Qwen/vLLM/hermes) describe where it was observed, not where it generalizes. No classifier was built; no profile changed.
