# Regression results — release candidate 0.3.0-rc.1

All runs on the code of commit `afaedd3` (Go code identical to `4dc575c`,
which run 1 measured; later commits change only docs, configs, scripts and
evidence). Gate: `scripts/apex_final_verify.sh` with `BASE_REF=4433b7e` (the
frozen qualification commit). Host: 2 vCPU, 8 GB, Linux, go1.24.7, Docker
29.9.3. Evidence: `raw/gate_run*`.

| Area | What ran | Result |
|---|---|---|
| Module integrity | `go mod download/verify`, `go mod tidy` unchanged | PASS |
| Build, vet | `go build ./...`, `go vet ./...` | PASS |
| Unit + integration suite | `go test -count=1 ./...` — 443 test functions (429 at 4433b7e) across 30 packages | PASS |
| Race detector | `CGO_ENABLED=1 go test -race -count=1 ./...` | PASS |
| Static analysis | `golangci-lint` (errcheck, ineffassign, staticcheck, unused), full output, RC vs 4433b7e | 405 findings at 4433b7e, **0 new** in the RC after fixing the 5 the new code introduced. Pre-existing: 216 in tests, 133 in tools/benchmarks, 56 in production code — unchecked `Close`/`io.Copy` (28), style suggestions (De Morgan, merge declarations), empty branches, 7 unused fields/functions and 4 ineffectual assignments; reviewed, none is a correctness defect, none changed in this release |
| Fuzzing (gate, 30 s each) | 11 targets incl. the new `FuzzInvalidOutputNeverBadGateway` and `FuzzDoubleEscapeSafety`; plus 45–60 s standalone runs of the parser, SSE decoder, body reader, coercion and escape targets | PASS, no crash; 115k–1.6M executions per target. One finding during development: names with invalid UTF-8 cannot round-trip through JSON — the property was corrected to compare JSON-normalized strings (any JSON encoder, including vLLM's, does the same) |
| Selector differential | Go selector vs the frozen Python reference, 18,000 cases, 4 hash seeds | 18,000 / 18,000 match |
| Qualification smoke (binary) | all Baton arms against a mock, 55 cases | 55 / 55 |
| Network fault matrix (binary) | 27 preregistered cases: refused, DNS, TLS, EOF before/after dispatch, header timeout, stalls, upstream 429/503 echoing credentials, malformed JSON/chunks, truncated body, partial stream, slow upstream/client, client cancel, request deadline, idle close, backend restart/replacement, reload, saturation, resource release | 27 / 27; expectation table updated only for the two intended 502→504 changes (`reports/release-candidate/fault_matrix_expectations_rc.jsonl`) |
| Recorded failure replays | R-1: 18 invalid-output events × stream/non-stream × 3 policies; R-5: 5 escape corpora; R-4: SSH-tunnel topology | see `FIXES_COMPLETED.md` — 0 × 502, 36/36 delivered unchanged; 0 false repairs on the frozen 2,258-case corpus; 0/960 failures with the default pool |
| Streaming compatibility | stream cases in the suite, fault matrix (`partial_stream`, `malformed_stream_chunk`, `idle_stall_mid_stream`, `slow_client`), smoke `stream`, invalid-output stream tests (text before calls, split arguments) | PASS |
| Authentication and credential leaks | 401 for missing/wrong token; per-credential allowlist never bypassed by `deliver` (stream and non-stream); `upstream_503_echoing_credentials`; container log scanned for the run's random token; repository history, release binaries and image layers scanned for credential patterns | PASS — history contains only test canaries (`sk-CANARY-…`, `sk-live-ABCDEF…` in redaction tests); binaries and image clean |
| Connection pool | `upstream_idle_close`, `backend_restart`, `eof_before_dispatch`; R-4 tunnel (4 s default: 0 reuses after ≥ 4 s idle, 0 failures) | PASS |
| Request cancellation | `client_cancel`, `exec_then_disconnect`, `request_deadline`/`response_header_timeout` with upstream cancellation asserted; container `cancel` | PASS |
| Rate and concurrency limiting | rate limiter 429; per-tenant concurrency 429 vs global 503; memory admission per-tenant 429 vs global 503; `saturation` | PASS |
| Graceful shutdown | `gateway_restart_as_reload`; container `docker stop` exit 0 | PASS |
| Container smoke | image built from the Dockerfile (+ sandbox CA, see limitations); healthz, readyz, 401, plain, stream, catalog selection, structured valid/violation (422), unenforceable schema (422, no upstream call), cancel, graceful shutdown, version string, token absent from logs | 11 / 11 |
| Performance vs frozen qualification commit | gateway-only gate, 162 samples, preregistered thresholds | PASS 60 / 60 (`FINAL_BENCHMARKS.md`) |
| Release build | `scripts/build_release.sh`: linux amd64/arm64, darwin arm64, windows amd64 + `SHA256SUMS` + build manifest, clean tree | PASS (run 2) |
| Soak | in-process 30 min mixed + 10 min adversarial (3.45 M requests); 30 min network soak of the release binary (1.55 M requests: small, stream, 1 MiB, 120-tool catalog); 10 min adversarial network soak (75,839 requests across 15 fault classes) | **PASS** — network soak 0 failed requests, FDs 6 → 6, RSS last quarter / second quarter 0.99; in-process: goroutines back to 3 and heap 37 → 9 MiB at idle; adversarial: 0 unexpected outcomes, RSS 70 → 77 MiB, FDs 42 → 42 |

## Gate runs

| Run | Commit | Steps | Overall |
|---|---|---|---|
| 1 | 4dc575c | everything incl. performance and fuzz | FAIL: container smoke (2 harness checks, fixed) and release build (tree dirtied by doc edits during the run) |
| 2 | afaedd3 | all but performance/fuzz | release build PASS; container smoke FAIL: sandbox Dockerfile copy was stale (version string check caught it) |
| 3 | afaedd3 | all but performance/fuzz | container smoke PASS 11/11; release build refused (evidence files written into the tree during the run) |
| 4 | 6b20688 | all but performance/fuzz/docker, with SOAK=1 | every step PASS except the release build, refused because the R-4 tool scripts were edited during the run; release build re-run on the final commit (below) |

Final release build: `scripts/build_release.sh` on a clean tree at `a41847c` (version 0.3.0-rc.1), 8 binaries; built twice, **identical SHA256SUMS** (reproducible). `raw/release_build/`.

Every failure above was in the verification harness or caused by editing the
tree during a run; none was a product defect. The fixes to the harness are in
commit `afaedd3`.
