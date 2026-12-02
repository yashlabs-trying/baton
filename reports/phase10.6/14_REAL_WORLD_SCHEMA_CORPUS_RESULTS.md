# Real-world schema corpus results

Command: `go run ./tools/phase10/masi_corpus reports/live-qualification-round1/evidence/tool_schema_corpus.jsonl`.

- 3,000 records / 3,000 slugs.
- Compile: 2,992; no unenforced keyword: 2,954.
- Root `additionalProperties:false`: 455.
- MASI applied: 452 (was 454).
- No applicable location: 2,545.
- Validation incomplete: 3 (was 1).
- Removed bytes: 13,108 of 3,347,674.
- Compile p50/p99: 7.0/216 µs; Apply p50/p99: 8.5/210 µs in the quiet re-run.

Lost eligibility is exactly two `0XARCHIVE` schemas using `$ref` to `#/properties/...`; the new gate refuses them. That is safer than the old accidental activation. Remaining unsupported keywords are unchanged (`propertyNames` 24, etc.).
