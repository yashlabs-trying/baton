# Recovery effectiveness

## Qualification 1 result

- Baton raw deterministic repair = 67/90.
- Baton raw no-repair = 67/90.
- Identical success on all 90 tasks, same turns (229), same tool calls (155),
  same wall time within 1 s.
- No recoverable single-quote defect occurred in that manifest; repair was not
  exercised. This is **zero net benefit and zero harm**, not evidence that repair
  is useless.

## Local controlled evidence

| Control | Result |
|---|---|
| Five recorded single-quote addfn envelopes | 5/5 deterministic recovery |
| Valid JSON / apostrophes / escapes / Unicode / nested | unchanged |
| Duplicate keys, unquoted key, trailing comma, unterminated, deep, oversize | rejected |
| Raw-path single-quote end-to-end | 200, exact args |
| Native content envelope, exact-only | opt-in recovered |
| Prose containing an example envelope | not recovered |
| Unknown tool / missing required / invalid type | typed failure |
| BatonBench recovery suite, Baton | 6/6 local |
| BatonBench recovery suite, recovery disabled | positive control rejected; negative unchanged |

## Policy

- R4/corrective inference remains off by default.
- Regeneration and backend retries remain mutually exclusive.
- Deterministic repair only runs after strict decoding fails, and is revalidated
  against the schema.
- Negative controls never modified.

## Q2 evaluation design

Three separate categories:

A. Natural model failures (fresh tasks, no corruption).
B. Controlled fault injection (separate suite; not mixed into ordinary comparisons).
C. Originally correct negative controls.

Measure activation frequency, detection precision/recall, correct vs incorrect
repairs, regressions, extra calls/tokens, latency and verified outcomes. A
positive net benefit is required before enabling anything beyond deterministic
repair by default.

No evidence yet justifies enabling broad R4 or claiming agent-level recovery
benefit.
