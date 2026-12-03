# 05 — Reliability and verification

## Run here (code commit recorded in `evidence/candidate_manifest.json`)

| Check | Scope | Result |
|---|---|---|
| build, vet, test, race | real deps: parser, protocol, compat, backend, affinity, schema, schemaintel, reliability, toolselect, security, telemetry, agentpayload, version, storage, tests, benchmarks, tools/apex/{seldiff,loadgen} | **exit 0** |
| build, vet `./...` | whole module, yaml stub | exit 0 |
| test, race `./...` | whole module, yaml stub | only the same 10 YAML-parsing tests fail (stub by construction); gateway passes |
| Selector differential | 13,000 cases vs unmodified Python | **0 mismatches** |
| Focused fuzz (60 s each, real deps) | FuzzUnenforcedSubset 2.57M · FuzzPhase106Compile 2.56M · FuzzPlan 192k · FuzzGeminiToolName 865k | 0 failures |
| Mutation tests | 8 critical invariants | 8/8 detected |
| Smoke harness, direct arms A, G | including the new unenforceable-schema case | 17/17 checks pass |

"Stub" means gateway code compiled against a compile-only `yaml.v3` stand-in. Those
results are diagnostic, not certification.

## Not run here (scripted in `scripts/apex_final_verify.sh`)

- **Full suite:** `go mod download`, `go mod verify`, `go mod tidy` must leave go.mod
  and go.sum unchanged, then build, vet, test and race over `./...`, plus the package
  list.
- **Binary smoke:** all Baton arms C–F through the real binary, with recorded upstream
  requests and physical-call counts (`qualsmoke.py --baton`).
- **Container:** 10 HTTP checks (health, readiness, 401, plain, stream, pruning,
  structured valid, enforce violation 502, unenforceable schema 422, client cancel),
  plus `-version`, the pruning header, the unchanged upstream request count after the
  422, graceful `docker stop` (exit 0) and a token-leak scan of the logs. The image is
  saved.
- **Soak (`SOAK=1`):** the in-process 30+10 min soak with real deps, plus a 30 min
  binary soak with four mixed loadgens, sampling RSS, fds and threads every 10 s, then
  idle recovery.
- **Not yet scripted** (Apex evidence covers part of it via the `internal/backend`
  P137 tests): the binary-level fault matrix (DNS, TLS, refused, EOF after receipt,
  backend restart, 429, truncated stream). Add it after the first script run if those
  tests don't satisfy the requirement.

## Physical attempts (this phase, stub build)

- Unenforceable schema under enforce: 0 calls.
- Enforce violation with regeneration enabled: 1 call.
- 8 requests through a failing-plus-healthy pool: exactly 8 calls.
- Over-limit catalog: 0 calls.
