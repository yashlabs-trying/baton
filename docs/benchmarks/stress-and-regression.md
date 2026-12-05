# Stress and regression (release candidate 0.3.0-rc.1)

The release build was not re-run on a GPU. Instead, the release gate checked
that it is as fast and as robust as the live-qualified build, and replayed the
live failures that the release changes. Sources:
`reports/release-candidate/REGRESSION_RESULTS.md`, `FINAL_BENCHMARKS.md`,
`FIXES_COMPLETED.md`, raw data in `reports/release-candidate/raw/`.

## What changed between the qualified build and the release

Only behaviour after a model's output fails validation (`invalid_output`
policies), the status codes for deadlines (504) and per-credential limits
(429), and an opt-in repair rule. For valid output, the request, streaming
and transport code paths are unchanged apart from one added branch after
validation and the error-status mapping.

## Results

| Area | What ran | Result |
|---|---|---|
| Performance vs qualification commit `4433b7e` | gateway-only, randomized arm order, 3 repetitions per point, pre-registered thresholds | **60/60 checks**, 0 failed requests in 162 samples |
| Unit and integration tests | `go test ./...`, 443 test functions in 30 packages | pass |
| Race detector | `go test -race ./...` | pass |
| Static analysis | `golangci-lint` (errcheck, ineffassign, staticcheck, unused), release vs qualification | 0 new findings |
| Fuzzing | 11 targets, including `FuzzInvalidOutputNeverBadGateway` | no crash; 115k–1.6M executions per target |
| Network fault matrix | 27 pre-registered cases: refused, DNS, TLS, EOF before/after dispatch, header timeout, stalls, upstream 429/503 echoing credentials, malformed JSON and chunks, truncated body, partial stream, slow upstream and client, client cancel, deadlines, idle close, backend restart, saturation | **27/27** |
| Qualification smoke | every Baton configuration against a mock, 55 cases | 55/55 |
| Tool-selector differential | Go selector vs the frozen Python reference | 18,000/18,000 |
| Invalid-output replay | 18 recorded live events × stream/non-stream × 3 policies | 0 × 502; 36/36 delivered byte-identical under `deliver` |
| Escape-repair safety | frozen 2,258-case held-out corpus | 0 false repairs |
| Keep-alive race | real OpenSSH tunnel, vLLM-shaped upstream with 5 s keep-alive | 90 s pool: 23/960 failures; 4 s default: 0/960 |
| Network soak | release binary, 30 min: small, streaming, 1 MiB and 120-tool requests | **1.55 M requests, 0 failed**; file descriptors 6 → 6 |
| Adversarial soak | 10 min, 15 fault classes | 75,839 requests, 0 unexpected outcomes |
| In-process soak | 30 min mixed + 10 min adversarial | 3.45 M requests, pass |
| Container smoke | image from the Dockerfile: health, readiness, 401, plain, stream, catalog, structured output, cancel, graceful stop, version, token absent from logs | 11/11 (see note) |
| Release build | reproducible archives built twice | identical `SHA256SUMS` |

Note on the container: in the build sandbox, a TLS-intercepting proxy broke
`apk` inside the Docker build, so the image was built from the same Dockerfile
plus two lines that trust the sandbox CA. The unmodified Dockerfile must be
built once on a normal host before the image is published; see the release
checklist.

## Toolchain update (go1.24 → go1.26.11)

After the release-candidate gate, `govulncheck` found 25 reachable
standard-library vulnerabilities in a go1.24.13 build (Go 1.24 no longer
receives fixes), so the release is built with go1.26.11; the `go 1.24`
language line is unchanged. No Go source changed. Re-verification of the
go1.26.11 build (`reports/launch/raw/toolchain_gate/`):

| Check | Result |
|---|---|
| `govulncheck` (source and release binaries) | no vulnerabilities |
| Build, vet, module integrity, unit and integration tests, race detector | pass |
| Fuzzing, all 24 targets × 8 s | no crash |
| Selector differential | 18,000/18,000 |
| Qualification smoke | 55/55 |
| Network fault matrix | 27/27 |
| Gateway-only performance vs the go1.24.13 build of the same code, pre-registered thresholds, 3 interleaved repetitions | 59/60: single-client throughput 0.94× (threshold 0.95×) — one repetition at 2,513 vs 2,718 req/s; the other two at 1.00× and 1.02× |
| Confirmation of that point, 10 interleaved repetitions | 0.985× (2,649 vs 2,690 req/s median; ranges 2,574–2,787 vs 2,584–2,746); p50 0.339 vs 0.336 ms |
| Reproducible release archives | identical `SHA256SUMS` across two builds |

The first-run miss is reported as a gate failure, not hidden; the larger
confirmation run puts the point within the threshold and within run-to-run
spread.

## Gate runs and failures

The gate was run four times. Every failure was in the verification harness or
caused by editing the tree during a run (for example, the release build
correctly refused a dirty tree); none was a product defect. The full log is in
`REGRESSION_RESULTS.md`.

## Rerun the gate

```bash
BASE_REF=4433b7e bash scripts/release_gate.sh     # see the script header for options
```
