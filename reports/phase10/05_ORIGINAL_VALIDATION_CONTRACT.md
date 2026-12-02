# 05: Original validation contract

- **Source of truth:** `ir.Tools`, decoded from the client's bytes before
  MASI runs. MASI never writes to the IR's tools. It only replaces `ir.RawBody`
  with a **new** slice. The original buffer is never mutated (asserted in
  every unit test and the fuzz target).
- **Compiled once, reused:** `cc.toolSet`. Validation uses the same object
  the gate checked.
- **What is validated:** the final argument bytes of each call, after the
  existing deterministic repairs. These are the bytes that get delivered
  (`CallResult.Arguments`).
- **Gate before transformation:** the tool's original schema must compile with
  no unenforced keyword, and `RootRejectsAdditionalProperties()` must be true.
  That predicate is false for a root `$ref`, because this validator ignores
  keywords next to `$ref`.
- **Rejection:** an extra top-level property produces `schema_additional`,
  outcome `schema_invalid`, and HTTP 502 (or an SSE error once text has
  streamed). The call is never delivered. Tested both streaming and
  non-streaming.
- **No invented values, no deleted extras.** These are existing reliability
  rules, unchanged.
- **Not a security boundary.** See report 15.
