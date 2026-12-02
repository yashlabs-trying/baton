# Actual system architecture

## Request lifecycle (real packages)

| Stage | Code | Responsibility | Mandatory |
|---|---|---|---|
| Ingress | `cmd/gateway/main.go:run`, `internal/gateway/gateway.go:Routes` | HTTP server, mux, panic recovery | yes |
| Admission | `internal/gateway/protocol_http.go:admit` | body limit, auth, rate limit, concurrency gate, timeout, trace | yes |
| Strict decode | `internal/protocol/openai.go:DecodeOpenAIChatRequest`, `ToAgentIR` | duplicate/trailing rejection, typed capability errors | yes |
| Provider resolve | `internal/backend/registry.go:ForModel` | exact model route or default backend | yes |
| Capability policy | `internal/compat/capability.go:CheckCapabilities` | known-model rejection; unknown policy | provider routes |
| Transform | `internal/compat/engine.go:Prepare` or `internal/protocol/build.go:BuildOpenAIChatBody` | selective patch or cross-protocol encode | yes |
| Auth | `internal/compat/auth.go:applyAuth/SignSigV4` | Bearer, custom header, Azure, SigV4, token source | provider routes |
| Transport | `internal/backend/transport.go:Post` | shared pool, bounded pre-header retry, response status typing | yes |
| Backend | `internal/backend/openai.go` or `universal.go` | upstream call, non-stream/stream decode | yes |
| Validation | `internal/reliability/validate.go:ValidateCalls` | R2/R1, schema, repairs | when tools |
| Recovery | `internal/reliability/transaction.go`, `internal/gateway/stream.go` attempt loop | regeneration/transport retry, commit rules | optional |
| Accounting | `internal/gateway/stream.go:commitStream`, `internal/gateway/stream.go:finishTurn` | usage, token metrics, sessions, budgets | yes |
| Delivery | gateway adapters (`adapters*.go`), `internal/protocol/stream.go` | OpenAI/Anthropic/Responses SSE or JSON | yes |

## Package ownership

- `internal/compat`: provider registry, six wire engines, selective scanner,
  capability metadata, token source, error taxonomy. Standard library only.
- `internal/backend`: transport, direct OpenAI backend, universal adapter,
  model routing, tenant context.
- `internal/gateway`: admission, lifecycle, validation/commit, sessions,
  telemetry.
- `internal/reliability`: schema validation, deterministic repair, transaction.
- `internal/protocol`: AgentIR, OpenAI/Anthropic/Responses wire adapters, SSE.

## Cost centres (measured)

- Ingress decode: dominant at 4 MiB; full JSON parse is unavoidable under the
  strict front door.
- Compat prepare, trusted ingress: 4 MiB 0.61?0.64 ms, 14 allocs, 768 B.
- Full decode/re-encode comparator: 4 MiB ~60 ms, 20?46 MB. This is what the
  fast path avoids when no transform is needed.
- Tool-set compile: 1 tool 6.5 ?s; 8 tools ~50 ?s; 32 tools ~200 ?s.
- Single-call validation: ~2.3 ?s.
- Session `RecordTurn`: ~0.20 ms (SQLite).
- Provider lookup: 15?25 ns, zero allocations.

## Trust boundaries

Client -> gateway: bearer token, tenant identity, body limits, strict JSON.
Gateway -> provider: config-only URL, per-tenant credentials, no client URL
override. Provider -> gateway: typed status/errors, redacted before client.
Session store: hashes and metadata, prompts not persisted by default.

## Optional stages

Provider routing, capability enforcement beyond known rejections, regeneration,
budgets, sessions, native content recovery, double-escape repair and encoded
history. All are config- or profile-gated; no inference of optional behavior.
