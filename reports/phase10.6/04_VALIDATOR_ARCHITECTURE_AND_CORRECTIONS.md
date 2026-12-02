# Validator architecture and corrections

The smallest safe correction was chosen over a new dependency:

1. Detect the root dialect once per schema.
2. In `validate`, validate the `$ref` target and, unless draft-07, continue into sibling assertions instead of returning.
3. Register only root `$defs`/`definitions`; nested definitions are not globally addressable.
4. Reject unsupported `$schema` values at compile time.
5. Add warnings for unsupported reference forms and `$id`.
6. Narrow `resolve` to the supported root-definition pointers.

This preserves one native validator and one lifecycle. No external validator is in the production runtime. The trade-off is explicit rejection/abstention for references outside the subset, not silent acceptance.
