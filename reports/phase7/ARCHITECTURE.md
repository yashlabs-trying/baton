# Phase 7 integration architecture

Foundation: `81d38f4` (Phase 6.6 engineering commit). Isolated worktree:
`C:\Users\yashs\baton-phase7`, branch `feature/phase7-universal-compatibility`.
Qualification 2 was not touched.

## One execution lifecycle

```
HTTP ingress (existing)
  admission -> auth -> rate limit -> concurrency gate -> strict JSON decode -> AgentIR
  -> backend.Registry.ForModel(ir.Model)                    (new routing seam)
  -> UniversalBackend (new)
       -> compat.CheckCapabilities                           (metadata policy)
       -> compat.Prepare                                     (one top-level scan or translate)
       -> backend.Transport.Post                             (existing pool + pre-header retry)
  -> existing reliability.Transaction / validation / stream commit / session / budgets
  -> existing adapters (OpenAI Chat, Anthropic, Responses)
```

The gateway still owns admission, auth, recovery budgets, session state,
validation, token accounting, telemetry and the single response lifecycle.
`UniversalBackend` is a byte/IR adapter, not a second gateway.

## Consolidation, not addition

| Concern | Phase 6.6 | Phase 7 |
|---|---|---|
| HTTP pool/retry | inside `OpenAIBackend` | `backend.Transport`, shared by every backend |
| Request serialiser | `OpenAIBackend.buildChatBody` | `protocol.BuildOpenAIChatBody`, used by both |
| SSE framing | Baton `SSEDecoder` for OpenAI wire | one compat de-framer for six protocols; Baton still owns delivery |
| Recovery | gateway + transport | unchanged; compat only returns typed errors/retry hints |
| Routing | one backend | `backend.Registry` exact model route, else default |
| Credentials | config `api_key` | per provider and optional per tenant, resolved at request time |
| Provider logic | none | 105 canonical providers in one compiled catalog |

`OpenAIBackend` lost ~200 lines because its transport and body builder now live
in the shared components.

## Packages

| Path | Role |
|---|---|
| `internal/compat` | vendored prototype, audited and extended: registry, six engines, scanner, auth, errors, stream decoders, capability table, token source |
| `internal/backend/transport.go` | one HTTP transport, pre-header retry, response limit |
| `internal/backend/universal.go` | compat provider -> `Backend` adapter |
| `internal/backend/registry.go` | model -> backend routing |
| `internal/backend/tenant.go` | authenticated tenant in context for credential selection |
| `internal/protocol/build.go` | single AgentIR -> OpenAI body serialiser |
| `benchmarks/providerbench` | LOCAL mock contracts and LIVE budgeted plan |
| `tests/providerconformance` | the supplied 605-case suite, ported in-module |

## What was deliberately not vendored

- The prototype's `cmd/batongen` and its JSON inputs are not a runtime
  dependency. The compiled catalog and the capability table are checked in.
- The prototype's standalone benchmarks/tests were reproduced before
  integration, then kept as `internal/compat/*_test.go`.
- No Python runtime, LiteLLM import or LiteLLM source is used at runtime.

## End-to-end proof

`internal/gateway/universal_route_test.go` sends an OpenAI Chat request with a
tool definition through `Routes()` to a universal provider route. It asserts the
non-streaming tool call is schema-validated and committed, and that the
streaming variant delivers the validated call and `[DONE]` through the existing
adapter. This exercises admission, routing, provider preparation, transport,
reliability and commit in one lifecycle.

## Feature-gated behaviour

Provider routing is opt-in: with no `providers:`/`routes:` config the gateway
builds the same single-backend registry as Phase 6. Existing OpenAI Chat,
Anthropic Messages and Responses endpoints keep their paths and adapters.

