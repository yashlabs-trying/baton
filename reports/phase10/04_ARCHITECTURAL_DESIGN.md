# 04: Architectural design

## Data flow (as implemented)

```
client bytes ──► strict decode ──► IR (tools = authoritative contract, never modified)
     │                                   │
     │                         BuildToolSet (compiled once)──────────────┐
     ▼                                   ▼                               │
 RawBody ── schemaintel.Apply(profile, RawBody, compiled) ──► model-facing RawBody
                                                    │                    │
                       OpenAIBackend forwards RawBody verbatim ──► vLLM  │
                                                    │                    ▼
                    buffered native tool calls ──► ValidateCalls(original contract) ──► deliver | schema_invalid
```

## Where it lives

| Piece | File | Lines (incl. comments) |
|---|---|---|
| Registry, abstention rules, byte splice, self-check | `internal/schemaintel/schemaintel.go` | 360 |
| Gateway hook, telemetry, toolset reuse | `internal/gateway/schemaintel.go` | 105 |
| Config + startup validation | `internal/controlplane/config.go` | +66 |
| `ForwardsRawBody` (shared with the existing fast path) | `internal/backend/openai.go` | +8/−1 |
| Completeness predicate | `internal/schema/schema.go` | +13 |
| Wiring | `gateway.go` +9, `protocol_http.go` +3, `nonstream.go`/`stream.go` 1 line each | |

## Decisions

- **Byte splice on the original body, not decode and re-encode.** Every byte
  except the removed members is preserved. MASI's upstream request therefore
  equals Condition B exactly, which keeps the causal comparison clean and
  avoids a full re-encode. A re-decode self-check fails closed.
- **Reused, not added:** the RawBody fast path, `BuildToolSet`,
  `ValidateCalls`, the stream call buffer, error codes, metrics and tracing.
  No new transport, goroutine, cache, lock, dependency or service.
- **Compile once.** When MASI is on, the gateway compiles the contract while
  preparing the request and the handler reuses it. Validation runs against
  exactly the object the completeness gate inspected.
- **Whole-request abstention.** Partial application would put an unverified
  mixture of representations in front of the model.
- **Startup checks over runtime checks.** Profile, runtime declaration, model
  profile, template digest, execution mode, and regeneration/repair being off
  are all checked once at startup. Per request, the disabled path costs one
  nil-pointer comparison.
