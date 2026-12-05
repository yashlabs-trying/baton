# AgentIR Specification (v1)

AgentIR is Baton's canonical inference request/response form. It exists so that
protocol adapters, backends, parsers, and persistence share one semantic model.
Version 1 is internal and unstable outside the repository; wire protocols are the
public contract.

## 1. Invariants

1. Message order is preserved exactly.
2. Roles are one of `system`, `developer`, `user`, `assistant`, `tool`.
3. Content is an ordered list of typed blocks; text order is meaningful.
4. Assistant tool calls are ordered and keep their IDs.
5. Tool results keep `tool_call_id`; a tool message without one is rejected.
6. Tool argument bytes are preserved exactly after validation; Baton does not
   reserialize arguments for delivery.
7. Unrepresentable semantics raise `CapabilityError`; they are never dropped.
8. Generation parameters distinguish unset (nil) from explicit zero.

## 2. Request

| Field | Type | Notes |
|---|---|---|
| `id` | string | Gateway request ID |
| `protocol` | enum | client protocol, e.g. `openai.chat_completions`, `anthropic.messages`, `openai.responses` |
| `model` | string | Client-facing model; resolved against configured aliases |
| `messages` | Message[] | Ordered conversation |
| `tools` | Tool[] | Ordered; duplicates rejected |
| `tool_choice` | ToolChoice | `auto`, `none`, `required`, `named` |
| `parallel_tool_calls` | bool? | Passed through; false is honored by the backend when supported |
| `response_format` | ResponseFormat? | `text`, `json_object`, `json_schema` |
| `sampling` | Sampling | temperature/top_p/top_k/min_p/max/min tokens/stop/seed/penalties/logprobs |
| `stream` | bool | Streaming lifecycle requested |
| `stream_options.include_usage` | bool | Emit a terminal usage chunk |
| `metadata` | map | Non-semantic; `session_id` is recognized |
| `extensions` | map | Preserved unmodelled fields (adapter-owned) |

### Message

| Field | Notes |
|---|---|
| `role` | Canonical role |
| `content` | Ordered `ContentBlock[]` |
| `name` | Optional participant name |
| `tool_call_id` | Required for `tool` role |
| `tool_calls` | Assistant calls; each has `id`, `name`, `arguments` (raw JSON) |
| `reasoning` | Backend-exposed reasoning text, if any |
| `extension` | Protocol-specific preserved fields |

### ContentBlock

Types: `text`, `refusal`, `image_url`, `input_audio`, `tool_call`, `tool_result`.
Raw-path rendering supports only text/refusal; other blocks raise a capability
error on that path. The native path can pass multimodal parts through to a backend
that supports them, but no multimodal evaluation is claimed.

### Tool

`name`, `description`, `parameters` (raw JSON Schema), `strict`, `extension`.
Empty parameters are normalized to an unconstrained object schema.

## 3. Response

Canonical responses carry a message, finish reason (`stop`, `length`, `tool_calls`,
`content_filter`, `error`), and usage. Usage includes `cached_tokens` only when the
backend reports it; `cache_observed` distinguishes observed zero from unknown.

## 4. Protocol conversion rules (OpenAI Chat)

- String content becomes one text block.
- Content arrays support `text`/`input_text`/`output_text`, `refusal`, `image_url`,
  and `input_audio`; unknown part types are capability errors.
- Assistant `tool_calls[].function.arguments` must be valid JSON when supplied as
  history; it is compacted without semantic change.
- `n > 1` is rejected (422 `unsupported_capability`).
- `store=true`, non-default `service_tier`, and `reasoning_effort` are rejected with
  typed capability errors.
- Top-level unknown fields are rejected by the decoder. This is deliberate: silently
  accepting an unhandled semantic is the failure mode this project exists to avoid.

## 5. Capability negotiation

`CapabilityError{Feature, Detail}` is returned for:

- unsupported roles or content blocks,
- `n>1`, response storage, reasoning effort,
- unsupported `response_format` on the raw path,
- multimodal content on the raw path,
- a backend that cannot parse tools natively and has no raw path.

The error is surfaced as HTTP 422 `unsupported_capability`, never degraded.

## 6. Versioning

AgentIR v1 is identified by this document and the `protocol.Protocol` enum. Breaking
changes require an ADR and a migration note. Protocol extension fields are preserved
but not interpreted unless a spec section defines them.
