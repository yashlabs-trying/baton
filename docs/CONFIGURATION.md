# Configuration reference (release-relevant settings)

Baton reads one YAML file (`-config`). `batonctl configcheck -config <file>`
validates it without starting the server. Unknown keys are errors.

## Environment variables

| Variable | Used for | Required |
|---|---|---|
| `BATON_TOKEN` (any name, via `auth.tokens[].token_env`) | client bearer token(s). Prefer `token_env` to inline `token` so secrets stay out of config files | yes, when `auth.required: true` (default) |
| `VLLM_API_KEY` (any name, via `backend.api_key_env`) | key Baton sends upstream. Never forwarded to clients or logged | if the backend needs one |
| key named by `backend.cache_isolation.key_env` | HMAC key (≥ 32 bytes) for per-tenant prefix-cache salts | only with `cache_isolation.mode: tenant` |
| `BATON_PPROF_ADDR` | enables pprof on that address (loopback only) | no |
| `BATON_PPROF_ALLOW_REMOTE=1` | allows a non-loopback pprof address; do not set in production | no |

Everything else is in the YAML file.

## Defaults that matter for agents

| Setting | Default | Notes |
|---|---|---|
| `reliability.mode` | `strict` | text streams; tool calls are buffered, validated, then committed |
| `reliability.invalid_output` | `deliver` (or `regenerate` when `regeneration.enabled`) | see below |
| `reliability.regeneration.enabled` | `false` | bounded (max 3) re-asks before any byte reaches the client |
| `reliability.tool_argument_repair.enabled` | `false` | opt-in escape repair for named tools/fields |
| `reliability.schema_coercion.enabled` | `false` | opt-in lossless type/enum coercion |
| `tool_catalog.mode` | `off` | experimental large-catalog selection |
| `backend.idle_conn_timeout` | 4 s for self-hosted upstreams (vllm, sglang, llamacpp, tgi, lmdeploy), else 90 s | must stay below the upstream keep-alive (uvicorn 5 s) |
| `backend.connection_replay.mode` | `off` | replays can repeat work already started upstream |
| `backend.cache_isolation.mode` | `off` | `tenant` adds a per-tenant vLLM `cache_salt` |
| `generation.response_format_validation` | `observe` | `enforce` buffers and rejects with 422 |
| `security.max_concurrent` / `max_concurrent_per_tenant` | 64 / 16 (shipped config) | 503 gateway-wide, 429 per tenant |
| `security.rate_limit_rps` | 50 (shipped config) | 429 with `Retry-After` |

### `reliability.invalid_output`

| Policy | Invalid model tool call (undeclared tool, schema violation, unparseable arguments) |
|---|---|
| `deliver` | HTTP 200; the calls exactly as the model produced them (valid calls in the same response keep any opt-in repair); headers `X-Baton-Invalid-Output: delivered`, `X-Baton-Error-Code`, `X-Baton-Tool-Name`, `X-Baton-Invalid-Calls`, `X-Baton-Tool-Call-Executed: false`; log `model_output_invalid` (no argument content) |
| `reject` | HTTP 422 with `error.code` (`unknown_tool`, `schema_invalid`, …) and per-call `details`; `X-Baton-Invalid-Output: rejected` |
| `regenerate` | up to `regeneration.max_attempts` re-asks, then as `reject` |

Never delivered, whatever the policy: a tool name outside
`security.tool_allowlist` or the token's `tools`; `tool_choice: none` or a
named-tool violation; more than one call when `parallel_tool_calls: false`;
too many or oversized calls; malformed raw-path (Baton-parsed) output. Those
are rejected with 422. Delivering a call never executes or authorizes it.

On a stream whose text was already sent before the calls were validated, the
headers are already gone; the log record and the
`baton_invalid_output_total{action,code}` metric still record the event.

## HTTP status semantics

| Status | Meaning | `error.code` examples |
|---|---|---|
| 400 | malformed or unsupported request | `invalid_request`, `invalid_tool_schema`, `model_not_found` |
| 401 / 403 | authentication / tool not permitted for the credential | `invalid_api_key`, `tool_not_allowed` |
| 413 | body above `server.max_body_bytes` | `request_too_large` |
| 422 | the model's output failed validation and was not delivered; or an unenforceable `response_format` | `unknown_tool`, `schema_invalid`, `response_format_violation` |
| 429 | rate limit or this credential's concurrency share | `rate_limit_exceeded`, `concurrency_limit_exceeded` |
| 502 | upstream unreachable, reset or protocol-invalid | `backend_unreachable`, `backend_read_error` |
| 503 | gateway-wide capacity or memory budget | `overloaded` |
| 504 | request or backend deadline | `timeout` |

Upstream 429/500/503/504 statuses are passed through. Every 5xx produces one
`request_failed` log record with the request id, code, dispatch state
(`X-Baton-Dispatch`) and transport class.

## Experimental features (off by default)

- `tool_catalog` — lexical (BM25) tool shortlist for large catalogs. Required
  tool retention on BFCL with `k: 16`: 99.7 / 97.4 / 93.6 / 91.1% at
  20 / 100 / 500 / 1000 tools. Use it only when the full catalog does not fit
  the model context.
- `tool_argument_repair` — repairs a whole file emitted with literal `\n` in an
  allowlisted string field. Qualified only for Qwen2.5-7B-Instruct-AWQ on vLLM
  0.34.0 (Hermes parser). 0 false repairs on a 2,258-case held-out corpus; it
  still cannot prove the repaired text is what the model meant.
- `schema_intelligence` (MASI) — profile-pinned schema transforms.
