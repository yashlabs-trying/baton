# 06: Existing validator capability audit (`internal/schema`)

The full matrix is in `evidence/validator_capability_matrix.json`.

**Enforced:** type, properties, required, additionalProperties (bool and
schema), items (single), enum, const, min/max, exclusive bounds (number
form), min/maxLength, pattern, min/maxItems, uniqueItems, min/maxProperties,
anyOf/allOf/oneOf/not, and local `$ref` to `#/$defs/x` or `#/definitions/x`.

**Recorded as warnings, not enforced:** patternProperties, propertyNames,
dependentRequired/Schemas, if/then/else, prefixItems, contains,
unevaluatedProperties, multipleOf, OpenAPI `nullable`, and vendor keywords.

**Gaps found in this audit (pre-existing, not changed in Phase 10):**

1. A `$ref` node ignores its sibling keywords. MASI refuses a root `$ref`.
2. `$defs` are keyed by bare name across the whole document, so nested
   definitions with the same name overwrite each other.
3. Patterns use Go RE2, not ECMA-262. ECMA lookarounds make compilation fail,
   and today that fails the **whole request** with `invalid_tool_schema`.
   This affects 8 of 2,782 unique Composio schemas.
4. Refs that aren't `$defs`/`definitions`, or that use JSON-pointer escapes,
   produce `schema_ref_unresolved` at validation time. This fails closed.

**Corpus (2,782 unique schemas):** 2,774 compile, and 2,739 compile with no
unenforced keyword. The most common unenforced keyword is `propertyNames`
(24). MASI's gate only cares about schemas whose root has
`additionalProperties:false`. Of those, exactly one was refused
(`propertyNames`).
