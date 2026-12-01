# Local regression results

## Build and static analysis

| Check | Result |
|---|---|
| `gofmt -l cmd internal` | clean |
| `go vet ./...` | pass |
| `go test ./...` | pass |
| `go test -race` gateway/parser/reliability/backend/controlplane/security | pass |
| Python `py_compile` qualification runners | pass |

## New/updated tests

| Area | Test |
|---|---|
| Security | `TestRedactUpstreamTopology` (refused, IP:port, DNS, TLS, reset) |
| Token accounting | `TestRawCompletionUsageIsMeasured`, `TestUsageSourceHeader` |
| Native envelope | parser content recovery, prose rejection, gateway recovery |
| Fast path | `TestRawBodyFastPath`, model-override fallback |
| Literal newline | 8/8 positive/negative diagnostic controls |
| Config | native recovery default off/opt-in |
| Existing | all prior gateway/parser/reliability/protocol tests |

## BatonBench

Local profile: correctness GO, recovery GO, performance GO, reliability GO,
security GO; compatibility CONDITIONAL (OpenAI Chat only). Report:
`reports/phase66/batonbench/REPORT.md`.

## Security

P1 upstream host:port disclosure fixed and tested. Upstream status and
Retry-After preserved.

## Performance

Fast path improves 1 MiB (+17%) and 4 MiB (+62%) in the phase-local rerun; 4 MiB
target 30/s not met. Small-body results remain within host noise; no unexplained
gateway regression identified in the test suite. Large-body Q2 re-measurement
required with the frozen binary.

No GPU was used in this phase.
