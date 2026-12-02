# 15: Security and tenant isolation

- **No new trust surface.** Clients cannot select, enable or influence a
  profile. Profiles are compiled in, and activation is deployment config
  checked at startup. Model output cannot change the registry, validation
  rules, provider settings or permissions.
- **No shared mutable state.** The registry is a read-only slice returned by
  copy, and each request's compiled contract lives on its own request
  context. 40 concurrent requests with same-named tools and different
  constraints were each validated against their own contract, under `-race`.
- **No network access from schemas.** The validator resolves only local
  `#/$defs` and `#/definitions` refs. Remote refs fail closed.
- **Bounded work.** Strict decode depth is 128, body size is bounded by the
  existing `max_body_bytes`, tool count by `max_tools`, and schema size by
  `max_tool_schema_bytes`. The fuzz target ran 3.9 million executions with no
  panic, no input mutation, and an idempotent, strictly decodable output
  whenever it applied.
- **Privacy.** Metrics carry profile, outcome and a closed set of reasons.
  Spans carry the same plus counts. The only client-derived detail is a
  top-level field name capped at 64 bytes, and it stays in the Decision, not
  in metrics or headers. No schema text, arguments, prompts or credentials
  are recorded.
- **Not an authorization layer.** A schema-valid call can still be harmful.
  Tool authorization, consent, sandboxing and semantic checks stay with the
  executor. Baton's existing tool allowlist is unchanged.
