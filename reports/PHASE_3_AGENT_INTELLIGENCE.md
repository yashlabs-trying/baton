# Phase 3 — Agent execution intelligence

Date: 2026-11-30. Scope: bounded execution awareness, failure classification,
recovery controls, and recovery evaluation. No model-intelligence claim.

## 1. What already existed (preserved)

- Transaction lifecycle with commit-before-tool-bytes and uncertain-delivery state.
- Session/turn/tool-call metadata with hashed arguments and repeated-call signals.
- R0–R2 deterministic repair, R3 native regeneration, R4 raw regeneration, R5 typed failure.
- Schema validation against the request's tool definitions.

Existing verdict from `reports/phase3/FINAL_VERDICT.md`: **CONDITIONAL GO**.

## 2. New bounded execution budgets

`internal/reliability/budget.go` adds an opt-in, in-memory per-session tracker:

| Limit | Behaviour |
|---|---|
| `max_turns` | rejects the next turn with `session_turn_budget_exhausted` |
| `max_duration` | rejects after the session's first-seen deadline |
| `max_total_tokens` | rejects when recorded prompt+completion tokens reach the cap |
| `max_repeated_calls` | rejects when the repeated-identical-call count reaches the cap |
| `max_tracked_sessions` / `idle_ttl` | bounded map with FIFO eviction and expiry |

Defaults are disabled (`budgets.enabled: false`), so the transparent path is
unchanged. Rejections are typed HTTP 429 responses and are counted by
`baton_budget_rejections_total{code}`. The tracker stores no prompts or arguments.

## 3. Failure taxonomy

`internal/reliability/taxonomy.go` classifies observable codes into gateway,
client, backend, protocol, model-output, tool-execution, and unknown. Every failed
turn increments `baton_failures_total{class}`. The classifier never asserts hidden
model reasoning.

## 4. Failure detection and recovery changes

| Detection | Before | Now |
|---|---|---|
| Missing upstream terminal event | treated as a completed stream | typed `backend_stream_incomplete`, no silent success |
| Non-retryable protocol corruption | could be retried by the transport ladder | pre-delivery retry restricted to retryable backend errors |
| Pre-header 5xx/429 | no explicit retry policy | bounded `backend.max_retries` (0–5), `Retry-After` capped, never after delivery |
| Request deadline | backend header timeout only | uniform `server.request_timeout` across protocols |
| Failure origin | scattered codes | stable classes emitted as metrics |

Recovery remains explicit, bounded, traceable, disableable, deadline-aware, and
token-budget-aware. No argument value is invented; no side-effectful operation is
retried after uncertain delivery.

## 5. Recovery evaluation (independent controls)

BatonBench recovery controls for the same task set:

| Condition | Result |
|---|---|
| Direct backend | malformed/truncated calls pass through; 0 recovered |
| Baton, recovery disabled | 2/2 positive controls rejected as typed failures |
| Baton, recovery enabled | 2/2 recovered to exact valid tool calls |
| Unrecoverable schema/truncation/unknown-tool cases | typed failures in both Baton conditions |
| Negative control (valid text) | unchanged in all conditions |

Evidence: `reports/batonbench/local/results.json`, `REPORT.md` (Recovery evidence).
No additional inference calls are counted for the disabled condition; recovery
attempts are recorded in `baton_recovery_total`.

## 6. Verdict

**Conditional GO.** Deterministic tracking and bounded recovery are implemented and
locally verified on deterministic tasks. Session budgets are opt-in and not a
distributed quota. Live recovery cost on GPU and real agent sessions remain
GPU-gated. No claim of improved model intelligence or exactly-once tool execution.
