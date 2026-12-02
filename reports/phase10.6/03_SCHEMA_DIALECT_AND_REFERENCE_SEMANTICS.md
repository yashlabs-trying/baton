# Schema dialect and reference semantics

Documented supported policy:

- absent `$schema`: internal 2020-12-like semantics; `$ref` siblings apply;
- 2019-09/2020-12: siblings apply;
- draft-07: siblings ignored, matching that dialect;
- all other declared dialects: explicit compile error.

References supported: local `#/$defs/name` and `#/definitions/name`, root definitions only, no pointer escapes. Nested definitions are annotations and cannot collide with root definitions. Remote references, anchors, `$id` base changes, nested pointers and recursive/dynamic refs are unsupported; they produce warnings and MASI abstains. Unresolved references fail closed with `schema_ref_unresolved`; cycles hit the existing depth guard.

This is an explicitly restricted validator, not full standards compliance. It is correct for the verified subset and refuses the rest.
