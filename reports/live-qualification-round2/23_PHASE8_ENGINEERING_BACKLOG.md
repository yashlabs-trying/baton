# Phase 8 engineering backlog

P0:
1. `internal/protocol/openai.go` unknown-field compatibility policy: strict default + explicit allowlist; tests with `foo`, `metadata`, `store`, `service_tier`.
2. Structured tool-validation error contract (4xx/typed body) with tool id, call id, path, missing field, retryable, executed=false; update `internal/reliability/validate.go`/gateway.
3. Responses upstream adapter decision: implement only if required; currently missing.
4. Gemini `additionalProperties` schema policy: reject or warn, never silent loss (`internal/compat/proto_gemini.go:cleanSchema`).

P1:
5. Expose provider usage cost in Baton normalized usage (AICredits field is dropped).
6. Composio connection/auth onboarding for a disposable benchmark identity; then 20-tool workflows.
7. Native outbound provider tests against a direct provider account (not only AICredits).
8. Model display / route alias clarity.

P2:
9. MCP optional adapter decision (evidence does not support native).
10. Tool-schema cache; context externalization; GPU Q3.
