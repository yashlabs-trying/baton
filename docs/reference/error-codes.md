# Error codes and response headers

## Error body

Every error on the OpenAI-compatible endpoints has the OpenAI envelope:

```json
{"error":{"message":"invalid or missing bearer token","type":"gateway_error","code":"invalid_api_key"}}
```

- `code` is stable and machine-readable; `message` is for humans and may change.
- Messages are passed through secret redaction; upstream URLs appear as `[upstream]`.
- Validation failures (422) add `error.details.calls[]` with per-call `index`,
  `id`, `name`, `valid`, `code`, `detail`, `violations[]` (`path`, `code`,
  `detail`) and `semantic_unverified`.
- `/v1/messages` uses the Anthropic error envelope (`{"type":"error","error":{"type":…,"message":…}}`).
- After a stream has started, an error is sent as an SSE `data:` event with the
  same `{"error":{…}}` object, and the stream ends.

## Status codes

| Status | When | Retry? |
|---|---|---|
| 400 | the request is malformed or unsupported by configuration | no — fix the request |
| 401 | missing or wrong bearer token | no |
| 403 | the request declares a tool this credential may not use | no |
| 413 | body larger than `server.max_body_bytes` | no |
| 415 | `Content-Type` is not `application/json` | no |
| 422 | the model's output (or a requested capability) cannot be delivered as valid | depends on the agent: usually re-prompt |
| 429 | this credential exceeded its rate or concurrency share | yes, after `Retry-After` |
| 502 | the upstream failed (unreachable, reset, protocol-invalid) | yes if `X-Baton-Dispatch: not_dispatched`; otherwise the model may already have run |
| 503 | the gateway is at capacity, or `/readyz` while draining/unhealthy | yes, after `Retry-After` |
| 504 | `server.request_timeout` or `backend.timeout` passed | maybe; the model may have run |

Upstream 429, 500, 503 and 504 are passed through with the upstream's
`Retry-After` (capped).

## Codes

### Request and admission

| Code | Status | Meaning |
|---|---|---|
| `invalid_api_key` | 401 | no token, or not a configured token |
| `unsupported_media_type` | 415 | content type is not JSON |
| `rate_limit_exceeded` | 429 | tenant token bucket empty |
| `concurrency_limit_exceeded` | 429 | tenant's concurrent-request share (or memory-queue share) used up |
| `overloaded` | 503 | gateway-wide concurrency or memory budget exhausted |
| `request_too_large` | 413 | body above `server.max_body_bytes` |
| `invalid_request` | 400 | malformed JSON, duplicate key, unknown field, bad type, … (message gives the byte offset) |
| `unsupported_capability` | 422 | a valid request feature Baton does not support (e.g. `n > 1`) |
| `model_not_found` | 400 | model name not served; the message lists served names |
| `too_many_tools` | 400 | more than `reliability.max_tools` declared |
| `tool_schema_too_large` | 400 | one tool schema above `security.max_tool_schema_bytes` |
| `invalid_tool_schema` | 400 | a tool's `parameters` is not a usable JSON Schema |
| `tool_not_allowed` | 403 | declared tool outside the token's or gateway's allowlist |
| `session_turn_budget_exhausted`, `session_duration_budget_exhausted`, `session_token_budget_exhausted`, `session_repeat_budget_exhausted` | 429 | optional session budget reached |

### Model output (422 unless delivered under `invalid_output: deliver`)

| Code | Meaning |
|---|---|
| `unknown_tool` | the model called a tool the request did not declare |
| `schema_invalid` | arguments parsed but violate the tool's schema (`violations[]` has `schema_*` codes such as `schema_type`, `schema_required`, `schema_enum`, `schema_additional`) |
| `invalid_arguments_json`, `duplicate_key`, `truncated`, other scanner codes | arguments are not one valid JSON object |
| `missing_tool_name`, `missing_arguments` | incomplete call |
| `tool_choice_violation` | the call breaks `tool_choice` (never delivered) |
| `parallel_tool_calls_disabled` | several calls when `parallel_tool_calls: false` (never delivered) |
| `tool_calls_forbidden` | a call when `tool_choice: none` (never delivered) |
| `too_many_tool_calls`, `tool_call_too_large`, `buffer_limit_exceeded` | above `max_tool_calls` / buffer limits (never delivered) |
| `response_format_violation` | content breaks `response_format` with `generation.response_format_validation: enforce` |

### Upstream

| Code | Status | Meaning |
|---|---|---|
| `backend_unreachable` | 502 | connection refused or failed |
| `backend_read_error`, `backend_stream_error` | 502 | connection broke while reading |
| `backend_bad_json`, `backend_bad_chunk` | 502 | upstream sent something that is not valid OpenAI JSON/SSE |
| `backend_stream_incomplete` | 502 | stream ended without a finish reason or `[DONE]` |
| `backend_unhealthy` | 503 (`/readyz`) | health endpoint failed |
| `timeout` | 504 | a deadline passed |
| `canceled` | — | the client went away (logged, not returned) |

## Response headers

| Header | When | Meaning |
|---|---|---|
| `X-Request-Id` | always on `/v1/*` | Baton's request id; appears in log records |
| `X-Baton-Dispatch` | upstream failures | `not_dispatched` (safe to retry), `dispatched_unknown`, `response_started` |
| `X-Baton-Attempts`, `X-Baton-Physical-Attempts` | non-streaming, and streams that committed before text | gateway-level attempts (regenerations) and upstream HTTP attempts |
| `X-Baton-Repairs` | a structural repair was applied | list of repair kinds |
| `X-Baton-Invalid-Output` | invalid model calls | `delivered` or `rejected` |
| `X-Baton-Error-Code`, `X-Baton-Error-Category` | invalid model calls | e.g. `schema_invalid`, `model_tool_call` |
| `X-Baton-Tool-Name`, `X-Baton-Tool-Call-Id`, `X-Baton-Invalid-Calls` | invalid model calls | first offending tool, its call id, number of invalid calls |
| `X-Baton-Tool-Call-Executed` | invalid model calls | always `false`: Baton never executes tools |
| `X-Should-Retry` | 422 rejections | `false`: repeating the identical request is unlikely to help |
| `X-Baton-Usage-Measured`, `X-Baton-Usage-Source` | usage present | whether token counts came from the upstream |
| `X-Baton-Admission-Wait-Ms` | memory admission waited | time spent in the admission queue |
| `X-Baton-Replica`, `X-Baton-Route` | replica pools, provider routes | where the request ran |
| `X-Baton-Context-*`, `X-Baton-Prefix-*`, `X-Baton-Cache-*` | `context.mode: observe` | estimates and observed cache evidence (never used to reject) |
| `X-Baton-Tool-Catalog*`, `X-Baton-Schema-*` | experimental features enabled | what the experimental feature did |
| `Retry-After` | 429, 503 | seconds to wait |

On a stream whose text was already sent before invalid calls were found, the
headers were already written; the `model_output_invalid` log record and
`baton_invalid_output_total` still record the event.
