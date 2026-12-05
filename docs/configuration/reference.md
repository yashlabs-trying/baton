# Configuration reference

Baton reads one YAML file, given with `-config` (default `configs/baton.yaml`).
Rules that apply to every key:

- **Unknown keys are errors.** A typo fails at startup instead of being ignored.
- **Unset keys take the defaults below.** The shipped configs set some keys
  explicitly (for example `auth.required: true`); the code defaults are listed here.
- **Validate without starting:** `batonctl configcheck -config <file>`.
- **Relative paths** (`server.profiles_dir`, `sessions.journal_path`, TLS
  files) resolve against the working directory Baton was started from.
- **Durations** use Go syntax: `500ms`, `10s`, `2m`, `1h`.
- **Secrets** belong in environment variables (`token_env`, `api_key_env`,
  `key_env`); see [environment variables](environment-variables.md).

Related pages: [upstreams and models](upstreams.md) ·
[authentication and tenants](authentication.md) ·
[experimental features](../reference/experimental-features.md).

## All keys with their defaults

This is the output of `controlplane.Default()`
([internal/controlplane/config.go](../../internal/controlplane/config.go)),
annotated. A `0` for a limit or duration means "use the built-in behaviour"
described in the comment.

```yaml
server:
  addr: ":8080"                  # listen address; -addr overrides it
  max_body_bytes: 8388608        # 8 MiB; larger bodies get 413 request_too_large
  max_inflight_body_bytes: 0     # total body bytes held by all in-flight requests (0 = no separate budget;
                                 # bodies ≤ 64 KiB are not counted); over budget → 503 overloaded
  memory_admission:              # estimated-memory admission, reserved before the body is read
    budget_bytes: 0              # 0 = off
    cost_factor: 0               # memory estimate = body bytes × factor (0 → 4)
    max_wait: 0s                 # queue wait before 503 (0 → 2s)
    max_waiters: 0               # queue length (0 → 128)
    max_bypass: 0                # small requests may overtake a large queue head this often (0 → 32; -1 = strict FIFO)
    max_tenant_waiters: 0        # queue slots per tenant (0 = unlimited); over → 429
  read_header_timeout: 10s       # slow-header guard; must be positive
  read_timeout: 30s              # time to read the request body
  write_timeout: 0s              # whole-response deadline; keep 0 for long agent streams
  idle_timeout: 2m0s             # client keep-alive idle timeout
  shutdown_timeout: 15s          # drain time after SIGTERM/SIGINT
  request_timeout: 0s            # end-to-end deadline per request (0 = off) → 504 timeout
  max_header_bytes: 32768
  profiles_dir: profiles/models  # model profiles directory (relative to the working directory)
  tls_cert_file: ""              # set both to serve HTTPS (TLS 1.2+)
  tls_key_file: ""

auth:
  required: false                # the shipped configs set true; see authentication.md
  tokens: []                     # [{token_env | token, id, tenant, tools: [allowed tool names]}]

model:
  id: ""                         # required: a profile id under profiles_dir
  execution: auto                # auto | native | raw
  # aliases: []                  # extra model names clients may send

backend:
  name: vllm                     # label; vllm/sglang/llamacpp/tgi/lmdeploy count as self-hosted
  type: openai                   # OpenAI-compatible HTTP upstream
  base_url: ""                   # e.g. http://127.0.0.1:8000 (or use replicas)
  api_key: ""                    # prefer api_key_env
  api_key_env: ""                # env var holding the upstream key (never forwarded to clients)
  model: ""                      # model name the upstream serves (vLLM --served-model-name)
  timeout: 10m0s                 # wait for upstream response headers
  max_response_bytes: 33554432   # 32 MiB cap for non-streaming upstream bodies
  max_retries: 0                 # only before response headers; not combined with regeneration
  retry_backoff: 200ms
  idle_conn_timeout: 0s          # 0 → 4s if every upstream is self-hosted, else 90s
  connection_replay:             # EXPERIMENTAL
    mode: ""                     # "" / off | stale_only (may run an inference twice)
    max: 0
    window: 0s
  retry_unknown_dispatch: false  # let max_retries repeat requests that may already run upstream
  capabilities:                  # declared, never probed
    native_tool_parsing: true
    structured_output: true
    raw_completion: true
    usage: true
    cancellation: true
  replicas: []                   # [{name, base_url}] interchangeable servers (base_url must be empty)
  routing:
    policy: ""                   # cache_load (default) | session | least_loaded | round_robin
    switch_margin_tokens: 0
    cooldown: 0s
    warm_horizon: 0s             # 0 → 10m
    telemetry:                   # poll replica /metrics for queue depth and KV use
      enabled: false
      interval: 0s               # 0 → 2s
      path: ""                   # "" → /metrics
      stale_after: 0s            # 0 → 3 × interval
  cache_isolation:               # OPTIONAL, vLLM only
    mode: ""                     # "" / off | tenant (per-tenant cache_salt)
    key_env: ""                  # env var with a stable secret of ≥ 32 bytes

reliability:
  mode: strict                   # strict: text streams, tool calls buffered; strict_full: whole turn buffered
  max_buffer_bytes: 8388608      # buffered tool-call bytes per response
  max_tool_calls: 32             # per response
  max_json_depth: 64
  max_tools: 128                 # declared tools per request → 400 too_many_tools
  regeneration:                  # OPTIONAL
    enabled: false
    max_attempts: 0              # at most 3
    suppress_ineffective: true   # skip a re-ask that would return the same output on a deterministic runtime
    deterministic_runtime: false
  invalid_output: ""             # "" → deliver (or regenerate when regeneration.enabled) | reject | regenerate
  native_content_recovery: false # recover Hermes tool calls a native backend left in message content
  repair:                        # structural repairs, each recorded and re-validated
    escape_control_chars: true
    remove_trailing_comma: true
    close_containers: true
    max_closers: 8
  budgets:                       # OPTIONAL per-session limits
    enabled: false
    max_turns: 0
    max_duration: 0s
    max_total_tokens: 0
    max_repeated_calls: 0
    max_tracked_sessions: 4096
    idle_ttl: 1h0m0s
  tool_argument_repair:          # EXPERIMENTAL escape repair
    enabled: false
    tools: []                    # tool names it may touch
    fields: []                   # string fields it may touch
    path_field: ""               # field holding the file path (for extension checks)
    extensions: []               # allowed file extensions
  schema_coercion:               # OPTIONAL lossless coercion
    enabled: false
    tools: []                    # [] = all tools
    disable_kinds: []
  schema_cache_entries: 512      # per-tenant compiled-schema cache (0 disables)
  schema_cache_bytes: 2097152
  nullable_dialect: ""           # "" / json_schema | openapi

security:
  max_concurrent: 64             # gateway-wide; over → 503 overloaded
  max_concurrent_per_tenant: 16  # per credential tenant; over → 429 concurrency_limit_exceeded
  rate_limit_rps: 50             # per-tenant token bucket; over → 429 rate_limit_exceeded
  rate_limit_burst: 100
  allowed_backend_hosts: []      # [] = any host; set it in production
  allowed_unknown_fields: []     # request fields to accept and drop instead of rejecting
  tool_allowlist: []             # gateway-wide allowed tool names ([] = no gateway-wide restriction)
  max_tool_schema_bytes: 524288
  allow_prompt_persistence: false  # true is rejected at startup

sessions:
  enabled: true                  # in-memory repeated-call counters
  journal_path: ""               # optional JSONL turn journal (hashes and counts, never prompt text)
  journal_max_bytes: 0           # when set, at least 1 MiB
  sqlite_path: ""                # removed store; setting it is rejected at startup
  infer_sessions: false          # derive a session id from the conversation when none is sent
  hash_key_env: ""               # env var with the HMAC key for session hashes
  identity_headers: []           # up to 8 headers that carry a session id
  agent_headers: false

context:
  mode: "off"                    # off | observe (pressure headers only; never rejects)
  track_sessions: 0              # 0 → 4096
  session_idle_ttl: 0s

telemetry:
  log_level: info                # debug | info | warn | error (-log-level overrides)
  metrics: true                  # serve GET /metrics (unauthenticated; keep it private)
  transport_trace: false         # one log record per upstream attempt
  otlp_endpoint: ""              # OTLP/HTTP JSON span export (best effort)
  service_name: baton

providers: []                    # EXPERIMENTAL hosted-provider engine
routes: []                       # [{model, provider, upstream_model}]

schema_intelligence:             # EXPERIMENTAL
  mode: ""                       # "" / off | experimental
  profile: ""
  runtime: {backend: "", backend_version: "", tool_parser: "", model_revision: ""}

tool_catalog:                    # EXPERIMENTAL large-catalog selection
  mode: ""                       # "" / off | experimental
  min_tools: 0
  k: 0
  core: []

generation:
  runtime: ""                    # e.g. vllm-0.10 (declared interaction rules)
  response_format_validation: observe   # off | observe | enforce (422 response_format_violation)
```

## Defaults that matter for agents

| Setting | Default | Notes |
|---|---|---|
| `reliability.mode` | `strict` | text streams; tool calls are buffered, validated, then released |
| `reliability.invalid_output` | `deliver` (`regenerate` when `regeneration.enabled`) | see below |
| `reliability.regeneration.enabled` | `false` | bounded (max 3) re-asks before any byte reaches the client |
| `reliability.tool_argument_repair.enabled` | `false` | experimental escape repair for named tools and fields |
| `reliability.schema_coercion.enabled` | `false` | lossless type and enum coercion |
| `tool_catalog.mode` | off | experimental large-catalog selection |
| `backend.idle_conn_timeout` | 4 s for self-hosted upstreams, else 90 s | must stay below the upstream keep-alive (uvicorn: 5 s) |
| `backend.connection_replay.mode` | off | a replay can repeat an inference already started upstream |
| `backend.cache_isolation.mode` | off | `tenant` adds a per-tenant vLLM `cache_salt` |
| `generation.response_format_validation` | `observe` | `enforce` buffers and rejects with 422 |
| `security.max_concurrent` / `max_concurrent_per_tenant` | 64 / 16 | 503 gateway-wide, 429 per tenant |
| `security.rate_limit_rps` / `rate_limit_burst` | 50 / 100 | per tenant; 429 with `Retry-After` |
| `security.allowed_backend_hosts` | empty (any host) | set it; see [production checklist](../deployment/production-checklist.md) |

### `reliability.invalid_output`

| Policy | Invalid model tool call (undeclared tool, schema violation, unparseable arguments) |
|---|---|
| `deliver` | HTTP 200; the calls exactly as the model produced them (valid calls in the same response keep any opt-in repair); headers `X-Baton-Invalid-Output: delivered`, `X-Baton-Error-Code`, `X-Baton-Tool-Name`, `X-Baton-Invalid-Calls`, `X-Baton-Tool-Call-Executed: false`; log record `model_output_invalid` (no argument content) |
| `reject` | HTTP 422 with `error.code` (`unknown_tool`, `schema_invalid`, …) and per-call `details`; `X-Baton-Invalid-Output: rejected` |
| `regenerate` | up to `regeneration.max_attempts` re-asks before any byte is sent, then as `reject` |

Never delivered, whatever the policy: a tool name outside
`security.tool_allowlist` or the token's `tools`; a `tool_choice: none` or
named-tool violation; more than one call when `parallel_tool_calls: false`;
too many or oversized calls; malformed raw-path (Baton-parsed) output. Those
are rejected with 422. Delivering a call never executes or authorizes it.

On a stream whose text was already sent before the calls were validated, the
headers are already gone; the log record and the
`baton_invalid_output_total{action,code}` metric still record the event.

## HTTP status semantics

| Status | Meaning | `error.code` examples |
|---|---|---|
| 400 | malformed or unsupported request | `invalid_request`, `invalid_tool_schema`, `model_not_found`, `too_many_tools` |
| 401 / 403 | authentication / tool not permitted for the credential | `invalid_api_key`, `tool_not_allowed` |
| 413 | body above `server.max_body_bytes` | `request_too_large` |
| 415 | `Content-Type` is not JSON | `unsupported_media_type` |
| 422 | the model's output failed validation and was not delivered; an unenforceable `response_format` | `unknown_tool`, `schema_invalid`, `response_format_violation` |
| 429 | rate limit or this credential's concurrency share | `rate_limit_exceeded`, `concurrency_limit_exceeded` |
| 502 | upstream unreachable, reset or protocol-invalid | `backend_unreachable`, `backend_read_error` |
| 503 | gateway-wide capacity or memory budget | `overloaded` |
| 504 | request or backend deadline | `timeout` |

Upstream 429, 500, 503 and 504 statuses are passed through. Every 5xx produces
one `request_failed` log record with the request id, code, dispatch state
(`X-Baton-Dispatch`) and transport class. Full list:
[error codes and headers](../reference/error-codes.md).
