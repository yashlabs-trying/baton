# Nullable dialect correction

Finding: 142 of 1000 Composio schemas use OpenAPI `nullable`. Classification
(TestP135SchemaCorpus): all 142 are OpenAPI-style only (no JSON Schema null unions or
`type: null` alongside), and none declares `$schema`. JSON Schema defines no `nullable`; validators (Baton's and
python-jsonschema) ignore it, while Gemini's Schema honours it. Before this phase Gemini could therefore emit nulls
that Baton's validation rejected.

Policy (commit 3df4618): `reliability.nullable_dialect` is explicit and applied on both sides.
- json_schema (default, validation unchanged): `nullable` is an annotation; the Gemini translator removes it (exact:
  the accepted instance set is unchanged), so generation no longer admits null.
- openapi: the validator adds null to the declared types (OpenAPI 3.0.3: enum and other constraints still apply);
  Gemini receives `nullable: true`, which means the same there.

`nullable` is not silently dropped from the contract and is never equated with JSON Schema null unions: the
translator only touches the source keyword, never the nullable it produces itself from null unions, and properties
named `nullable` are names. Compiled schemas are cached per dialect. Recommendation for Composio-style catalogs:
`openapi`, since that is the dialect they are written in; the default stays conservative.

Independent verification: report 15.
