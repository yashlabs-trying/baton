# ADR 0005: SQLite and hash-only session persistence

Status: accepted (Phase 1)

## Context

Session-aware diagnostics are useful, but storing agent prompts or tool arguments
creates a sensitive data store and a cross-tenant risk.

## Decision

- SQLite (pure-Go driver, WAL) for local persistence.
- Store prompt HMAC and tool-argument SHA-256, not raw content.
- Store counts, finish reasons, repair/recovery class, and observational signals.
- Reject `allow_prompt_persistence: true` until a reviewed design exists.

## Consequences

- Useful loop/repeat metrics without retaining prompt text.
- Rotating the HMAC key changes prompt identity.
- Distributing sessions requires a Phase 6 design.
