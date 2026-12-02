# Context failure analysis

## Q1 evidence

All five `context_076..080` tasks failed in every arm. Task details:

- Initial file: 15,000 bytes / 300 lines.
- Instruction: read the file, count lines, write `{"lines": <count>}`.
- Configured profile context limit: 32,768.
- Actual native prompt tokens: **323**; LiteLLM: 308.
- Turns: **1**; tool calls: **0**; reason: `missing file context_*_count.json`.

Raw arms additionally logged five `raw tool call was not complete` errors, but
also made 1 turn with 0 delivered calls.

## Diagnosis

This is **not context overflow**: the prompt used ~1% of the context window and
there was no truncation signal. The model did not invoke `read_file`/`write_file`
at all in native/direct/LiteLLM; raw attempted a tool call that Baton rejected as
incomplete. The task is therefore a model/task-design failure, not a gateway
context failure.

## Actions

- Preserve the five failed tasks as development regressions; do not reuse them as
  sealed evidence.
- Q2 manifest replaces them with 20 redesigned context tasks: 30 lines, explicit
  read-then-write instruction, same verifier, plus separate near-limit and
  exceeding-limit CPU fixtures.
- No early-rejection or compaction was enabled based on this failure.
- The context controller remains observe-only; no claim of context capacity
  improvement is made.
