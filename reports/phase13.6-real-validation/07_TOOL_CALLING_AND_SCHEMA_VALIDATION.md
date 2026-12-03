# Tool calling and schema validation

- Fresh tool-call arm results: Direct 10/27, LiteLLM 10/27, Baton-MASI 7/27. The three explicit lookup tasks were 1/3 Direct, 1/3 LiteLLM and 0/3 Baton; Baton stopped after the lookup in all three and never wrote the required final artifact.
- Hosted tool probe: all successful arms selected `lookup_record` with key `K00`; no argument-escaping difference appeared in that smoke.
- **propertyNames:** the bug was confirmed before the fix; four negative fixtures (pattern, length, false schema, nested value) were accepted by the old validator. After the fix all four agree with the independent expected verdict. The supplied Phase 13.5 report identified 25 propertyNames schemas.
- The full 188,321-instance oracle was not rerun: the package contains its summary and ECMA instances but not the source schema corpus, so the Go oracle test skipped with `oracle inputs not set`. This is a gap, not a pass.
- `additionalProperties`, nullable and local pointer behavior were not changed in this campaign.
