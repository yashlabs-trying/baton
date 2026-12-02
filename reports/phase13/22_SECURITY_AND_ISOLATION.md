# Security and isolation

- Tenant isolation: compiled-schema cache keyed by tenant (no cross-tenant hit-timing channel);
  `TestSchemaCacheTenantPartitionAndHits`. Existing tenant credential scoping and cache_salt unchanged.
- Memory abuse: declared lengths are not trusted (growth bounded at 8x the bytes received); oversized declared
  lengths are refused before reading; optional global body budget; `MaxBytesReader` kept as defense in depth (it
  also closes the connection on overflow).
- Schema expansion: local `$ref` inlining is bounded (512 expansions, 20,000 schema objects), so an exponential
  "billion laughs" schema is refused in milliseconds (`TestGeminiTranslateBoundsExponentialExpansion`).
- Remote references: Gemini translation never fetches `$ref` targets; non-local references are refused under every
  policy.
- No silent schema weakening: default policy exact-only; the one configurable relaxation is recorded per path,
  counted in metrics, and enforced post-generation by the gateway (reliability mode is always strict or strict_full
  by config validation).
- Strict JSON contract preserved: duplicate keys at every depth, UTF-8, depth, number grammar and trailing data, by
  differential fuzz. Case-folding aliases cannot smuggle a second binding past the span splice (fallback path).
- Secrets: the LiteLLM master key used for local testing was generated per run, stored with mode 600 outside the
  repository, and is not in any artifact.
- Generated code: Phase 13 executed no model-generated code. The WSL Bubblewrap sandbox is not used or changed.
