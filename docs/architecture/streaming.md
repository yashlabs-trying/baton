# Streaming and Delivery Specification

This document defines Baton's delivery contract for OpenAI Chat Completions
streaming over SSE. The Anthropic Messages and Responses front doors encode the
same canonical events in their own wire formats.

## 1. Client-visible lifecycle

1. `200` with `Content-Type: text/event-stream` when the first deliverable event is
   written (or at commit if the response was fully buffered).
2. Optional `role: assistant` chunk.
3. Zero or more content/reasoning chunks.
4. Zero or more tool-call chunks: a start chunk with `id`/`name`, then one complete
   validated argument string, then a finish chunk.
5. A terminal finish chunk with `finish_reason`.
6. Optional usage chunk when `stream_options.include_usage` is true.
7. `data: [DONE]`.

An HTTP JSON error is returned instead when failure occurs before any SSE byte. After
SSE headers are sent, failures are emitted as an SSE `data:` payload containing an
OpenAI-style `{"error": ...}` object; the stream is then terminated and delivery is
recorded as uncertain.

## 2. Modes

| Mode | Text | Tool calls | Regeneration |
|---|---|---|---|
| `strict` (default) | streamed as generated | buffered, validated, committed | only before any delivery |
| `strict_full` | buffered until commit | buffered, validated, committed | only before any delivery |

There is no mode that streams unvalidated tool-call bytes.

## 3. Transaction states

`idle → generating → buffering → validating → commit_ready → committed → delivered`,
with `failed` and `uncertain_delivery` branches.

- Commit happens **before** the first tool-call byte is written.
- No regeneration is permitted after commit or after any delivered text/call.
- A backend or client failure after delivery yields `uncertain_delivery`; Baton never
  retries silently in that state.
- If the client disconnects, the backend request context is canceled.

## 4. Tool-call atomicity

- Native path: argument deltas are accumulated, never forwarded. At end, the call is
  parsed (duplicate-key rejecting), schema-validated, optionally repaired at R1/R2,
  then emitted as one argument chunk.
- Raw path: the Hermes parser extracts a call from `<tool_call>…</tool_call>` with a
  byte-level state machine. Closing tags inside JSON strings cannot terminate a block.
- If any call in a batch is invalid, `reliability.invalid_output` decides: `deliver`
  (default) releases the model's calls unchanged with `X-Baton-Invalid-Output: delivered`
  and a `model_output_invalid` log record; `reject` delivers none and returns a typed
  422 with schema paths; `regenerate` re-asks first (R3/R4), then rejects. Calls to a
  tool outside the credential's allowlist and client-contract violations
  (`tool_choice`, `parallel_tool_calls`, size limits) are never delivered.
- A valid call is still **semantically unverified**: schema validity does not prove the
  agent's intended action.

## 5. Recovery ladder

| Level | Behavior | Constraint |
|---|---|---|
| R0 | pass validated output | always |
| R1 | deterministic structural repair | allowlist, revalidate, record |
| R2 | alternative parse (double-encoded args, `parameters` synonym) | one decode, revalidate |
| R3 | regenerate with `tool_choice=required` (native) | only before delivery, bounded |
| R4 | regenerate with an explicit compatibility instruction (raw) | only before delivery, bounded |
| R5 | typed failure | HTTP 422 before delivery (502 only when the upstream itself failed); SSE error event after |

R1 repairs: BOM strip, outer whitespace trim, control-character escaping inside JSON
strings, trailing commas before `}`/`]`, and closing unclosed containers at EOF when no
partial token is pending. Prohibited: guessing paths/commands/destinations/required
arguments, tool substitution, repairing ambiguous intent, accepting duplicate keys.

## 6. Fragmentation and equivalence

- The parser accepts arbitrary byte fragmentation, including markers, JSON tokens,
  UTF-8 sequences, and network/SSE boundaries.
- Streaming and whole-input parsing are required to be semantically identical for the
  supported corpus; 10,000 randomized arrangements are exercised in tests.
- SSE events are bounded; an event above the configured limit aborts the request rather
  than growing memory.

## 7. Buffering cost (measured)

`strict` streams text immediately. `strict_full` delays the first visible content until
tool-call validation completes. In a CPU test with a backend pausing 40 ms
between chunks, mean TTFT was 41.7 ms (`strict`) vs 124.3 ms (`strict_full`). This cost
must be reported per deployment; it is not hidden.

## 8. What is not guaranteed

- Exactly-once external tool execution.
- Coherent output after an upstream failure that occurs mid-delivery.
- Semantic correctness of a schema-valid call.
- Preservation of partial tool-call bytes; they are intentionally withheld.
