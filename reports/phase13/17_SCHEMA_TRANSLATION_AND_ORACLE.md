# Schema translation and independent oracle

Translator: internal/compat/gemini_translate.go.
- Default: exact only. Rewrites are draft-independent equivalences.
- `closed_objects` (opt-in): additionally drops `additionalProperties: false` from the generation schema.
- Every change is recorded (path, kind, exact), returned on `Outbound.SchemaChanges`, and counted in
  `baton_compat_schema_changes_total`.
- Remote `$ref`s are never fetched. Property order is preserved.

Exact rewrites:
- `anyOf`/`oneOf [S, null]` and `type [X, null]` become nullable.
- Local `$ref` (any JSON Pointer into the same document, including sibling properties such as `#/properties/start`)
  is inlined, bounded against exponential expansion. Annotation siblings are kept. Validation siblings follow the declared draft: ignored
  under draft-04..07, conjunctive under 2019-09/2020-12, refused when no `$schema` says which.
- `allOf` with disjoint keywords is merged, with `required` unioned.
- `additionalProperties: true` and `{}` are dropped.
- String `const` becomes `enum`.
- `$schema` and `$comment` are dropped, and so are definitions once inlined.

Oracle (tools/phase13/schema_oracle/oracle.py): python-jsonschema plus hypothesis-jsonschema, independent of Baton's
validator.
- Back-translation: an independent back-translation of the Gemini dialect.
- Instance generation: from both the original and the translated schema, plus structural mutations, boundary values
  at every position (long and empty strings, extreme numbers, long arrays) and generic values.
- Drafts: Draft 7 and Draft 2020-12, unless the original declares one.
- Pass rules: exact translations must agree on every instance; relaxations must never reject an instance the original
  accepts.

Result: 277/277 agree (100 exact, 177 relaxed; 175 relaxed schemas observed widening) over
289,245 instances.

Negative control: 12 deliberately corrupted translations; 11 caught. The one miss "tightened" a
schema whose only property was already required, so nothing actually changed. A first oracle version missed dropped
`maxLength` constraints; boundary mutations were added because of that, and the control re-run shows the fix.
