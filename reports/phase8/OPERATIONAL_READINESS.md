# Operational readiness

Existing: /healthz, /readyz, graceful shutdown, request IDs, structured logs, metrics, rate/concurrency limits, redaction, session isolation, config validation.
Phase 8 adds: explicit error-code/executed/corrective headers, unknown-field policy visibility via config, Responses provider registration. Remaining gaps: operator cannot yet see dropped allowed fields on cross-protocol paths or schema-approximation warnings (strict rejection avoids the latter), and no per-stage upstream capture by default.
