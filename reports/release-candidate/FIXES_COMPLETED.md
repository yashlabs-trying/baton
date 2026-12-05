# Fixes completed — release candidate 0.3.0-rc.1

Branch `feature/final-release-candidate` from `4433b7e` (final qualification).
Every change answers a defect recorded in `reports/final-qualification/`.
Status per defect: **FIXED**, **MITIGATED**, **DISABLED** or **UNRESOLVED**.

| ID | Defect (severity) | Status | Change | Evidence |
|---|---|---|---|---|
| R-1 / F-1 / ASC-021 | Strict mode turned invalid model tool calls into a terminal HTTP 502 (P1) | **FIXED** | `reliability.invalid_output: deliver` (default) returns the model's calls unchanged with `X-Baton-Invalid-Output: delivered` + diagnostics and a `model_output_invalid` log record; `reject` → 422; `regenerate` → bounded regeneration, then 422. Never delivered: names outside a tool allowlist, tool_choice / parallel_tool_calls violations, size limits, raw-path parse failures | Replay of all 18 recorded events (below); 10 new tests (`internal/gateway/invalidoutput_test.go`, `toolcatalog_test.go`); fuzz target `FuzzInvalidOutputNeverBadGateway` |
| R-3 / F-2 / ASC-022 | Backend/request deadline returned 502 (P2) | **FIXED** | 504 for `context.DeadlineExceeded` and transport timeouts; `X-Baton-Dispatch` unchanged | `TestBackendDeadlineIs504`; fault matrix `request_deadline`, `response_header_timeout` → 504 with `UpstreamCanceled: true` (27/27 cases pass) |
| R-7 / F-3 / ASC-023 | Per-tenant concurrency limit returned 503 (P3) | **FIXED** | `security.ErrTenantBusy` → 429 `concurrency_limit_exceeded` + `Retry-After: 1`; per-tenant admission-queue share → 429; global overload stays 503 | `TestTenantLimit429GlobalOverload503`, `TestP137TenantWaiterCap` |
| — | All other model-output rejections were 502 (`too_many_tool_calls`, `tool_call_too_large`, `buffer_limit_exceeded`, `response_format_violation`, `tool_choice_violation`, …) | **FIXED** | 422; 502 now means an upstream/transport failure only | updated tests; container smoke `structured_violation` → 422 |
| R-5 / F-4 | Escape repair falsely changed single-line text mentioning `\n` (6/1,326) | **FIXED** (feature stays opt-in) | two abstention rules: prose around a `\n` escape; a single `\n` escape repaired only at a block boundary | frozen acceptance corpus 2,258 cases: **0 false repairs, 0 wrong-content** (previous rule 14 + 1); all 6 live task wins preserved |
| R-6 / F-5 | Tool-selection retention below 99% (P2) | **UNRESOLVED** (feature stays experimental, off) | No policy change. Shipped configs now recommend `k: 16` | 11 variants evaluated offline on 5,894 BFCL requests; best at 100 tools 98.0% (k32 + name boost); 10 of 31 misses share no word with the request — lexical selection cannot reach 99% |
| R-4 / F-8 / ASC-001 | Twelve unexplained 502s in championship round r3 (P2) | **MITIGATED** — mechanism reproduced and eliminated; the historical event itself remains unattributable | No code change (the 4 s idle default from Operation Ascension is the mitigation) | Real OpenSSH `-L` tunnel reproduction (below) |
| R-8 / F-11 / ASC-024 | Verifier needs user namespaces; RunPod forbids them (P3) | **MITIGATED** (documented) | `docs/KNOWN_LIMITATIONS.md`; sandbox never disabled | — |
| R-2 | Release notes must describe strict-mode and feature scopes | **FIXED** | `README.md`, `CHANGELOG.md`, `docs/CONFIGURATION.md`, `docs/KNOWN_LIMITATIONS.md` | — |
| — | Container smoke checks were wrong (form content type hit 415 before auth; curl reported `100` instead of a cancel) | **FIXED** (harness) | `-H Content-Type: application/json` on the auth check; `Expect:` disabled on the cancel check | pre-existing on the baseline binary (415 for both) |

## R-1 replay — the 18 recorded invalid-output events

Source: `reports/final-qualification/raw` (9 from Phase B arms C/D, 9 from
Phase E k8/k16). Each event replays the recorded request (messages, tools,
gateway config) against a scripted upstream that returns the model output
reconstructed from the recorded diagnostics (names, per-call validity,
violation path; argument values from the Direct arm's transcript of the same
hallucinated call where recorded, otherwise synthesized to produce exactly the
recorded violation). Non-streaming and streaming. Tool:
`tools/release/replay_invalid.py`; raw: `raw/r1_replay18_*.jsonl`.

| Binary / policy | Non-streaming | Streaming | HTTP 502 | Calls delivered byte-identical |
|---|---|---|---|---|
| 4433b7e (qualification) | 18 × 502 | 18 × 502 | **36** | 0 |
| RC, default (`deliver`) | 18 × 200 | 18 × 200 (all `[DONE]`, finish `tool_calls`) | **0** | **36/36** (incl. the valid calls in the mixed batch) |
| RC, `reject` | 18 × 422 | 18 × 422 | 0 | — (error code matches the recorded code 36/36) |
| RC, `regenerate` (max 1) | 18 × 422 | 18 × 422 | 0 | — (2 upstream calls each; 1 event ends with `parallel_tool_calls_disabled` because regeneration disables parallel calls) |

The baseline reproducing 36/36 × 502 shows the reconstruction triggers the
same failure as the live run.

## R-4 — SSH-tunnel reproduction

Topology of the championship: client → gateway → **OpenSSH `ssh -L` tunnel**
→ vLLM-shaped upstream (uvicorn with vLLM's 5 s keep-alive, 300 ms per
request). 60 bursts × 16 concurrent requests per arm, all three arms firing
together each burst (interleaved), gaps of 4.85–5.15 s. `ssh -vvv` tunnel log,
sshd log, Baton `transport_trace`, upstream connection/request log. Loopback
tunnel (no internet RTT, no GPU). Tool: `tools/release/r4_tunnel/`; raw:
`raw/r4_tunnel_local/`.

| Arm | Requests | Failed | Failure | Reached upstream |
|---|---|---|---|---|
| Direct over tunnel (pooled client, 90 s keep-alive) | 960 | **27 (2.8%)** | `RemoteProtocolError` | 0 of 27 |
| Baton over tunnel, `idle_conn_timeout: 90s` (championship-era default) | 960 | **23 (2.4%)** | 502 `backend_unreachable`, `X-Baton-Dispatch: dispatched_unknown`, `stale_conn: true`, transport class `eof` | 0 of 23 (upstream saw exactly the 1,897 successful Baton requests) |
| Baton over tunnel, default (4 s for vLLM) | 960 | **0** | — | 960 of 960 |

All 23 Baton failures were on pooled connections reused after **4.98–5.02 s**
idle: the request was written into a connection the upstream was closing at
its 5 s keep-alive, and the close arrived through the tunnel as EOF. With the
4 s default Baton never reused a connection idle ≥ 4 s (0 reuses), and no
request failed.

What this establishes: the keep-alive close race reproduces on the
championship topology at a rate (2.4%) of the same order as round r3 (12
failures), it originates in the upstream's keep-alive close (not in Baton's
logic, and the direct client suffers it too), lost requests never reach the
model, and the shipped default removes it. What it cannot establish: that the
twelve historical failures were this race — round r3 recorded only aggregates,
and its 3.4–4.9× slower successful requests are not explained by it. ASC-001
is therefore **mitigated, not fixed**, and stays open for attribution.

Diagnostic gap found: Baton does not forward the client's `X-Request-ID` to
the upstream, so per-request joins rely on Baton's own records and counts.
Recorded as a follow-up, not changed in this release.
