# HTTP API

All inference endpoints take and return JSON, require
`Authorization: Bearer <token>` when `auth.required` is true, and return
`X-Request-Id`. Field-level compatibility is in
[protocol compatibility](protocol-compatibility.md); errors in
[error codes and headers](error-codes.md).

| Method and path | Auth | Purpose |
|---|---|---|
| `POST /v1/chat/completions` | yes | OpenAI Chat Completions, streaming and non-streaming, tools |
| `POST /v1/messages` | yes | Anthropic Messages (subset): text, tools, streaming |
| `POST /v1/messages/count_tokens` | — | returns 501: Baton has no tokenizer |
| `POST /v1/responses` | yes | OpenAI Responses, stateless subset (no stored objects, no hosted tools) |
| `GET /v1/models` | no | served model ids |
| `GET /healthz` | no | liveness: `200 {"status":"ok"}` while the process runs |
| `GET /readyz` | no | readiness: `200 {"status":"ready"}`; `503` with `draining` or `backend_unhealthy` |
| `GET /metrics` | no | Prometheus text, when `telemetry.metrics` is true ([metrics](metrics.md)) |

Unauthenticated endpoints expose no prompts or credentials, but `/metrics`
shows tenant names and traffic. Restrict it at the network or proxy level.

## POST /v1/chat/completions

Request: the OpenAI Chat Completions body. Notes:

- `model` must be a [served name](../configuration/upstreams.md#model-names-clients-may-send).
- `tools[].function.parameters` must be a JSON Schema object; Baton validates
  the model's arguments against it.
- `n` must be 1; `store` must be false; unknown top-level fields are rejected
  (or accepted and dropped if listed in `security.allowed_unknown_fields`).
- Optional session id: header `X-Baton-Session-Id` or `metadata.session_id`.

Response: the OpenAI chat completion object, or SSE chunks ending in
`data: [DONE]` when `stream` is true. Streamed tool calls arrive as one start
delta (id, name) and one complete `arguments` delta per call, after
validation. Non-streaming responses pass the upstream's `id` through; streams
use Baton's request id as the chunk `id`.

Example request and response: [quick start](../getting-started/quickstart.md).

## POST /v1/messages

Anthropic Messages subset for clients that speak it. Supported: text content,
system prompt, tools and `tool_use`/`tool_result` blocks, streaming events.
Not supported: thinking blocks and signatures, token counting, prompt-caching
controls. Tested with fixtures; no real Anthropic-SDK agent has been run
through it. Errors use the Anthropic envelope.

## POST /v1/responses

Stateless subset: `input` items, `instructions`, function tools, streaming.
Requests that reference stored state (`previous_response_id`, `store: true`)
or hosted tools are rejected with a typed error. Tested with fixtures; no real
Responses-API agent has been run through it.

## Health and readiness

- `/healthz` never touches the upstream. Use it for liveness probes.
- `/readyz` calls the upstream health endpoint (3 s timeout) and returns 503
  while the upstream is unhealthy or Baton is draining after SIGTERM. Use it
  for readiness probes and load-balancer health checks.
