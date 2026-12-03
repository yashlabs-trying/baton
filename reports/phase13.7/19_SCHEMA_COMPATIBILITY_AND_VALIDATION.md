# 19 Schema compatibility and validation

**propertyNames fix (13.6, `877907f`).** Verified across the 2,151 corpus witnesses and 21 synthetic forms:
- pattern, `\d` classes, maxLength, minLength and Unicode length;
- enum, const, `false`, `true`, `type`, format (an annotation in both validators);
- `not`, anyOf, allOf and a local `$ref`;
- nested objects, array items;
- combinations with properties, `additionalProperties:false`, patternProperties and min/max properties.

All agree with the oracle.

**New repair (`1d845b2`): `patternProperties` is now enforced.** It was a declared-unenforced keyword (flagged with a warning), and so a false-acceptance class.

Semantics follow 2020-12: each member is validated against `properties` and against every matching pattern schema, and `additionalProperties` applies only to members matched by neither. Patterns use RE2, which has ECMA-262's ASCII classes. Test: `internal/schema/phase137_patternproperties_test.go`.

**Effects elsewhere:**
- MASI's abstention test switched to `dependentSchemas` as its example of an unenforced keyword. MASI now applies to schemas with patternProperties, which is safe because their contract is fully validated.
- The Gemini translator is unchanged, and its tests pass.

**Is authoritative validation complete within its declared scope?** Yes, for the keywords it enforces. On every oracle set (191,054 instances in both dialects) there are 0 false accepts and 0 false rejects, and no corpus schema now uses an unenforced keyword.

**Still unenforced (declared, with warnings):**
- `dependentSchemas`, `dependentRequired`, `unevaluated*`;
- `$id`-relative references and remote references;
- `format` as an assertion.

A schema using any of these is flagged, and MASI abstains on it.

**Not in Baton's scope:** client semantic invariants beyond schemas, such as "this file must contain valid JSON". The MASI escape signature is the one semantic check added, and it only triggers a regeneration; it never rejects.
