# Metrics

`GET /metrics` serves Prometheus text exposition when `telemetry.metrics` is
true (the default). It needs no token, so expose it only to your monitoring
network. Latencies are in milliseconds. A metric appears once it has a value;
experimental features add their own series only when enabled.

## Traffic and latency

| Metric | Type | Labels | Meaning |
|---|---|---|---|
| `baton_requests_total` | counter | `tenant`, `model`, `backend`, `execution`, `stream` | inference requests handled |
| `baton_inflight_requests` | gauge | — | requests admitted and executing |
| `baton_request_duration_ms` | histogram | — | end to end, as seen by Baton |
| `baton_ttft_ms` | histogram | — | time to first content byte delivered, including upstream latency |
| `baton_upstream_ms` | histogram | — | upstream call duration |
| `baton_gateway_prebackend_ms` | histogram | — | Baton's own work before the upstream returns headers |
| `baton_gateway_postbackend_ms` | histogram | — | Baton's validation and commit work after the upstream finished |
| `baton_gateway_commit_latency_ms` | histogram | — | tool-call commit latency |
| `baton_attempts_per_request`, `baton_physical_attempts_per_request` | histogram | — | regenerations and upstream HTTP attempts per request |
| `baton_tokens_total` | counter | `kind` (`prompt`, `completion`), `model` | as reported by the upstream |

`prebackend` + `postbackend` isolate the gateway's cost from inference time;
TTFT and duration include the upstream.

## Errors and admission

| Metric | Labels | Meaning |
|---|---|---|
| `baton_errors_total` | `code` | typed errors returned |
| `baton_failures_total` | `class` | failures by class: `gateway`, `backend`, `protocol`, `model_output`, `client`, `unknown` |
| `baton_auth_failures_total` | — | 401s |
| `baton_request_decode_errors_total` | — | requests rejected by the strict decoder |
| `baton_rate_limited_total` | `tenant` | 429 `rate_limit_exceeded` |
| `baton_tenant_limited_total` | `tenant` | 429 `concurrency_limit_exceeded` |
| `baton_overload_total` | `tenant` | 503 `overloaded` (gateway full) |
| `baton_memory_admission_rejected_total` / `baton_memory_admission_wait_ms` | `tenant` / — | memory admission rejections / queue wait |
| `baton_body_budget_rejected_total` | `tenant` | `max_inflight_body_bytes` rejections |
| `baton_budget_rejections_total`, `baton_tracked_sessions` | `code` | session budgets |
| `baton_panics_total` | — | recovered handler panics (should stay 0) |

## Tool calls

| Metric | Labels | Meaning |
|---|---|---|
| `baton_tool_calls_total` | `result` (`valid`, `invalid`) | model tool calls seen |
| `baton_tool_calls_validated_total` | — | calls validated |
| `baton_invalid_output_total` | `action` (`delivered`, `rejected`), `code` | invalid model output and what the policy did |
| `baton_schema_violations_total` | `code` | schema violations by keyword (`schema_type`, `schema_required`, …) |
| `baton_repairs_total` | `level`, `kind` | structural repairs applied |
| `baton_recovery_total` | `level`, `outcome` | recovery-ladder steps (regeneration, transport retry, final failure) |
| `baton_tool_allowlist_denied_total` | `tenant` | requests rejected for disallowed tools |
| `baton_schema_cache_hits`, `_misses`, `_evictions`, `_entries`, `_bytes` | — | compiled-schema cache |

## Useful queries

```promql
# share of model tool calls that were invalid
sum(rate(baton_tool_calls_total{result="invalid"}[5m])) / sum(rate(baton_tool_calls_total[5m]))

# gateway's own p99 work before the upstream call
histogram_quantile(0.99, sum by (le) (rate(baton_gateway_prebackend_ms_bucket[5m])))

# who is being throttled
sum by (tenant) (rate(baton_rate_limited_total[5m]) + rate(baton_tenant_limited_total[5m]))
```

## Logs

Logs complement metrics: JSON lines on standard output, at `telemetry.log_level`
(startup failures are printed to standard error as `fatal: …`).

| Record | Level | When | Fields (no content) |
|---|---|---|---|
| `baton listening` | INFO | startup | addr, model, backend, execution, mode, version |
| `request_failed` | ERROR | every 5xx | request_id, status, code, retryable, attempts, elapsed_ms, backend, upstream_status, dispatch, stale_conn, transport_class |
| `model_output_invalid` | WARN | invalid model output | request_id, policy, action, code, calls, invalid_calls, tool |
| `transport_attempt` | INFO | each upstream attempt, with `telemetry.transport_trace` | connection reuse, idle age, timings, dispatch |
| `shutting down` | INFO | SIGTERM/SIGINT | — |

There is no per-request access log for successful requests; use the
metrics, or your reverse proxy's access log.
