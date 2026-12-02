# Implementation and complexity delta

| | Baseline | Head | Δ |
|---|---:|---:|---:|
| Production Go lines (`internal`, `cmd`, non-test) | 20,774 | 22,260 | +1,486 (+7.2%) |
| Test Go lines | 9,074 | 10,904 | +1,830 |
| Direct/indirect module dependencies | unchanged | unchanged | 0 |
| Stripped binary | 12,726,564 B | 12,792,100 B | +64 KiB (+0.5%) |
| Tests passing (`-race` at head) | 731 | 770 | +39 |

New production files: `internal/affinity/{table,fingerprint,estimate}.go`, `internal/backend/{pool,cachesalt}.go`, `internal/gateway/execution.go`. Changed: `backend/{openai,transport,tenant}.go`, `gateway/{gateway,protocol_http,stream,nonstream}.go`, `controlplane/config.go`, `cmd/gateway/main.go`.

Commits are separated per mechanism (`commit_manifest.json`): MASI fix · test hygiene · budget usage fix · session headers · affinity primitive · replica pool · context signals + placement · tenant isolation · attempt accounting · cost-model routing · tooling · soak.

Every mechanism is independently disableable: session headers (config), context signals (`context.mode`), pool (`backend.replicas`), routing policy (`backend.routing.policy`), isolation (`backend.cache_isolation.mode`). Attempt accounting is always on (an atomic add); the single-retry rule is unconditional.

Behaviour when telemetry or identity is unavailable: no session id → prefix-group key (labeled); no backend usage → `byte_heuristic` estimate (labeled); no warm-cost evidence → cold cost everywhere (least-loaded with stickiness on ties); all replicas cooling → fail open.
