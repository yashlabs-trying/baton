# ADR 0002: Transactional tool-call commit

Status: accepted (Phase 1)

## Context

Native engines stream tool-call argument fragments before they can be validated, and
may end such a stream with `finish_reason: "tool_calls"`. Agents then execute partial
or syntactically invalid calls. Once bytes are visible, they cannot be retracted.

## Decision

Buffer all tool-call candidates. Validate structure and JSON Schema before writing the
first tool-call byte. Commit is a terminal state for regeneration. Text may stream
before commit in `strict` mode; `strict_full` buffers the entire turn.

## Consequences

- Strict mode costs tool-call latency but preserves text TTFT.
- Strict-full mode has a real TTFT penalty, measured and reported.
- No post-commit repair is possible; failures after delivery are explicit and marked
  uncertain.
