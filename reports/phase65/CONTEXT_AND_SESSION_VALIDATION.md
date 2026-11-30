# Context and session validation

Date: 2026-11-30. CPU only.

## 1. Context pressure (observation only)

New config: `context.mode: off|observe` (default off). In observe mode Baton adds:

- `X-Baton-Context-Low` — conservative lower bound (`bytes / 16`)
- `X-Baton-Context-Need` — lower bound + requested `max_tokens`
- `X-Baton-Context-Limit` — model profile context limit
- `X-Baton-Context-Pressure` — ratio in [0,1] (not clamped upward)
- metric `baton_context_pressure{model}`

The lower bound is deliberately conservative and is **not** used to reject.
`context.mode: reject_early` is rejected at startup because reliable early
rejection requires an authoritative tokenizer; bytes/token averages are not a
sound lower bound. No message is truncated or compacted.

Tests: `TestContextObservationHeaders`, `TestContextModeValidation` (reject_early
refused, observe accepted), and existing request-path tests confirm no behavior
change when off.

## 2. Tenant-scoped sessions

`resolveSession` still returns the client's opaque `X-Baton-Session-Id` in the
response header, but storage and budgets now use
`HMAC(server_key, tenant || 0 || client_id)` (`Gateway.scopeSession`). The same
client ID under two tenants cannot alias the same budget row or SQLite session.

Tests: `TestSessionIdentityIsTenantScoped` (different tenants differ, same tenant
stable), plus the existing repeated-call signal test now queries the scoped ID.
No raw client ID is stored in the budget tracker.

## 3. Bounded session state

`internal/reliability/budget.go` is a bounded FIFO map with TTL. Test:
`TestBudgetTrackerOneMillionDistinctSessionsBounded` pushes **1,000,000 distinct
session IDs** through a tracker capped at 1,024; resident entries never exceed
the cap. The 1M run completes in ~0.3 s on the local CPU and does not grow with
the number of historical IDs (the insertion order is a sliding window).

SQLite remains the durable turn store. It is not resident memory, but it does
grow with turns unless retention is configured; this is documented as an
operational limit, not claimed as bounded storage.

## 4. Long sessions and large bodies (optimized Baton)

| Workload | goref | Baton | LiteLLM B |
|---|---|---|---|
| 20 sessions x 60 turns, +4 KiB/turn, last body 257 KiB | 2.0 s, peak 14 MiB, p50 12→31 ms | 2.6 s, peak 39 MiB, p50 10→42 ms | 29.0 s, peak 533 MiB, p50 310→717 ms |
| 1 MiB prompts, c=4, 20 s | 146.6 req/s, p50 25 ms, peak 27 MiB | 69.8 req/s, p50 51 ms, peak 53 MiB | 39.8 req/s, p50 96 ms, peak 1,018 MiB |
| 4 MiB prompts, c=4, 20 s | 41.6 req/s, p50 92 ms, peak 95 MiB | 19.0 req/s, p50 203 ms, peak 149 MiB | 19.9 req/s, p50 193 ms, peak 873 MiB |

All 1,200 session requests succeeded for all arms. Baton's latency grows with
body size because it decodes and validates; it does not retain full histories
after the response. RSS rises with concurrent body size and is released after
the load (session arm ended at 19 MiB from a 39 MiB peak; goref ended at 14 MiB
from 14 MiB).

## 5. Verdict

- Tenant-scoped session identity: **GO**.
- Bounded resident session state: **GO** (1M insert test).
- Context observation: **GO**; early rejection: **NOT IMPLEMENTED by design**.
- Long-session memory: **GO relative to LiteLLM**, but Baton is heavier than the
  byte forwarder and SQLite retention remains an operator concern.
