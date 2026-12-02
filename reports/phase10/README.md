# Phase 10: Model-Aware Schema Intelligence

Start with `00_EXECUTIVE_VERDICT.md`. Then read `01` (evidence), `04` (design),
`19` (what was actually run) and `24` (verdicts and the 30 answers).
Developer guide: `docs/MODEL_AWARE_SCHEMA_INTELLIGENCE.md`. GPU bundle:
`tools/gpu_p10/RUNBOOK.md`.

`evidence/`
- `candidate_manifest.json`: source identity and file hashes
- `phase9_reconciliation_output.txt`, `scripts/`, `phase9_gpu_causal_sha256.txt`
- `profile_registry_snapshot.json`, `transformation_capability_matrix.json`, `validator_capability_matrix.json`
- `schema_corpus_results.json`, `gemini_audit_nondeterminism.txt`
- `masi_test_results.json`, `race_results.txt`, `full_suite_results.txt`, `providerbench_local.json`
- `perf_*` (raw runs and summary)
- `native_regen_rawbody_probe.txt` (+ the probe test source)
- `frozen_hypotheses.json`, `partition_index.json`, `partition_C_fresh_manifest.json`, `partition_E_escape_manifest.json`
- `profile_promotion_checklist.json`, `final_verdict.json`
- `SHA256SUMS`

The directive's per-milestone files that would only repeat another report are
folded into the report that owns the topic (for example, the streaming and
security test results are in `masi_test_results.json`).
