# Actual Baton architecture audit (Phase 6.5)

Date: 2026-11-30. Read-only inventory plus source binding. Repository:
`C:\Users\yashs\baton-phase6-5`; branch
`feature/phase6.5-competitive-optimization`; base `133bd40`.

## 1. Request path (actual)

```
POST /v1/chat/completions
  -> Routes (gateway.go)
  -> admit: auth, rate limit, Gate, body cap, trace, timeout (protocol_http.go)
  -> DecodeOpenAIChatRequest: duplicate-key scan + json.Unmarshal (protocol/openai.go)
  -> ToAgentIR (protocol/agentir.go)
  -> prepare: model/tool limits, allowlist, session scope, budget, context observe
  -> pathFor: native | raw (gateway/stream.go)
  -> backend.ChatStream / Chat (backend/openai.go)
       native SSE -> canonical events; tool deltas buffered in callBuffer
       raw -> renderer + Hermes parser + recovery
  -> ValidateCalls: R0/R1/R2 + schema (reliability/validate.go)
  -> Transaction.Commit -> protocol encoder -> client
```

Key facts confirmed in source:

- Request bytes are **not** forwarded unchanged: the body is decoded to AgentIR
  and the backend body is built by `buildChatBody` (`backend/openai.go`).
- Response SSE is **rebuilt** by `OpenAISSEWriter`/Anthropic/Responses encoders.
- Tool calls are never delivered before `Transaction.Commit`.
- One backend target is configured. There is no replica list or routing layer.
- Recovery is a bounded loop in `handleStreaming`/`handleNonStreaming`.
- `backend.max_retries` is a second, pre-header retry loop; Phase 6.5 makes it
  mutually exclusive with regeneration.

## 2. Capability binding (B01–B33)

| ID | Capability | Status | Binding / evidence |
|---|---|---|---|
| B01 | Byte-preserving same-protocol fast path | **Missing / partial** | Full decode + re-encode (`buildChatBody`, `OpenAISSEWriter`). Measured overhead 0.19 CPU ms/req vs goref 0.15; 1–4 MiB bodies ~2x goref |
| B02 | Streaming tool-call integrity | **Implemented and verified** | `ChatStream` slot-by-index/id; `TestIndexlessParallelToolCalls`; 10,000 fragmentation cases |
| B03 | Request-wide retry/deadline budget | **Partial** | One layer enforced; regeneration off default; no idempotency-key/client-sharing budget; `controlplane/config.go`, `stream.go` |
| B04 | Never retry after first byte; typed truncation | **Implemented** | `reliability/transaction.go`; error branches in `stream.go`; tests |
| B05 | Allowlisted request/upstream schema | **Implemented** | strict decode (`protocol/openai.go`), `security.ValidateBackendURL`; SSRF probe not rerun |
| B06 | Verifiable supply chain | **Partial** | `scripts/build_release.sh` (trimpath, stripped, static); no SLSA/SBOM/provenance |
| B07 | Bounded memory, no body retention | **Implemented locally** | soak in `reports/phase5`; Phase 6.5 session/body RSS bounded |
| B08 | Prefix-affine routing | **Missing** | one backend target; GPU multi-replica required |
| B09 | Context-pressure signal | **Implemented (observe)** | `gateway/context.go`, headers + metric |
| B10 | Early context reject (zero false rejects) | **Missing by design** | no tokenizer; `reject_early` rejected at startup |
| B11 | Honour and forward `retry-after` | **Fixed** | `statusForBackendError`; retry test sees 429 + 2.01 s wait |
| B12 | Connect/header timeouts | **Implemented** | 3 s dialer, `ResponseHeaderTimeout`, request timeout |
| B13 | Cancel upstream on client disconnect | **Implemented** | context propagation; cancellation tests |
| B14 | Bounded admission + fast rejection | **Implemented, no queue** | `security.Gate`; 503 + Retry-After; overload goodput ~98% peak |
| B15 | Recovery trace | **Partial** | `X-Baton-Attempts` (non-stream / pre-text stream), `baton_attempts_per_request`, span attrs; no full trace header |
| B16 | Repetition signal | **Implemented** | SQLite signal after 3 identical calls; no suppression |
| B17 | Session turn/token budgets | **Implemented (opt-in)** | `reliability/budget.go`; tenant-scoped keys |
| B18 | Phase timers | **Implemented** | pre/post backend, upstream, TTFT, request duration metrics |
| B19 | Stateless Responses subset | **Implemented, fixture-tested** | `protocol/responses.go`; no real Codex |
| B20 | Anthropic Messages translation | **Implemented, fixture-tested** | `protocol/anthropic.go`; no real Claude Code |
| B21 | Local circuit breaker | **Missing** | no measured requirement; cooldown not added |
| B22 | Slow-client write deadline | **Partial** | request timeout; no per-chunk write deadline |
| B23 | Prefix/message stability | **Implemented invariant** | messages are not rewritten; no compaction |
| B24 | Guided decoding passthrough | **Implemented** | `response_format` forwarded when capability declared |
| B25 | Tool-result compaction | **Missing** | intentionally out of scope until paired GPU evidence |
| B26 | Tenant in every session key | **Fixed** | `scopeSession` HMAC tenant+id |
| B27 | HTTP/2 to backend | **Not claimed** | transport attempts HTTP/2; vLLM/SGLang are HTTP/1.1 |
| B28 | Bounded corrective re-inference | **Implemented, opt-in** | regeneration loop; off by default; no gain in sealed GPU evidence |
| B29 | Semantic cache | **Rejected** | not implemented |
| B30 | Redis/Postgres default, loop suppression | **Rejected** | not implemented; signal only |
| B31 | No upstream topology disclosure | **Fixed** | `security.RedactUpstream`; test asserts no URL in body |
| B32 | Error-class fidelity under recovery | **Fixed** | 429/500/502/503/504 preserved pre-delivery |
| B33 | Configuration immutability | **Implemented** | config loaded once; no runtime mutation |

## 3. Tests and evidence binding

| Area | Test files |
|---|---|
| Tool repair | `internal/parser/pyliteral_test.go`, `internal/gateway/phase65_test.go` |
| Streaming slots | `internal/backend/indexless_test.go`, `backend_test.go` |
| Retry/status | `internal/backend/retry_test.go`, `gateway/phase65_test.go` |
| Budgets/sessions | `internal/reliability/budget_test.go`, `gateway/phase65_test.go` |
| Context | `gateway/phase65_test.go`, `controlplane/config_test.go` |
| Admission | existing `gateway_test.go` overload, Phase 6.5 overload harness |

## 4. Delete-or-justify

Nothing was deleted in Phase 6.5. The `fast` mode and unused options were already
removed in Phase 1.5. No new service, worker, cache, or dependency was added.
The main duplicate path removed earlier remains the unified admission path.

## 5. Conclusion

The competitive backlog is now bound to real Baton code. The largest remaining
structural gap is B01 (byte preservation); the largest missing feature is B08
(multi-replica routing), which cannot be validated on the single-GPU tier.
