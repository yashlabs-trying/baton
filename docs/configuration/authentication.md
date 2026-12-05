# Authentication, tenants and limits

## Tokens

```yaml
auth:
  required: true
  tokens:
    - token_env: BATON_TOKEN_CODING     # environment variable holding the secret
      id: coding-agent                  # appears in logs; never the secret itself
      tenant: coding                    # limits and metrics are per tenant
      tools: [read_file, write_file]    # optional per-token tool allowlist
    - token_env: BATON_TOKEN_SUPPORT
      id: support-bot
      tenant: support
```

Clients send `Authorization: Bearer <token>`. Baton compares the token in
constant time against each configured token.

- Prefer `token_env` to an inline `token:` so secrets stay out of config files.
- Use long random tokens (`openssl rand -hex 32`).
- Several tokens may share a tenant; limits and metrics are then shared.
- With `auth.required: false`, requests **without** a token are accepted as
  tenant `anonymous`. A request with a wrong token is still rejected with 401.
  The code default is `false`; every shipped config sets `true`. Do not run
  without authentication outside a trusted loopback setup.
- To rotate a token, add the new one, deploy clients, then remove the old one
  and restart Baton. Tokens are read at startup.

`/healthz`, `/readyz`, `/v1/models` and `/metrics` do not require a token.
Keep `/metrics` on a private network or behind your proxy
([reverse proxy](../deployment/reverse-proxy.md)).

## Tool allowlists

Two layers, both checked on every request:

- `auth.tokens[].tools` — the tools this credential may declare and receive calls for.
- `security.tool_allowlist` — gateway-wide.

A request that **declares** a tool outside either list is rejected with 403
`tool_not_allowed` before it reaches the model; Baton never removes tools
silently, because that would change what the model sees. A model call to a
tool outside the lists is never delivered, whatever
`reliability.invalid_output` says. An empty list means no restriction at that
layer.

## Limits

| Limit | Key | Default | Response when exceeded |
|---|---|---|---|
| Requests per second per tenant | `security.rate_limit_rps` / `rate_limit_burst` | 50 / 100 | 429 `rate_limit_exceeded` with `Retry-After` |
| Concurrent requests per tenant | `security.max_concurrent_per_tenant` | 16 | 429 `concurrency_limit_exceeded` |
| Concurrent requests, whole gateway | `security.max_concurrent` | 64 | 503 `overloaded` with `Retry-After` |
| Body size | `server.max_body_bytes` | 8 MiB | 413 `request_too_large` |
| Body bytes held in flight | `server.max_inflight_body_bytes` | off | 503 `overloaded` |
| Estimated request memory | `server.memory_admission.budget_bytes` | off | waits up to `max_wait`, then 503; per-tenant queue share → 429 |
| Declared tools | `reliability.max_tools` | 128 | 400 `too_many_tools` |
| Tool schema size | `security.max_tool_schema_bytes` | 512 KiB | 400 `tool_schema_too_large` |

The rule behind the status codes: **429 means this credential should slow
down; 503 means the gateway is full** and any client may retry later. Size
`max_concurrent` to what your inference servers can run concurrently; queueing
far beyond that only moves latency into Baton.

Limits are per process. Several Baton instances each enforce their own.

## Session budgets (optional)

```yaml
reliability:
  budgets:
    enabled: true
    max_turns: 200
    max_duration: 30m
    max_total_tokens: 2000000
    max_repeated_calls: 5     # identical tool call (name + arguments) repeated in one session
```

Sessions are identified by the `X-Baton-Session-Id` header or
`metadata.session_id` in the request, then by any headers listed in
`sessions.identity_headers` (`sessions.agent_headers: true` adds the session
headers some agent clients already send, such as `X-Session-Id`), or — with
`sessions.infer_sessions: true` — by a hash of the conversation prefix.
Session ids are always scoped to the tenant. When a budget is exhausted, later requests in that session are
rejected with `session_*_budget_exhausted`. Budgets are in memory and reset on
restart.

## Per-tenant cache isolation (optional, vLLM)

```yaml
backend:
  cache_isolation:
    mode: tenant
    key_env: BATON_CACHE_KEY   # stable secret, at least 32 bytes
```

Baton adds a per-tenant `cache_salt` to every request, so one tenant's
prompts cannot reuse (or time) another tenant's cached prefixes, while each
tenant keeps its own reuse. Live result: another tenant's hit tokens fell from
2,432 to 0. Keep the key stable across restarts and across all Baton
instances, or cached prefixes stop matching.
