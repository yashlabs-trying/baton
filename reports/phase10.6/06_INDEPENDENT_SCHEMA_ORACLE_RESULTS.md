# Independent schema-oracle results

Oracle: Python `jsonschema` 4.26.0, using `Draft202012Validator` and `Draft7Validator` according to the declared schema.

Suite: 2,000 generated cases, 4,400 valid/invalid instances, deterministic generation. Result: **0 mismatches** for supported semantics (`schema_oracle_results.json`).

The suite covers 500 nested-ref cases, 500 definition-collision cases, 500 basic constraint/array/union cases, and 500 dialect cases. It is not a proof of full JSON Schema compliance; unsupported keywords remain warnings and are outside the oracle agreement claim.

The original Phase 10.5 P0 fixtures are separately preserved; their before/after outcomes are in `defect_reproductions.jsonl`.
