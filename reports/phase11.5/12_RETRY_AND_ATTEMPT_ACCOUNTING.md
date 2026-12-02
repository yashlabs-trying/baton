# Retry and attempt accounting

The existing Phase 11 tests reproduce the nested-retry defect: transport failure no longer gets a second identical retry layer; the reported case is 6 ? 3 physical requests. `TestPoolFailoverUsesTheSingleRetryBudget` verifies failover stays within one budget. Every physical dispatch increments the request counter and is exposed in `X-Baton-Physical-Attempts`.

Live retry frequency and production latency were not measured in this phase.
