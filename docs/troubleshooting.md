# Troubleshooting

Start with three things: the HTTP status and `error.code`, the
`X-Request-Id` (it matches the `request_id` in Baton's logs), and
`curl -s http://<baton>/readyz`.

## Startup

| Message | Cause and fix |
|---|---|
| `fatal: open configs/baton.yaml: no such file or directory` | Baton was started from another directory. Pass `-config` with the right path, or start it from the archive or repository root. |
| `fatal: auth token env BATON_TOKEN is empty` | export the variable named by `auth.tokens[].token_env`. |
| `fatal: config: yaml: unmarshal errors: … field adr not found in type controlplane.ServerConfig` | a typo or a key from another version; unknown keys are errors. Compare with the [reference](configuration/reference.md). |
| `fatal: model profiles: open profiles/models: no such file or directory` | `server.profiles_dir` is relative and Baton was started from another directory. Start it from the archive or repository root, or use an absolute path. |
| `fatal: model profile "…" not found (available: […])` | `model.id` is not a profile under `server.profiles_dir`. |
| `fatal: backend host "…" is not in allowed_backend_hosts` | add the host to `security.allowed_backend_hosts`. |
| `cache_isolation` key error | the key variable must hold at least 32 bytes. |
| `sessions.sqlite_path is no longer supported` | remove it; use `sessions.journal_path` if you want a journal. |

Run `batonctl configcheck -config <file>` to check a file without starting
the server.

## Requests

| Symptom | Cause and fix |
|---|---|
| 401 `invalid_api_key` | send `Authorization: Bearer <token>` with a configured token. A wrong token is rejected even when `auth.required` is false. |
| 415 `unsupported_media_type` | send `Content-Type: application/json`. |
| 400 `model_not_found` | use a served name; the message lists them. Add client-specific names to `model.aliases`. |
| 400 `invalid_request` … `duplicate_key` / unknown field | the client sent a duplicate JSON key or a field Baton does not accept. For a vendor field, add it to `security.allowed_unknown_fields`. |
| 422 `unsupported_capability` | a feature Baton does not support (e.g. `n > 1`, stateful Responses). |
| 403 `tool_not_allowed` | the request declares a tool outside the token's or gateway's allowlist. |
| 413 `request_too_large` | raise `server.max_body_bytes` (and your proxy's limit), or send less context. |
| 429 `rate_limit_exceeded` | the tenant exceeded `rate_limit_rps` / `rate_limit_burst`. |
| 429 `concurrency_limit_exceeded` | the tenant exceeded `max_concurrent_per_tenant`. |
| 503 `overloaded` | the gateway is at `max_concurrent` (or a memory budget). Add capacity or lower client concurrency. |
| 504 `timeout` | `server.request_timeout` or `backend.timeout` passed; check upstream queueing. |

## Upstream

| Symptom | Cause and fix |
|---|---|
| 502 `backend_unreachable`, `X-Baton-Dispatch: not_dispatched` | Baton cannot connect: wrong `base_url`, server down, firewall. Inside Docker, `127.0.0.1` is the container itself. |
| 502 `backend_read_error` / `backend_stream_incomplete` | the upstream closed or truncated the response. Check the inference server's logs for crashes or OOM. |
| sporadic 502 after idle periods | the keep-alive close race. Keep `backend.idle_conn_timeout` below the upstream's keep-alive (default 4 s for self-hosted names). Check `backend.name` is `vllm`/`sglang`/… so the default applies. |
| `/readyz` 503 `backend_unhealthy` | the upstream health endpoint failed. |
| upstream 401 | set `backend.api_key_env` to the variable holding the inference server's key. |

## Tool calls

| Symptom | Cause and fix |
|---|---|
| 200 with `X-Baton-Invalid-Output: delivered` | the model's call failed validation; `X-Baton-Error-Code` says why. Your agent should return an error to the model instead of executing it. Set `invalid_output: reject` to get 422 instead. |
| 422 `unknown_tool` / `schema_invalid` | the same under `invalid_output: reject`; `error.details` has per-call violations. |
| no tool calls at all on vLLM | vLLM needs `--enable-auto-tool-choice --tool-call-parser <parser>`. |
| tool calls appear as text | the upstream did not parse them (wrong parser for the model), or use `execution: raw` with a Qwen2.5 profile. |
| streamed text arrives but tool calls appear only at the end | expected: calls are released after validation. |

## Logs and metrics

- No log line per successful request is expected: Baton logs failures only.
  Use `/metrics` or your proxy's access log. `telemetry.transport_trace: true`
  logs every upstream attempt; `-log-level debug` adds detail.
- `baton_invalid_output_total`, `baton_errors_total{code}` and
  `baton_failures_total{class}` tell you which side failures come from.

Still stuck? Open an issue with the request id, the status, `error.code`, the
relevant log records and your config with secrets removed.
