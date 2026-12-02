# 14: Real-world schema corpus results

Command: `go run ./tools/phase10/masi_corpus reports/live-qualification-round1/evidence/tool_schema_corpus.jsonl`.
Full per-schema output: `evidence/schema_corpus_results.json`.

The corpus has 3,000 records, 3,000 unique slugs, and **2,782 unique schemas
by content**. Counts below are unique-by-content unless stated otherwise.

| Measure | Value |
|---|---:|
| Compile in the authoritative validator | 2,774 |
| Compile with no unenforced keyword | 2,739 |
| Compile errors (ECMA lookahead in `pattern`) | 8 |
| Root `additionalProperties:false` | 368 |
| MASI applied | 367 |
| MASI refused (`validation_incomplete`: `propertyNames`) | 1 |
| No applicable location | 2,414 |
| Nested-only `additionalProperties:false` left untouched | not separately counted (kept by design) |

Per-record figures (3,000 records, including content duplicates): applied
454, no change 2,545, refused 1. Schema bytes total 3,347,674; MASI removed
13,166 (0.39%).

Per-schema latency (one tool per request, sandbox): `Apply` p50 8.6 µs,
p90 32 µs, p99 217 µs, max 4.7 ms (largest schemas). Original-schema compile:
p50 7.6 µs, p99 217 µs.

These are **coverage numbers, not benefit numbers.** Whether removing the
keyword changes model behavior for any of these schemas is unknown. The
corpus contains schemas, not tasks.
