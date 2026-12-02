# Final verdict

**Validator: PASS WITH EXPLICIT LIMITATIONS. MASI safety: PASS WITH CONDITIONS. Regeneration: CORRECTED — LIVE USEFULNESS UNVERIFIED. SDK retry: PARTIALLY MITIGATED FOR OPENAI 3.19.2. Performance: NO MATERIAL DISABLED-PATH REGRESSION OBSERVED. Qualification readiness: READY FOR CONTROLLED GPU QUALIFICATION. Profile: REMAIN DISABLED. Championship: DO NOT INITIATE.**

Answers to the 50 executive questions:

1-3. The nested-ref defect was a `$ref` early return; collisions came from one global bare-name `$defs` map; supported dialects are absent/2019-09/2020-12 (siblings apply) and draft-07 (siblings ignored), with others rejected.
4-5. Fully enforced assertions are listed in `validator_capability_matrix.json`; unsupported warnings include patternProperties, propertyNames, dependentRequired, conditionals, multipleOf, `$id`, remote/pointer refs and others.
6-8. Original false accept/reject cases are corrected; 2,000 oracle cases / 4,400 instances have zero mismatches for supported semantics.
9. MASI cannot activate on an incompletely validated original schema when the compiler warns; remote/non-root refs now warn.
10-11. Corpus eligibility is 452/3,000 records (was 454); non-MASI validation now enforces the corrected sibling/definition semantics.
12-14. No invalid streamed call was observed locally; parallel batches are all-or-nothing; request-local contracts isolate tenants by construction, live not tested.
15-20. Model ID/template/backend name are checked; version/parser/template bytes/revision remain assertions; route failover is untested; no per-request probe; automatic selection remains blocked.
21-24. Regeneration was stale `RawBody`; it is corrected, the intended body now reaches the wire, and ineffective dispatch is prevented by rebuilding; live usefulness unverified.
25-30. Tested SDK 502 goes 3→1 requests; only openai-python 3.19.2 is verified; transient 429/5xx behavior preserved; waste reduction is demonstrated for this case only; no extra inference or network hop added.
31-40. +140/−9 production lines, no dependency change, disabled-path allocation parity, validation/transform overhead ~39 µs, runtime binding one branch; remaining blockers are live evidence and actual runtime attestation.
41-46. Capture-only preserves bytes; drop and restore self-tests pass (restore preserves manifest order and a 2.1 MB capture); GPU plan is prepared but not authorized; manifests are frozen; verifier correctness remains a live prerequisite.
47-50. Unresolved: fresh/general/escape behavior, cross-model sensitivity, live SDK coverage, actual runtime identity. MASI is safe enough for controlled live qualification after the external attestation; Baton is ready for Phase 10.7, not production.

Evidence: `reports/phase10.6/evidence/`. No GPU, hosted inference, Composio or paid resource was used.
