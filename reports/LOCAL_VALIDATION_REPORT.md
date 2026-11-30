# Local validation report

Date: 2026-11-30. Repository: local Baton snapshot (Phases 1–1.5 preserved).
Branch: `feature/phase2-6-completion` in worktree `baton-phase2-6`.
Environment: Windows 11 + WSL2 Ubuntu, 8 logical CPUs, no GPU. Go 1.27.0.
BatonBench: Python 3.13 (Windows) / 3.14 (WSL), standard library only.

## 1. Repository and baseline

- The original tree had no Git metadata. A baseline commit was created before any
  change so every Phase 1/1.5/2/3 report, trace, and benchmark remains recoverable.
- GPU pod files, configs (`configs/pod*.yaml`), and remote state were not touched.
  No SSH and no GPU workload were initiated.

## 2. Build, vet, test, race

Authoritative run (WSL/Linux, `GOPROXY=off` with the local module cache):

| Command | Result |
|---|---|
| `go build ./...` | pass |
| `go vet ./...` | pass |
| `go test ./... -count=1` | pass (all packages) |
| `go test -race ./internal/gateway ./internal/parser ./internal/reliability ./internal/schema ./internal/backend ./internal/controlplane ./internal/telemetry` | pass |

Windows also passes; Windows Application Control intermittently blocks a freshly
built test executable, so WSL is the authoritative environment. The blocked binary
was retried successfully and is not a code failure.

New regression tests added:

- `internal/reliability/budget_test.go` — turn/token/duration/repeat limits, bounded
  map, expiry, taxonomy mapping.
- `internal/backend/retry_test.go` — 503 retry, no retry on 400, cancellation during
  backoff, bounded delay, incomplete-stream rejection.
- `internal/gateway/phase456_test.go` — budget rejection, draining readiness,
  inflight gauge, failure class, request timeout, malformed SSE, truncated stream,
  client cancellation.
- `internal/gateway/load_phase4_test.go` — hot path and concurrency sweep.
- `internal/gateway/soak_phase5_test.go` — shortened sustained soak.
- `internal/protocol/sse_test.go` — writer deadlock and idempotent finish.
- `internal/controlplane/config_test.go` — hardened validation cases.
- BatonBench `selftest.py` — mock/verifier/recovery control self-check.

## 3. Phase 4 measurements

| Measurement | Result |
|---|---|
| Gateway pre+post work, in-process mock | 0.155 ms mean (Linux) |
| End-to-end p50 / p95 / p99 (mock) | 0.343 / 0.797 / 1.977 ms |
| Allocations | 17.6 KB / 223 objects per request |
| Concurrency 1 → 1,000 (Linux) | 0 errors; ~8.6k RPS at 1,000 |
| Goroutines after sweep | 2 |

Raw: `reports/phase4/HOTPATH_linux.json`, `CONCURRENCY_SWEEP_linux.json`,
`CONCURRENCY_SWEEP_windows.json`, `HOTPATH.json`.

## 4. Phase 5 measurements

| Measurement | Result |
|---|---|
| 20 s soak (Linux) | 133,083 requests, 0 errors, heap +0.26 MB, goroutines stable |
| 20 s soak (Windows) | 202,491 requests, 0 errors, heap −0.07 MB |
| Fault suite | 6/6 pass for all Baton conditions |
| Retry/chaos tests | all pass |

Raw: `reports/phase5/SOAK_linux.json`, `SOAK.json`.

## 5. BatonBench local qualification

Command:

```bash
python -m benchmarks.batonbench --profile local --conditions direct,baton,baton_recovery
```

| Dimension | Verdict |
|---|---|
| Correctness | GO |
| Recovery | GO |
| Performance | GO (overhead gate; local RPS is informational) |
| Reliability | GO |
| Security | GO |
| Compatibility | CONDITIONAL GO (OpenAI Chat only) |
| Resource efficiency | NOT TESTED (covered separately by Go soak) |
| **Overall** | **CONDITIONAL GO** |

Per-condition suite results:

| Condition | Protocol | Agent | Recovery | Reliability | Security |
|---|---:|---:|---:|---:|---:|
| direct | 7/7 | 3/3 | 3/3 + 3 N/A | 6/6 | N/A |
| baton | 7/7 | 3/3 | 6/6 | 6/6 | 4/4 |
| baton_recovery | 7/7 | 3/3 | 6/6 | 6/6 | 4/4 |

Recovery controls: recovery-enabled 2/2 recovered; disabled 0/2 (typed rejections);
valid-text negative control unchanged; unrecoverable cases rejected.

Performance (Python mock, client-observed):

| Condition | p50 ms | p95 ms | TTFT p50 ms | Sequential RPS |
|---|---:|---:|---:|---:|
| direct | 1.188 | 1.760 | 0.813 | 795 |
| baton | 1.590 | 2.507 | 1.353 | 579 |
| baton_recovery | 1.557 | 2.482 | 1.301 | 592 |

p50 overhead +0.40 ms and p95 +0.75 ms for Baton (within the frozen overhead
gates); recovery adds +0.37 ms p50. Sequential RPS ratio is 0.73, reported as
evidence only: the local profile does not apply the RPS gate because the
single-threaded Python mock doubles its own work under the GIL and cannot isolate
gateway CPU. The throughput gate applies in the qualification profile with a real
backend. Go-level gateway work is 0.15 ms. Across three local runs the Python-mock
p50 overhead varied from 0.16 to 1.00 ms; the qualification run must re-measure.
Evidence: `reports/batonbench/local/`.

## 6. What was not validated

- LiteLLM (no live endpoint supplied) → NOT TESTED.
- SGLang live, Claude Code, Codex, second model family → BLOCKED.
- Real GPU task/recovery cost and GPU efficiency → not re-run.
- Docker image build/run → not run.
- Live TLS and long soak → not run.
- Sealed tasks and championship → not run.

## 7. Qualification readiness

The five-hour qualification kit is **structurally ready**: profiles, frozen gates,
conditions, task manifests, adapters, fault injection, verifiers, raw evidence,
reporting, and diagnosis are implemented and exercised locally. It is **not ready
to execute** until a shared live backend, a LiteLLM endpoint, and the qualification
task partition are supplied. See `reports/QUALIFICATION_BENCHMARK_PLAN.md`.
