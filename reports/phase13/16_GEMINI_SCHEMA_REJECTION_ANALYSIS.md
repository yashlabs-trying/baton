# Gemini schema rejection analysis (the 317)

Corpus: the first 1,000 Composio v3 tool schemas captured in Phase 12
(reports/phase12-ultimate5h/evidence/composio_schemas.jsonl). The former check (`cleanSchema`) refuses
317, reproducing Phase 12's number exactly.

The former check reports whichever unsupported key its map iteration hits first, so its per-keyword counts are
arbitrary. A keyword-position walk of every rejected schema gives the real shape:
- additionalProperties:false: 302 occurrences in 243 schemas
- anyOf with null branch: 264 occurrences in 84 schemas
- anyOf without a null pair: 120 occurrences in 62 schemas
- additionalProperties:true/{}: 57 occurrences in 35 schemas
- additionalProperties:<schema>: 9 occurrences in 8 schemas
- $ref to another location in the same document: 8 occurrences in 2 schemas
- oneOf without a null pair: 3 occurrences in 3 schemas
- refused only because a property was *named* like a keyword: 0 schemas. Erratum: the 706b335 commit message says 2; in those 2 schemas the former check reported a property name, but each also contains a real unsupported keyword.

What each schema needs (minimum regime that accepts it):

| needed construct(s) | schemas |
|---|---:|
| additionalProperties:false | 177 |
| additionalProperties:false + non-null anyOf | 57 |
| non-null anyOf | 53 |
| exact translation | 13 |
| additionalProperties:<schema> | 8 |
| additionalProperties:false + non-null anyOf + non-null type union | 4 |
| additionalProperties:false + non-null oneOf | 3 |
| additionalProperties:false + non-null type union | 2 |

Regimes over all 1000 schemas:
- former: 683 accepted
- exact-only (Phase 13 default): 695 accepted (13 recovered, 1 newly refused: a non-null type union that Gemini cannot parse)
- closed_objects (opt-in): 872 accepted (190 recovered)
- relax-all (library only, not configurable): 1000 accepted

Dialect finding: 142 of 1,000 schemas embed OpenAPI `nullable` inside JSON Schema. Gemini honours it; JSON Schema
validators, including Baton's authoritative validator, ignore it. A Gemini call returning `null` there fails
validation visibly (not silently). This is pre-existing and needs an owner decision on the authoritative dialect
(OPP-45).
