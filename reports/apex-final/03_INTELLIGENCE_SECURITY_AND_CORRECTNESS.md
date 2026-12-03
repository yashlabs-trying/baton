# 03 — Intelligence, security and correctness

## Structured output: final semantics

| Mode | Before dispatch | After dispatch | Header (`X-Baton-Response-Validation`) |
|---|---|---|---|
| off | forward `response_format` unchanged | nothing | none |
| observe | forward any schema | never rejects | `valid`, `invalid`, `not_json`, `partially_verified`, `unsupported_schema`; streams: metric `unavailable` |
| enforce | 400 `invalid_schema`, or 422 `unenforceable_schema`; **0 upstream calls** | anything but `valid` → 502 `response_format_violation`, no regeneration; streams buffered (bounded by `max_buffer_bytes`) | `valid` only on success |

**Not enforced (making a schema `partially_verified` or `unenforceable` in enforce
mode):** `multipleOf`, `if`/`then`/`else`, `contains`/`minContains`/`maxContains`,
`prefixItems`, `additionalItems`, `dependencies`, `dependentRequired`,
`dependentSchemas`, `unevaluatedProperties`/`unevaluatedItems`, `$dynamicRef`,
`$recursiveRef`, non-local or unresolvable `$ref`, nested `$id`/`$schema`, and the same
definition name in both `$defs` and `definitions`.

**Treated as annotations (never block):** `title`, `description`, `$comment`,
`examples`, `default`, `deprecated`, `readOnly`/`writeOnly`, `format`,
`content*`, root `$id`, `$anchor`, and non-standard keys such as `x-*` and
`propertyOrdering`.

Enforce on a buffered stream costs TTFT: no byte leaves before validation. Use
observe for interactive streams.

## Tool contracts

Validation always uses the original catalog. A *repaired* call (R1 structural, R2,
Python literal, double-escape) whose schema has unenforced semantics is now rejected
as `repair_unverifiable`. Unrepaired calls behave as before, so compatibility is
unchanged for schemas Baton doesn't claim to enforce. MASI already abstains when an
original schema has any warning.

## Tool catalog

The selector is unchanged from Apex and still equivalent: 13,000 differential cases,
0 mismatches, on final code. Stickiness and restoration semantics are as documented
in Apex (stateless; next-turn restore; compaction caveat).

**Large-catalog sizing:**

| Catalog | `reliability.max_tools` | `reliability.schema_cache_entries` | `server.max_body_bytes` |
|---|---|---|---|
| ≤128 | default | default (512) | default (8 MiB) |
| 500 | 500 | ≥500 | ≥ catalog bytes + messages |
| 1,000 | 1000 | ≥1000 | same |
| 5,000 | 5000 (requires `tool_catalog.mode: experimental`; ceiling 8,192) | ≥5000 | about 2 MiB of tools |

Every original schema is still compiled for authorization and validation. The index
cache is bounded at 256 catalogs / 64 MiB per process, accounted as estimated bytes.
Gemini accepts at most 128 declarations, so the shortlist is what makes larger
catalogs usable there.

## Gemini names

Covered by tests: digits, invalid characters, Unicode, the 64/65-character boundary,
hash collisions, reserved-prefix confusion (`_e.1tool` vs a tool literally named
`_e.1tool`), parallel calls, tool-result association by id, and unknown names. End to
end, translated names are authorized and schema-checked against the original catalog;
undeclared provider names are rejected.

## Runtime scoping

`generation.runtime: vllm-0.10` applies only when the serving backend is the primary
`backend.name`.

## Security review (this phase)

New paths add bounded messages (at most 3 schema paths), fixed-set metric labels and
no credentials. Cross-tenant: the catalog cache key includes the tenant (mutation
detected). Session ids remain HMAC-scoped. Not re-audited this phase: SSRF and redirect
handling, auth, and admission (Apex evidence stands).

**Mutation checks (8/8 detected):** dispatching an unenforceable schema, accepting a
partial result, missing `dependentRequired`, removing the repair gate, over-strict root
`$id`, wrong translated identity, cross-tenant cache key, validating against the pruned
catalog.

Mock tests verify protocol behavior only. They don't reproduce the research
quality gains (for example 0/24 → 20/24); that needs live qualification.
