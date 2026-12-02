# Resource-aware admission

Existing: global and per-tenant concurrency gates (`security.Gate`), token-bucket rate limit with `Retry-After`, body/tool/schema size limits, request timeout, session budgets (now correct for non-streaming), readiness draining.

Phase 11 additions that affect admission-adjacent behaviour: token-weighted load per replica (estimated new work), cooldown on unreachable/overload, fail-open when every replica is cooling.

Overload behaviour verified locally: per-tenant and global gates return 503 `overloaded` with `Retry-After: 1` (existing tests); pool load returns to exactly zero after 60 concurrent requests (`TestPoolLoadAccountingReturnsToZero`) and after a 10,000-request soak (residual 0).

Not implemented (backlog): deadline-aware admission and per-tenant fairness weights, both of which need backend queue telemetry to be meaningful. No unbounded queue was introduced.
