# Reliability results — Phases G and H

Live vLLM upstream throughout. Raw: `raw/phaseG_failure_injection.json`,
`raw/phaseG_abort_isolated.json`, `raw/phaseH_stress.json.gz`,
`raw/leakscan.txt`, gateway logs `raw/logs/*.log.gz`, configs `raw/configs/`.
Scripts: `raw/scripts/gtest.py`, `g34.py`, `stress.py`, `leakscan.sh`.

## Phase G — failure injection

| Test | Setup | Result | Verdict |
|---|---|---|---|
| G1 keep-alive race (ASC-001/ASC-003) | 15 bursts × 16 requests, 4.95–5.08 s idle between bursts (vLLM/uvicorn keep-alive = 5 s); three clients in parallel: Baton default (4 s idle close), Baton with the old 90 s idle, Direct | Baton 4 s: 239/240 OK; all 240 upstream attempts were 200 on fresh connections (0 reused after idle). Baton 90 s: 240/240 OK; 12 connections reused at 4.99 s idle, none failed. Direct: 237/240 (1 `RemoteProtocolError`, 2 `ReadError`) | The 1 Baton-arm client error is on the client→Baton hop (Baton logged no failure; the harness's httpx pool also expires idle connections at 5 s) → **harness**. The keep-alive race was **not reproduced live** at this sample size. The 4 s default removes the reuse window by construction. ASC-001 stays **unresolved** |
| G2 upstream down | Baton → port with nothing listening; canary upstream API key and canary client token | 5/5 → `502 backend_unreachable`, `X-Baton-Dispatch: not_dispatched`, `request_failed` record with `transport_class: refused`; upstream address shown as `[upstream]`; no canary in body or logs | Pass |
| G3 backend timeout | backend timeout 3 s, 1,500-token generation; run with GPU otherwise idle | `502 code: timeout`, `X-Baton-Dispatch: dispatched_unknown`; vLLM running requests 0 within 1.5 s (generation cancelled) | Pass on cancellation; status should be 504 (F-2, P2) |
| G4 client disconnect mid-stream | client reads 5 SSE events of a 1,500-token stream, then closes; GPU otherwise idle | Baton: vLLM running 1 → 0 in 0.22 s. Direct: same, 0.22 s | Pass (abort propagates as fast as Direct) |
| G5 malformed / unauthorized / oversized | invalid JSON, no token, wrong token, 17 MiB body, unknown model, invalid tool schema, empty messages | 400, 401, 401, 413, 400 (`model_not_found` listing served models), 400 (`invalid_tool_schema`), 400; no token or "Bearer" value echoed in any body | Pass |
| G6 per-tenant concurrency | `max_concurrent_per_tenant: 2`, 8 parallel requests | 2 × 200, 6 × 503 with `Retry-After: 1` | Pass (shedding works); 429 would be the conventional status (F-3, P3) |
| Credential leakage scan | grep every gateway log written during qualification for canary tokens, upstream key and `Bearer` values | 0 hits in every Baton, Bifrost, LiteLLM and vLLM log; `transport_attempt` and `request_failed` records carry no credentials or upstream URLs | Pass |
| Request tracing | `transport_trace: true` on every Baton instance | One content-free `transport_attempt` record per upstream attempt (reuse, idle ms, connect/write/first-byte ms, status, dispatch); one `request_failed` record per 5xx (code, dispatch, transport class) | Pass — every Baton-originated failure in this run is attributable from its record |

All 25 Baton-originated 5xx records in the run, by code: `unknown_tool` 11
and `schema_invalid` 7 (strict-mode rejections of model output, F-1),
`backend_unreachable` 5 (G2, injected), `timeout` 2 (G3 and its isolated
re-run, injected). Across all Baton instances there were 6,776 upstream
`transport_attempt` records; the only ones without an HTTP response are the 7
injected failures. No transport failure occurred against the live upstream.

## Phase H — 10-minute mixed stress, shutdown, restart

| Item | Result |
|---|---|
| Load | 600 s, 12 concurrent workers through Baton (transparent): 50% streaming chat (temperature 0.7), 30% tool-calling requests with the agent tool set, 20% ~4k-token context requests |
| Requests | **5,020 sent, 5,020 OK** (stream 2,525/2,525 with `[DONE]`; tools 1,524/1,524; long-context 971/971) |
| Baton process (sampled every 10 s) | RSS 20.2 → 22.5 MiB (flat after warm-up), threads 37 constant, open FDs 30 constant — no growth trend |
| Graceful shutdown | SIGTERM with 8 streams in flight: **8/8 completed with `[DONE]`**; a new connection 0.3 s after SIGTERM was refused immediately (2 ms, no hang); process exited 1.6 s after SIGTERM |
| Restart | ready (`/v1/models` 200) **36 ms** after launch; first streamed request after restart OK |

## Summary

No P0 reliability defect. Cancellation, input validation, credential hygiene,
failure records, sustained load and graceful restart all behaved correctly on
live inference. Open items: F-1 (strict-mode 502 on invalid model output, P1),
F-2 (timeout status, P2), F-3 (limit status, P3), and ASC-001, which remains
unresolved because it could not be reproduced without the original SSH-tunnel
topology.
