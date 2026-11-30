# Protocol Compatibility (Phase 1)

## Supported

| Client protocol | Status | Notes |
|---|---|---|
| OpenAI Chat Completions | Implemented | Streaming and non-streaming, tools, tool_choice, parallel calls, usage, `response_format` (native path), stop/seed/sampling |
| OpenAI Completions (`/v1/completions`) | Backend-only | Used by the gateway-owned raw path; not exposed as a client endpoint |
| OpenAI Responses API | Implemented (stateless subset) | /v1/responses; stateful references/hosted tools rejected |
| Anthropic Messages | Implemented (minimum subset) | /v1/messages; thinking/signature and token-count unsupported |

## OpenAI field handling

Accepted: `model`, `messages`, `tools`, `tool_choice`, `parallel_tool_calls`,
`temperature`, `top_p`, `top_k`, `min_p`, `max_tokens`, `max_completion_tokens`,
`min_tokens`, `stop`, `seed`, `presence_penalty`, `frequency_penalty`,
`repetition_penalty`, `n` (must be 1), `stream`, `stream_options.include_usage`,
`logprobs`, `top_logprobs`, `response_format`, `metadata`, `user`, `service_tier`
(`auto`/`default` only), `store` (must be false), `reasoning_effort` (must be absent).

Rejected explicitly (HTTP 400/422): unknown top-level fields, `n>1`, `store=true`,
non-default `service_tier`, `reasoning_effort`, unknown roles/content parts, audio on
paths that do not support it, unsupported tool types.

This strictness is intentional. If a client sends a semantic Baton cannot preserve, the
request fails before generation rather than producing subtly different behavior.
Duplicate JSON keys anywhere in the request (including tool schemas and messages) are
rejected by a scanner pass before decoding, rather than resolved last-wins.

## Agent integrations

| Agent | Status |
|---|---|
| OpenCode | Live CPU run: created and verified hello.py via Baton; one trivial task only |
| Custom HTTP agents | Exercised by the live harness and mock integration tests |
| Claude Code / Codex | Require Anthropic/Responses surfaces; Phase 2 |

## Backend compatibility

| Backend | Path | Status |
|---|---|---|
| vLLM (OpenAI surface) | native | Live on vLLM 0.34.0, 7B AWQ: 40/50 tasks, 0 gateway errors |
| vLLM | raw | Supported by adapter; not live-tested |
| llama.cpp server | raw | Live CPU protocol/task test completed |
| Other OpenAI-compatible servers | native/raw | Interface supports; not certified |

## Known protocol gaps

- No tokenizer-based context-length enforcement.
- No backend tokenization/`/tokenize` integration yet.
- No reasoning-field translation between `reasoning` and `reasoning_content`.
- No mid-stream resumption or exactly-once delivery.
- Cache/token usage is reported only when the backend reports it; zeros are labeled
  unobserved internally (`cache_observed`).
