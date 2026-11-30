# Architecture simplification

Date: 2026-11-30. Rule applied: prefer deleting duplicate paths over adding
abstraction, and only optimize what was measured.

## 1. Deletions and consolidations

| Change | Effect |
|---|---|
| Removed the duplicated Chat admission implementation; Chat now uses the shared `admit`/`prepare` path used by Anthropic/Responses | ~100 net lines removed from `internal/gateway/gateway.go`; one auth/rate/gate/body/timeout path |
| Removed per-request protocol adapter construction | Stateless adapters are built once; fewer allocations, identical wire output |
| Replaced the tool-call buffer's map with an index-addressed slice | No map hashing on the hot path; tool indices are small integers |
| Removed the unused `fast` wording from config validation | The mode was removed in Phase 1.5; validation no longer implies it exists |
| Kept one backend HTTP client, one store, one metrics registry | No new services, queues, workers, caches, or dependencies |

Production Go files: 35; production LOC: 10,350. Test files: 31; test LOC: 4,912.
Direct dependencies remain `yaml.v3` and `modernc.org/sqlite` only.

## 2. Additions (smallest correct form)

- `internal/reliability/budget.go` (opt-in, bounded, in-memory session limits).
- `internal/reliability/taxonomy.go` (code → observable failure class).
- Config validation and timeout/retry fields in existing structs.
- `benchmarks/batonbench/` as a separate standard-library Python package; it does
  not import Baton and adds no runtime dependency.

## 3. Rejected changes

| Candidate | Why rejected |
|---|---|
| Compiled-schema or rendered-prefix cache | <0.02% of a model turn; adds bounded-state/eviction complexity |
| Async SQLite writes | <0.2 ms, only with a session ID; adds shutdown/loss semantics |
| Metrics sharding / atomic maps | No contention observed at 1,000 concurrent mock requests |
| Queue-based admission | Gate already rejects overload; a queue adds latency and unbounded-risk |
| Circuit breaker | No measured requirement; retries and readiness cover current evidence |
| Retry after any delivered byte | Violates the delivery contract and can corrupt streams |
| New intermediate representation for every protocol | Existing AgentIR is used only where translation is real |
| LLM-based recovery | Hidden inference, cost, and non-determinism; forbidden by the no-LLM hot path |

## 4. Remaining complexity that is justified

- The transaction state machine: prevents post-delivery regeneration.
- The strict JSON scanner/parser: duplicate-key rejection and bounded repair.
- ANSI-free SSE encoders for three protocols: required wire contracts.
- Per-session storage: hashed metadata only, used for observational signals.

## 5. Outcome

The gateway remains a single modular monolith with two direct dependencies. The
performance path is simpler than before (one admission path, one adapter set,
slice-backed call buffer), and the new Phase 3–6 features are opt-in or bounded.
