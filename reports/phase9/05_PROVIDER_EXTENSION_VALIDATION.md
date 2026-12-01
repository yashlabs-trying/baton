# Provider extension validation

Frozen Phase 8 defect: config allowlist existed but `gateway.go` called `DecodeOpenAIChatRequest`; request with `foo` returned 400. Qual4 one-line fix (`DecodeOpenAIChatRequestAllow`) made allowed `foo` pass Baton; denied `bar` remained 400. AICredits upstream ignored `foo` in a simple no-tool request, returning 200.

Security policy: allowlist is deployment-only, names validated, sensitive/routing names rejected. Allowed fields are ignored for IR but remain in RawBody for same-protocol forwarding; cross-protocol dropping must be documented. This is a **P0 Phase 10 fix**.
