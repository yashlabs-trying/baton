# Operations guide

Single-process gateway in front of one OpenAI-compatible inference backend (or
a pool of identical replicas). No Kubernetes, Redis, or external queue is
required. Installation: [installation](../getting-started/installation.md).

## 1. Start

```bash
export BATON_TOKEN="$(openssl rand -hex 32)"
export VLLM_API_KEY=...          # only if your upstream needs a key
./baton -config configs/baton.yaml
```

Point an OpenAI-compatible client at `http://127.0.0.1:8080/v1` with
`Authorization: Bearer $BATON_TOKEN`.

Health and readiness:

```bash
curl -s http://127.0.0.1:8080/healthz   # liveness, always 200 while the process runs
curl -s http://127.0.0.1:8080/readyz    # backend health; 503 while draining/unhealthy
curl -s http://127.0.0.1:8080/metrics   # Prometheus text
```

## 2. Configuration

Validated at startup; unknown fields and unsafe combinations are rejected.
Every key with its default: [configuration reference](../configuration/reference.md).

| Section | Key | Meaning |
|---|---|---|
| `server` | `read_header_timeout` | slowloris guard (required positive) |
| | `read_timeout` | request-read deadline |
| | `write_timeout` | whole-response deadline; keep `0` for long streams |
| | `request_timeout` | end-to-end client deadline; `0` disables |
| | `max_header_bytes` | header size cap |
| | `tls_cert_file` / `tls_key_file` | both or neither; TLS 1.2 minimum |
| `backend` | `timeout` | upstream response-header wait (504 `timeout` when exceeded) |
| | `max_response_bytes` | non-streaming body cap |
| | `max_retries` | 0–5, only before response headers; never after delivery |
| | `retry_backoff` | base backoff; `Retry-After` honored and capped |
| | `capabilities.*` | declared, not guessed |
| `reliability` | `mode` | `strict` (text streams) or `strict_full` (whole turn buffered) |
| | `regeneration` | opt-in bounded model retry; off by default; exclusive with backend retries |
| | `budgets` | opt-in session limits (turns/duration/tokens/repeats) |
| `security` | auth, rate limit, concurrency, tool allowlist, host allowlist |
| `sessions` | in-memory repeat counters, optional `journal_path` JSONL, inferred-session opt-in |
| `context` | `mode`: `off` or `observe` (pressure headers; no early rejection) |
| `telemetry` | log level, Prometheus, OTLP/HTTP JSON endpoint |

Execution/capability consistency is enforced: `execution=native` requires
`native_tool_parsing`; `execution=raw` requires `raw_completion`.

## 3. Retry and delivery rules

- A retry is allowed only before any byte reaches the client.
- Pre-header transport failures (connection refused/reset, 429, 5xx) may be
  retried up to `backend.max_retries`; protocol corruption (bad JSON/SSE) is not.
- After text or tool-call bytes are delivered, a failure marks the turn
  `uncertain_delivery`; no retry or regeneration follows.
- Upstream 429/500/502/503/504 and `Retry-After` are preserved when the failure
  happens before delivery; the client keeps the upstream error class.
- `reliability.regeneration` and `backend.max_retries` are mutually exclusive:
  one request-wide budget, not stacked layers.
- `X-Baton-Attempts` is returned on non-streaming success and on streaming
  responses where no text was sent before commit.
- Side-effectful tool execution is outside Baton; exactly-once is not claimed.

## 4. Metrics that matter

- `baton_inflight_requests`, `baton_requests_total`, `baton_errors_total`, `baton_invalid_output_total`
- `baton_overload_total` (503), `baton_tenant_limited_total` / `baton_rate_limited_total` (429)
- `baton_gateway_prebackend_ms`, `baton_gateway_postbackend_ms`, `baton_upstream_ms`
- `baton_ttft_ms`, `baton_request_duration_ms`
- `baton_tool_calls_total`, `baton_schema_violations_total`, `baton_repairs_total`
- `baton_recovery_total`, `baton_failures_total{class}`
- `baton_budget_rejections_total`, `baton_tracked_sessions`

TTFT and request duration include backend latency; pre/post-backend histograms
isolate gateway work. Full list: [metrics](../reference/metrics.md).

## 5. Security assumptions

- Bearer tokens map to tenants; comparison is constant time.
- Backend URL is operator configuration; optionally allowlist hosts.
- Prompt text and tool arguments are not persisted or logged by default.
- Errors are redacted; do not enable prompt persistence (rejected).
- Baton is not a sandbox and does not guarantee exactly-once tool execution.
- TLS terminates at Baton or a trusted local proxy; no mTLS is added.

## 6. Deployment

- Release archives for Linux, macOS and Windows: `scripts/build_release.sh`
  (reproducible; see [installation](../getting-started/installation.md)).
- Container: `Dockerfile` (distroless, non-root); see [Docker](docker.md).
- systemd: [Linux service](linux.md); TLS and access logs: [reverse proxy](reverse-proxy.md).
- `/readyz` returns 503 while draining; SIGTERM triggers `SetDraining` then
  bounded `http.Server.Shutdown`.
- The optional session journal (`sessions.journal_path`) is local state; keep it on a private volume and rotate it externally.

## 7. Troubleshooting

| Symptom | Check |
|---|---|
| 401 | `Authorization: Bearer $BATON_TOKEN`; token env resolved |
| 413 | `server.max_body_bytes` vs request size |
| 429 | this credential's rate or concurrency share; `baton_rate_limited_total`, `baton_tenant_limited_total` |
| 503 `overloaded` | gateway-wide concurrency or memory budget; `baton_overload_total` |
| 422 `schema_invalid` / `unknown_tool` | model output failed validation under `invalid_output: reject`; see `model_output_invalid` log record |
| 200 with `X-Baton-Invalid-Output: delivered` | same, under the default `deliver` policy |
| 502 `backend_unreachable` | backend URL, allowlist, health endpoint; `X-Baton-Dispatch` says whether it was sent |
| 502 `backend_stream_incomplete` | upstream omitted finish reason and `[DONE]` |
| 504 `timeout` | `server.request_timeout` or `backend.timeout` |
| `readyz` 503 | backend unhealthy or process draining |
| Slow streams | `write_timeout` may cut them; keep it 0 unless required |

More symptoms: [troubleshooting](../troubleshooting.md).

## 8. BatonBench

```bash
make build
python3 -m benchmarks.batonbench --profile local --conditions direct,baton,baton_recovery
```

See `benchmarks/batonbench/README.md` for profiles, LiteLLM wiring, gates, and
evidence files, and [reproducibility](../benchmarks/reproducibility.md).
