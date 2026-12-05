# ADR 0004: Byte-level parser, not regex extraction

Status: accepted (Phase 1)

## Context

Upstream Hermes parsers use regular expressions over JSON text to find `name` and
`arguments`. This breaks when a string contains `"name"`, `"arguments"`, or
`</tool_call>`, and regex over large inputs can be pathological. JSON also permits
duplicate keys that Python's decoder silently resolves last-wins.

## Decision

- One incremental JSON scanner with absolute offsets, duplicate-key rejection,
  UTF-8 validation, strict numbers, and depth/key limits.
- Tool-call block termination only after the envelope JSON is structurally complete.
- Raw argument spans are emitted without re-serialization.

## Consequences

- Linear-time scanning and bounded memory.
- Stricter than Python `json.loads` for duplicate keys and NaN/Infinity, which is
  intentional.
- ~13 MB/s whole-input throughput on the test laptop, with allocation headroom to
  optimize later; tool calls are small.
