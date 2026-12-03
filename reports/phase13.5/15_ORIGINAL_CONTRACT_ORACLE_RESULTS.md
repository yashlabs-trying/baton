# Original-contract oracle results

Two independent checks (python-jsonschema plus hypothesis-jsonschema; Baton's code is not used to decide validity).

1. Baton's authoritative validator vs the oracle (new in 13.5; tools/phase13_5/contract_oracle,
   internal/schema TestP135ContractOracle). 1000 schemas, 188,321 generated
   instances (valid, invalid, structural and boundary mutations), each checked under both dialects.

| dialect | agree | false accept | false reject |
|---|---:|---:|---:|
| json_schema | 188321 | 0 | 0 |
| openapi | 188321 | 0 | 0 |

   Before the pointer-reference fix (commit d173f0e) the same run gave 124 false rejections and
   0 false acceptances per dialect, all `schema_ref_unresolved`.
   The oracle itself needed one correction: JSON Schema patterns follow ECMA-262, where \d is ASCII; Python's \d
   is Unicode. Patterns are evaluated with ASCII classes (relabel.py). Remaining limitation: ECMA \s also matches
   Unicode spaces. `propertyNames` (25 schemas) is a known unenforced keyword; no instance exercised a difference.

2. Gemini translations vs the original (both dialects, exact and closed_objects): 681/681 schema runs agree over
   748,139 instances. Exact translations must accept exactly the same instances; relaxations must never reject an
   instance the original accepts.

| dialect / policy / mode | schemas | agree | instances |
|---|---:|---:|---:|
| json_schema/closed_objects/relaxed | 177 | 177 | 138,961 |
| json_schema/exact/exact | 227 | 227 | 322,327 |
| openapi/closed_objects/relaxed | 177 | 177 | 138,961 |
| openapi/exact/exact | 100 | 100 | 147,890 |

Streaming tool delivery uses the same validator and tool set as non-streaming (shared `ValidateCalls`); the
regeneration and cancellation tests run both paths.
