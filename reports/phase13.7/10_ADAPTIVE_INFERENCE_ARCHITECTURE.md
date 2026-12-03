# 10 Adaptive inference architecture

**Principle: no combinatorial planner.** Every intervention is a single deterministic predicate attached to the existing request path. It defaults to doing nothing, and it can act only on evidence present in the current request or response.

| Eligibility gate | Implemented as |
|---|---|
| Authorization | Mode set by the operator (`schema_intelligence.mode`, `connection_replay`, `memory_admission`); nothing turns on by itself |
| Capability | Profile pinned to model, template SHA, runtime and parser; requires a raw-body-forwarding backend |
| Contract | Every output is validated against the client's original tool schemas; a transformation never changes the contract |
| Applicability | Failure signature present in this response (MASI); reused connection plus pre-first-byte close within 1 s (replay); waiter fits and head still bypassable (admission) |
| Evidence | Each predicate cites recorded data (reports 03, 11, 20) |
| Feasibility | Non-streaming only (MASI); budget left (replay); `max_wait` / `max_waiters` (admission) |
| Safe failure | MASI keeps the first response if recovery is not clean; replay counts every attempt; dispatched-unknown requests are never repeated by default |

**Net benefit.**
- Recovery costs one extra call, and only on flagged turns.
- Replay costs one extra attempt, which never ran upstream, only on stale closes.
- Admission bypass costs nothing in calls and is bounded in latency.

Where the benefit is not established live (MASI recovery), the mechanism is **experimental and off by default**.

**Bounded adaptation:**
- No learned transformations.
- No online profile learning.
- No stored conversation history; recovery state lives for one request.
- No new dependency, no second transport, no extra LLM.
