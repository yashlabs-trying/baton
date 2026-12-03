# Remaining schema compatibility

Acceptance over 1000 schemas (both nullable dialects give identical counts):
former check 683; exact (default) 695; closed_objects (opt-in)
872; relax-all (library only) 1000.

The 128 schemas still refused under closed_objects, by family:

| family | schemas | exact representation in the conservative dialect? |
|---|---:|---:|
| non-null anyOf (e.g. string or integer) | 110 | no: needs Gemini anyOf (documented, unverified per model) |
| additionalProperties as a map schema | 8 | no: needs Gemini additionalProperties or parametersJsonSchema |
| non-null type union | 7 | no: equivalent only as anyOf |
| oneOf without a null pair | 3 | no |

Resolved this phase: the two schemas with local JSON Pointer refs (#/properties/start) are now inlined by the
translator and resolved by the validator (they remain refused only for other constructs).

Not done, deliberately: passing anyOf or additionalProperties through on the strength of documentation alone. Each
is a provider guarantee question (does Gemini constrain generation to them?), so they stay prepared experiment X4.
Relaxation never stands in for provider-native strict generation without explicit configuration, and every relaxation
is recorded; Baton's post-generation validation is reported as such, not as a generation guarantee.
