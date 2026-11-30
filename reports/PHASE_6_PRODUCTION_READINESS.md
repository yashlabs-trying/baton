# Phase 6 — Production readiness

Date: 2026-11-30. Scope: configuration, security, observability, deployment, and
operator documentation. No GPU workload was started.

## 1. Startup configuration validation

`internal/controlplane/config.go` now rejects unsafe or contradictory
configurations before serving:

| Rejected configuration | Reason |
|---|---|
| unknown YAML fields | strict decoding |
| `backend.type` other than openai | only the OpenAI-compatible adapter exists |
| `execution=native` without `native_tool_parsing` | would fail every tool request |
| `execution=raw` without `raw_completion` | no possible execution path |
| TLS cert without key (or vice versa) | broken listener |
| invalid log level / OTLP URL | unobservable runtime |
| non-positive body/header/concurrency/schema limits | unbounded or unusable |
| per-tenant concurrency > global | inconsistent admission |
| duplicate auth tokens / token with neither value nor env | ambiguous identity |
| budget block enabled with no limit | misleading configuration |
| regeneration attempts > 3 or retries > 5 | unbounded amplification |
| prompt persistence enabled | deliberately unimplemented |
| `fast` mode | removed in Phase 1.5; no silent alias |

`batonctl configcheck` validates all shipped configs; all four non-GPU experiment
configs report `"valid": true`.

## 2. Security

- Bearer authentication with constant-time comparison retained.
- Host allowlist for the backend URL retained; non-http(s) schemes rejected.
- Prompt/tool-argument persistence remains rejected.
- Error redaction verified by BatonBench: an upstream error containing
  `Authorization: Bearer sk-supersecret-123456` is returned without the secret.
- Oversized bodies return 413; malformed JSON returns 400; missing auth returns 401.
- TLS listener sets `MinVersion: TLS 1.2`.
- Request headers are not forwarded to the backend except the operator-configured
  Authorization key; client secrets do not leak upstream.
- Session IDs are length/charset validated; budget state is tenant/session scoped.
- No new dependencies, background workers, or persistence were added.

## 3. Observability

New series: `baton_inflight_requests`, `baton_upstream_ms`, `baton_failures_total{class}`,
`baton_budget_rejections_total{code}`, `baton_tracked_sessions`. Existing request,
TTFT, pre/post-backend, tool, schema, repair, recovery, token, and session series
remain. `/healthz` is liveness; `/readyz` checks the backend and returns 503 while
draining; `/metrics` is Prometheus text.

## 4. Deployment

- `scripts/build_release.sh` builds reproducible stripped static binaries:

| Binary | Size |
|---|---:|
| `baton-linux-amd64` | 12,419,232 B |
| `baton-linux-arm64` | 11,600,032 B |
| `baton-windows-amd64.exe` | 12,683,776 B |
| `batonctl-linux-amd64` | 5,271,712 B |
| `batonctl-linux-arm64` | 4,915,360 B |

- `Dockerfile` uses a distroless nonroot runtime and copies configs/profiles.
  **Docker was not built or run on this host** (no usable daemon); it remains
  syntax-reviewed only.
- SIGTERM → readiness draining → bounded shutdown.
- `docs/OPERATIONS.md` provides a five-minute install, config reference, metrics,
  security assumptions, deployment notes, and troubleshooting.
- `docs/REPRODUCTION.md` lists build, test, benchmark, soak, release, and
  qualification commands.

## 5. Remaining production blockers

1. Live TLS termination and certificate rotation were not exercised.
2. Container build/run and nonroot filesystem behavior were not exercised.
3. No HA, distributed rate limiting, RBAC, or multi-replica drain.
4. Live SGLang/Claude Code/Codex/second-family compatibility remains unverified.
5. Qualification performance against LiteLLM on a real backend has not run.
6. Long-duration soak (12–15 h) remains for the championship.

## 6. Verdict

**CONDITIONAL GO for single-node production readiness.** Configuration, security
boundaries, observability, static builds, and operator docs are implemented and
locally validated. The blockers above prevent an unconditional production claim.
