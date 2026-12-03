# Mechanism ablations (each measured separately)

| mechanism | switch | measured contribution | evidence |
|---|---|---|---|
| Cache evidence and restart epochs | always on (reporting) | estimates never reported as observations; restart voids evidence | unit tests, cachesim S5 |
| expected_completion routing | routing.policy | matches cache_load in most simulated scenarios; better under external load (S12) and cache pressure (S7) | report 05 (SIMULATED) |
| Replica telemetry | routing.telemetry.enabled | backlog including other gateways; stale data ignored | cachesim S8, S9, S12, S13 |
| Regeneration suppression | reliability.regeneration.suppress_ineffective | 4 -> 2 physical calls on deterministic failures | report 10 |
| Memory admission | server.memory_admission | bounded RSS without refusals in the mixed run; FIFO head-of-line cost for 1 MiB | report 12 |
| Nullable dialect | reliability.nullable_dialect | Gemini generation and validation now agree; oracle-verified | reports 13, 15 |
| Pointer-ref resolution | none (correctness fix) | 124 -> 0 false rejections | report 15 |

Interactions checked:
- MASI and backend changes: MASI binding to runtime identity is unchanged, and pool replicas share a configuration.
- Cache routing and tenant isolation: affinity keys are tenant-scoped.
- Schema caching and dialects: the cache key includes the dialect (test).
- Admission and streaming: the reservation is held until the stream ends, and released on cancellation (race test).
- Retry suppression and transient recovery: the guard only acts on validation failures; transport retries are
  untouched (existing two-layer retry tests pass).
- Telemetry and routing stability: stale or missing telemetry falls back to local accounting (cachesim S9, S13).

No single aggregate score is reported.
