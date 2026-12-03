# Architectural complexity delta (since Phase 13 head)

| area | added | removed |
|---|---:|---:|
| prod | 1242 | 38 |
| test | 1150 | 1 |
| tools | 1068 | 2 |

Dependency changes: 0 lines. New services, transports, databases, auxiliary LLMs: none. New bounded state:
per-replica telemetry (two parsed scrapes), per-session epoch, cached-token and eviction fields, per-request
regeneration fingerprints, and an admission waiter queue (max_waiters). New configuration:
`routing.policy: expected_completion`, `routing.telemetry.*`, `routing.warm_horizon`, `server.memory_admission.*`,
`reliability.regeneration.suppress_ineffective`, `reliability.nullable_dialect`. Every new mechanism is disabled by
default except regeneration suppression (inert while regeneration itself is off) and pointer-reference resolution
(a correctness fix).
