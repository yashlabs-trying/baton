# Phase 2 — Reliability Results

Date: 2026-11-29.

## 1. Correctness suite

- `go test ./...` passes; `go vet` clean; race tests pass for gateway/parser/protocol.
- 111 test functions, 2 fuzz targets; parser fuzz 940,848 executions (Phase 1.5, unchanged
  parser semantics).
- 1,227 labeled parser fixtures, chunk sizes 1–7; 10,000 randomized arrangements.
- 100 adversarial SSE streams and 67 malformed request scenarios remain green.

## 2. Protocol-specific tests added

- Anthropic non-stream: text + tool_use blocks, input JSON, stop reason `tool_use`, usage.
- Anthropic stream: event order, text delta, `input_json_delta` reassembly, message stop.
- Responses non-stream: message + function_call output, arguments, usage.
- Responses stream: `response.created`, output item/content events, function argument
  deltas, completion.
- Unsupported capability rejection: Anthropic thinking, Responses
  `previous_response_id`.

## 3. Recovery

Controlled 7B GPU matrix:

| Condition | Success | R4 | R5 |
|---|---:|---:|---:|
| Native / Baton native / direct raw / raw no-recovery | 40/50 | 0 | 0 or 10 |
| Direct raw + R4 instruction | 48/50 | 10 | 0 |
| Baton raw + R4 | 47/50 | 10 | 1 |

All ten `addfn` failures are malformed single-quoted arguments. Validation prevents
delivery; one bounded pre-delivery retry recovers 7–8. No invalid call was delivered in
tests or live runs. No post-commit regeneration; cancellation and budget tests remain
green.

## 4. Instrumentation fixed

Non-streaming recovery was not counted in Phase 1.5; it is now counted and labeled R4 for
raw. A regression test asserts two backend attempts and one R4 metric on the non-stream
path (`TestGatewayNonStreamRecoveryMetric`). `E_METRICS.txt` shows 10 R4, 1 R5.

## 5. Limits

- Recovery instruction is generic/defect-specific but not proven optimal.
- Cross-protocol recovery tests use a mock backend, not live Anthropic/Responses clients.
- No Claude Code/Codex real traffic.
