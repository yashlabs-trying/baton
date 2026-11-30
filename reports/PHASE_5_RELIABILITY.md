# Phase 5 — Reliability and fault tolerance

Date: 2026-11-30. Local CPU only; no GPU workload was started.

## 1. Failure handling changes

| Area | Change |
|---|---|
| Timeouts | `server.read_timeout`, configurable `write_timeout`, per-request `request_timeout`; backend header timeout retained |
| Client cancellation | context propagation through all three protocols; test verifies the backend call stops |
| Upstream cancellation | request context closes the upstream request; no detached goroutines |
| Retries | `backend.max_retries` (0–5) only before response headers; `Retry-After` honored and capped at 2 s; protocol corruption not retried |
| Delivery safety | retry/regeneration still forbidden after any client-visible byte; uncertain delivery recorded |
| Terminal streams | missing finish reason and `[DONE]` becomes `backend_stream_incomplete`, not a silent success |
| Limits | request body cap, response body cap, SSE event cap, tool-call buffer caps retained |
| Backpressure | global/per-tenant concurrency gate and per-tenant token bucket retained |
| Graceful shutdown | SIGTERM sets readiness to draining, then `http.Server.Shutdown` with configured timeout |

## 2. Retry correctness tests

`internal/backend/retry_test.go`:

| Test | Result |
|---|---|
| 503 then 200 on the next attempt | passes, exactly 2 upstream calls |
| 400 | no retry, exactly 1 call |
| Cancellation during backoff | stops promptly, no extra call |
| `Retry-After: 30` | delay capped; context deadline wins |
| Stream without finish/`[DONE]` | typed non-retryable incomplete-stream error |

Gateway-level tests additionally prove that a malformed SSE chunk is not retried and
that text delivered before a disconnect produces an error event with no regeneration.

## 3. Chaos and fault tests (local)

| Fault | Test | Result |
|---|---|---|
| HTTP 500/503/429 | backend + BatonBench reliability suite | typed errors, no corruption |
| Invalid JSON response | backend + BatonBench | typed `backend_bad_json` |
| Malformed SSE event | `TestGatewayMalformedSSE` | 502 `backend_bad_chunk` |
| Mid-stream disconnect | `TestGatewayTruncatedStreamAfterTextIsUncertain` | text forwarded, error event, no retry |
| Missing terminal event | `TestIncompleteStreamIsRejected` | typed failure |
| Client disconnect | `TestGatewayClientCancellationStopsBackend` | backend stops |
| Overload | existing admission tests | 503 without queue growth |
| Partial/truncated tool calls | existing raw tests + BatonBench | typed failure/recovery |
| Slow upstream | fault scenario + request deadline | deadline honored |
| Repeated upstream failure | bounded retries stop at configured budget | no amplification |

BatonBench local: reliability **6/6 pass** for direct, Baton, and Baton recovery.

## 4. Sustained stability (20 s shortened soak)

Linux/WSL (`reports/phase5/SOAK_linux.json`):

| Metric | Value |
|---|---:|
| Requests | 133,083 |
| Errors | 0 |
| RPS (mock) | 6,653 |
| Heap first → last | 2.01 → 2.28 MB (+0.26 MB) |
| Goroutines first → last | 151 → 135 |
| Latency samples | stable, no upward trend |

Windows (`reports/phase5/SOAK.json`): 202,491 requests, 0 errors, heap −0.07 MB,
goroutines 145 → 138. A harness recording array was found and disabled during the
soak; the gateway itself did not retain requests.

## 5. Remaining reliability risks

- SSE has no application-level acknowledgement; `uncertain_delivery` is the honest
  terminal state when a connection fails after bytes are sent.
- No distributed rate limit; per-process only.
- No circuit breaker/failover: no measured requirement yet.
- Long (12–15 h) soak and real-network chaos remain for the championship run.
- TLS handshake/failure modes were not live-tested.

## 6. Verdict

**GO for the local reliability suite.** Zero known data corruption, zero known
duplicate side effects from retry logic, zero cross-session state leakage, stable
memory/goroutines, correct cancellation and overload rejection. Production readiness
still requires the live qualification gates.
