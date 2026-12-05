# Protocol Compatibility

## Supported

| Client protocol | Status | Notes |
|---|---|---|
| OpenAI Chat Completions | Implemented | Streaming and non-streaming, tools, tool_choice, parallel calls, usage, `response_format` (native path), stop/seed/sampling |
| OpenAI Completions (`/v1/completions`) | Backend-only | Used by the gateway-owned raw path; not exposed as a client endpoint |
| OpenAI Responses API | Implemented (stateless subset) | /v1/responses; stateful references/hosted tools rejected; fixtures tested, no real Codex |
| Anthropic Messages | Implemented (minimum subset) | /v1/messages; streaming/non-streaming/tools; thinking/signature and token-count unsupported; no real Claude Code |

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
| Claude Code / Codex | Surfaces implemented and fixture-tested; real clients remain BLOCKED |

## Backend compatibility

| Backend | Path | Status |
|---|---|---|
| vLLM (OpenAI surface) | native | Live-qualified on vLLM 0.34.0 with Qwen2.5-7B-Instruct-AWQ ([benchmarks](../benchmarks/README.md)) |
| SGLang | native | Adapter and shipped config; tested against mocks, not live-tested |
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

