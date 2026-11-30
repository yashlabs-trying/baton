# Phase 3 — Session Intelligence

## 1. Existing state

SQLite stores sessions (explicit or conservatively inferred), turns, tool-call hashes,
finish reason, recovery class, latency, and observational signals. Phase 2 adds a
`failure_code` column to turns. Raw prompts and arguments are not stored by default.

## 2. What is observed

- Explicit `X-Baton-Session-Id` or `metadata.session_id`; otherwise an inferred hash only
  if enabled, labeled inferred.
- Turn count, model/backend, tool-call signatures (name + SHA-256 args), validity,
  repair/recovery class, failure code, latency.
- Repeated identical tool calls: a signal after the third observation. It is logged and
  counted, never suppressed.
- Tenant scoping; prompt identity is HMAC, not raw content.

## 3. What is deliberately not done

- No inference of task completion, intent, plan correctness, or tool-result truth.
- No automatic loop breaking, call suppression, history rewriting, or model substitution.
- No new database, cache, worker, vector store, or long-term memory.
- No cross-tenant session merging.

## 4. Limits

- Inferred sessions are an estimate, not verified identity.
- Failure-code storage was added after the live runs; older rows have empty codes.
- No session-level token/cost budget is enforced. Existing request/retry/deadline limits
  remain.
- No session UI; SQLite is the source of record.

## 5. Evidence

`internal/storage/sqlite.go`, `internal/gateway/stream.go` (`finishTurn`), and
`TestRecordTurnAndSignals`. No session-based production decision was added.
