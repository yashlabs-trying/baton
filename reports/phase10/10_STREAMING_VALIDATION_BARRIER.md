# 10: Streaming validation barrier

No new mechanism was needed. Phase 8's native stream sink (`sink.onNative`)
**never forwards tool-call events**. Starts and argument fragments go into a
bounded `callBuffer` (`max_tool_calls`, `max_buffer_bytes`). After the
upstream stream finishes, the whole batch goes through `ValidateCalls`
against the original contract, and only then does `commitStream` emit the
calls. Text deltas still stream in `strict` mode and are buffered in
`strict_full`.

Verified with MASI on, through the real `OpenAIBackend` against an SSE
upstream that splits arguments into fragments:

| Test | Result |
|---|---|
| valid call, fragmented, stream | delivered intact |
| extra top-level property, stream | no tool call delivered; error surfaced |
| two-call batch with one invalid, stream | nothing delivered |
| same three, non-streaming | same outcomes (HTTP 502 for invalid) |

Truncation, malformed fragments, size limits and cancellation are covered by
existing Phase 2–8 tests (`gateway_test.go`, `phase456_test.go`, `adversarial_test.go`, `soak_phase5_test.go`), which pass
unchanged. Once text has streamed, a failure is an SSE error event, never a
retroactive HTTP status. That behavior is unchanged.

The only added cost on the streaming path is the transform itself, which runs
before the upstream request.
