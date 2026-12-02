# Phase 13 reports

Candidate `357b142` on `feature/phase13-extreme-inference-optimization`, baseline `5e36c6a`.
Start with `00_EXECUTIVE_VERDICT.md`. Every number is computed from `evidence/` by `tools/phase13/build_reports.py`.

Naming note: the specification's exact report titles, executive-question wording (sections 79-84) and category names
(section 89) were not available verbatim when these reports were generated. The 29 reports, 60 questions and 15
categories follow the specification's numbering and themes; their titles and wording are reconstructions.

## Reports
- 00_EXECUTIVE_VERDICT.md
- 01_BASELINE_AND_ENVIRONMENT.md
- 02_SOURCE_LEVEL_RESEARCH.md
- 03_ARCHITECTURE_RECONSTRUCTION.md
- 04_OPTIMIZATION_REGISTER.md
- 05_REQUEST_PROCESSING_MAP.md
- 06_LARGE_REQUEST_PERFORMANCE.md
- 07_PARSER_AND_SINGLE_PASS_DECODE.md
- 08_BODY_READ_AND_MEMORY_ADMISSION.md
- 09_SIZE_AND_CONCURRENCY_SWEEP.md
- 10_MEMORY_AND_RESOURCE_BOUNDS.md
- 11_MODEL_SPECIFIC_TOOL_INTELLIGENCE.md
- 12_COMPILED_SCHEMA_REUSE.md
- 13_CACHE_INTELLIGENCE.md
- 14_BACKEND_AWARENESS_AND_RECOVERY.md
- 15_WASTE_AND_TOKEN_OPTIMIZATION.md
- 16_GEMINI_SCHEMA_REJECTION_ANALYSIS.md
- 17_SCHEMA_TRANSLATION_AND_ORACLE.md
- 18_ROUTING_SIMULATION.md
- 19_COMPETITIVE_COMPARISON_LITELLM.md
- 20_ABLATION_RESULTS.md
- 21_REGRESSION_AND_CORRECTNESS.md
- 22_SECURITY_AND_ISOLATION.md
- 23_COMPLEXITY_DELTA.md
- 24_LIVE_TEST_PREPARATION.md
- 25_FUTURE_LIVE_HYPOTHESES.md
- 26_EXECUTIVE_QUESTIONS.md
- 27_CATEGORY_VERDICTS.md
- 28_PACKAGING_AND_REPRODUCTION.md

## Machine-readable artifacts (23)
- ablation_results.json
- allocation_samples.jsonl
- architecture_decisions.json
- backend_telemetry_results.jsonl
- baseline_manifest.json
- cache_routing_results.jsonl
- candidate_manifest.json
- competitive_scorecard.json
- complexity_delta.json
- environment_manifest.json
- final_verdict.json
- future_live_hypotheses.json
- inference_waste_results.jsonl
- large_request_results.jsonl
- model_intelligence_results.jsonl
- optimization_register.json
- oracle_validation_results.jsonl
- performance_samples.jsonl
- regression_results.json
- request_processing_profiles.jsonl
- schema_compatibility_results.jsonl
- security_results.json
- source_research_manifest.json

## OpenCode integration
Baton is an OpenAI-compatible endpoint: point OpenCode's OpenAI-compatible provider `baseURL` at
`http://<baton-host>:<port>/v1` with `Authorization: Bearer <token>` (example in the repository README). Phase 13 adds
no client-visible API change. The new options are server-side configuration: `server.max_inflight_body_bytes`,
`reliability.schema_cache_*` and `providers[].schema_relaxation`. Import the branch from `baton-phase13.bundle`, or
apply `baton-phase13-patches.zip` with `git am --keep-cr` onto the baseline snapshot (report 28).
