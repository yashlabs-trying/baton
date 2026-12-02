from pathlib import Path

out = Path(r"C:\Users\yashs\baton-qual6-masi-live\reports\phase10.7")
out.mkdir(parents=True, exist_ok=True)
R = {}

R["00_EXECUTIVE_VERDICT.md"] = """# Executive verdict

**Live model-aware schema qualification: BLOCKED / NOT RUN. Local preflight: PASS WITH CONDITIONS. MASI profile: REMAIN DISABLED.**

The Phase 10.6 candidate is frozen and locally reproducible: tag `ff891ed`, production code `31b8a5e`, source tree identical between them (only reports/evidence differ). The frozen tag passed build, vet, 731 tests, race, ProviderBench 803/805, transformation and oracle evidence, and the corrected capture-proxy self-test.

No GPU was rented or contacted because this assignment did not explicitly authorize GPU activation. More importantly, the local preflight found a **sandbox blocker**: the task verifier executes generated Python with inherited environment and host network access. That violates the generated-code safety requirement. Running live coding tasks against this harness would risk credential and host exposure.

A 90-minute campaign is prepared but must not start until:
1. GPU activation is explicitly authorized;
2. the generated-code verifier runs in an isolated container/bwrap/firejail with sanitized env, no network and resource caps;
3. actual runtime identity is verified on the serving process;
4. smoke captures prove A/F/E/G representation equality.

No causal, intelligence, efficiency or competitive result is claimed. Historical Phase 9 evidence remains **strong evidence**, not a new confirmation.
"""

R["01_CANDIDATE_AND_EXPERIMENTAL_INTEGRITY.md"] = """# Candidate and experimental integrity

Frozen tag: `ff891ed` (`phase10.6-candidate-frozen`). Production code: `31b8a5e`. Source diff between them is empty for `internal/`, `cmd/`, `profiles/`, `configs/`, `go.mod`, `go.sum`; the tag differs only through reports, evidence, scripts and test aliases.

Binary: `bin/baton_p10.7_linux_amd64`, SHA-256 in `candidate_manifest.json`. Capture proxy: `tools/phase10_5/safe_capture_proxy.py`. Task manifest and verifier hashes: `task_manifest_hashes.json`, `task_partition_validation.json`.

The historical 16-task manifest was extracted from the frozen 36-task Q2 manifest. Fresh C (60), escape E (40) and sealed general F (60) manifests retain their recorded hashes. No candidate code or task manifest was modified.
"""

R["02_LOCAL_PREFLIGHT_RESULTS.md"] = """# Local preflight results

Rerun on the frozen tag with Go 1.24.7 (WSL, CGO enabled, real SQLite):

- `go mod verify`: pass; build: pass; vet: pass.
- `go test ./...`: **731 pass, 0 fail, 6 benchmark-gated skips**.
- `go test -race ...`: pass.
- ProviderBench LOCAL: **803/805 pass**, 2 explicit unsupported.
- Corrected capture proxy: capture-only exact; drop exact; restore preserves original key order; 2.1 MB request captured in full.
- Local transform benchmark: ~25.6 µs, 392 allocs, 23.3 KB; disabled gateway ~54.4 µs, applied gateway ~91.6 µs (shared noisy machine).

Critical blocker: generated-code verifier isolation is **BLOCKED** (`verifier_sandbox_audit.json`).
"""

R["03_ACTUAL_GPU_RUNTIME_IDENTITY.md"] = """# Actual GPU runtime identity

**NOT TESTED / NOT VERIFIED.** No GPU or serving process was authorized or contacted.

Expected profile: Qwen2.5-7B-Instruct-AWQ, vLLM 0.10.2, Hermes parser, OpenAI Chat, native, auto tool choice, template digest `cd8e9439...527f`, context 16384, temperature 0, seed 123, max_tokens 1024.

The runtime-identity gate remains mandatory. A matching YAML declaration is not evidence. The future run must record actual GPU, driver, CUDA, Python, vLLM version, model revision/weights, tokenizer, served template hash, parser flags, launch arguments and effective sampling settings.
"""

R["04_CAPTURE_AND_PROXY_VERIFICATION.md"] = """# Capture and proxy verification

The corrected proxy was re-exercised in the qualification worktree:

| Check | Result |
|---|---|
| capture-only exact bytes | PASS |
| drop only root eligible member | PASS |
| restore manifest object and key order | PASS (`additionalProperties`, `type`, `properties`) |
| 2.1 MB request retained in full | PASS |
| locked JSONL writes | present |
| live streaming latency measurement | NOT APPLICABLE (proxy buffers) |

No live upstream was used. The proxy is suitable only for the non-streaming primary causal arm, not for native streaming latency claims.
"""

R["05_HISTORICAL_CAUSAL_REPRODUCTION.md"] = """# Historical causal reproduction

**NOT RUN.** No GPU authorization. Phase 9 evidence remains the only live causal pilot: direct 1/16, LiteLLM 15/16, Baton c30 1/16, Phase 8 1/16, with raw upstream argument escaping differences.

The frozen historical 16-task manifest is hash-pinned in `historical_16_manifest.json`. The planned A/B/D/E/F/G execution would be a controlled replication, not an exact byte-identical historical reproduction unless the weight revision and template are verified.
"""

R["06_DIRECT_SCHEMA_INTERVENTION.md"] = """# Direct schema intervention

**NOT RUN.** Arm F is prepared with the corrected proxy in `drop_root_ap_false` mode. It must match MASI's eligible transformation, not merely remove any apparent `additionalProperties:false`. The corrected proxy checks root object eligibility but is not the Go validator; smoke captures must prove F and E effective model inputs are equivalent.

No direct-intervention success or causal claim is available.
"""

R["07_LITELLM_REVERSAL_EXPERIMENT.md"] = """# LiteLLM reversal experiment

**NOT RUN.** Arm G is prepared with `restore_root_ap_false` using the frozen manifest schema. The corrected proxy replaces the whole parameters object, preserving manifest order; it is not an append operation.

The exact historical LiteLLM 1.111.1 wheel/source was not installed in this phase. The reversal must verify rendered-prompt and token-ID identity, not only JSON semantic equality.
"""

R["08_MASI_ENABLED_DISABLED_COMPARISON.md"] = """# MASI enabled/disabled comparison

**NOT RUN.** No live task execution. Phase 10.6 local tests show the disabled path forwards original bytes and the enabled path removes only eligible root members with original-contract validation. Those are implementation facts, not agent-outcome evidence.
"""

R["09_RENDERED_PROMPT_AND_TOKEN_ANALYSIS.md"] = """# Rendered prompt and token analysis

**NOT RUN / NOT CAPTURED.** No serving backend was available. Historical Phase 9 first-turn counts (323 vs 308 tokens, three root members) are retained as prior evidence, not recaptured.

The GPU run must capture actual rendered prompts and token IDs where possible; otherwise reconstructed prompts must be labeled reconstructed. JSON object equality alone is insufficient because key order can affect template serialization.
"""

R["10_NEWLINE_AND_ESCAPE_CAUSAL_ANALYSIS.md"] = """# Newline and escape causal analysis

**NOT RUN.** The classifier and task manifests are prepared. Historical evidence indicates literal backslash-n generation in strict-schema direct/Baton arms and real newlines in LiteLLM, but the decisive direct intervention and reversal remain unexecuted.

No global escape repair is implemented. Intentional literal escapes must remain exact and are a separate verifier category.
"""

R["11_FRESH_AFFECTED_AGENT_RESULTS.md"] = """# Fresh affected agent results

**NOT RUN.** Partition C (60 fresh multiline tasks) is hash-pinned and unopened for live execution. The historical 16 tasks are diagnostic only and cannot support fresh generalization.
"""

R["12_GENERAL_WORKLOAD_REGRESSION.md"] = """# General workload regression

**NOT RUN.** The sealed 60-task general partition remains sealed. A 60-task sample cannot establish a 3 percentage-point non-inferiority margin; it is a regression screen only.
"""

R["13_INTENTIONAL_ESCAPE_PRESERVATION.md"] = """# Intentional escape preservation

**NOT RUN LIVE.** Local transformation tests preserve request bytes and model output; the model's escape behavior under the relaxed schema is unmeasured. Partition E (40 controls) is hash-pinned for the live run.
"""

R["14_ORIGINAL_CONTRACT_ENFORCEMENT.md"] = """# Original-contract enforcement

**LOCAL PASS; LIVE NOT RUN.** Phase 10.6 local tests reject extra top-level properties, deliver nothing for an invalid parallel batch, enforce nested ref siblings, and match the independent oracle for supported semantics. No live delivered-call replay exists, so no live enforcement claim is made.
"""

R["15_STREAMING_AND_PARALLEL_CALL_RESULTS.md"] = """# Streaming and parallel-call results

**LOCAL PASS; LIVE NOT RUN.** Existing tests cover fragmented valid calls, invalid extra properties, one-valid/one-invalid batches and race-tested concurrency. Live SSE, cancellation, slow clients and downstream execution remain untested.
"""

R["16_INFERENCE_RESOURCE_ACCOUNTING.md"] = """# Inference resource accounting

**NOT RUN.** No physical inference was made. Historical Phase 9 totals are retained as prior evidence only. The campaign must count failed trajectories, physical attempts, input/output tokens, tool calls and client retries; no savings are claimed now.
"""

R["17_COMPUTATIONAL_EFFICIENCY.md"] = """# Computational efficiency

**NOT TESTED.** No verified successes or live token/attempt accounting. Local gateway microbenchmarks measure transformation and validation overhead, not inference economics. Do not infer cost savings from them.
"""

R["18_GPU_PERFORMANCE_AND_RESOURCE_ACCOUNTING.md"] = """# GPU performance and resource accounting

**NO GPU USED.** Rental time 0 minutes; cost INR 0; no instance was created. GPU performance, VRAM, utilization, prefill/decode and active time are NOT TESTED.
"""

R["19_END_TO_END_AGENT_SPEED.md"] = """# End-to-end agent speed

**NOT TESTED.** No live task execution or timing. Gateway microbenchmarks are not end-to-end agent speed.
"""

R["20_CORRECTED_REGENERATION_EVALUATION.md"] = """# Corrected regeneration evaluation

**LOCAL PASS; LIVE VALUE NOT TESTED.** The corrected gateway patches `tool_choice`/parallel fields into the raw body, preserves unrelated bytes, and a test confirms the second request contains `"tool_choice":"required"`. Whether regeneration improves natural-task success or wastes more inference remains unmeasured and must stay separate from MASI.
"""

R["21_GATEWAY_PERFORMANCE_REGRESSION.md"] = """# Gateway performance regression

Local frozen-tag benchmark: transformation median ~25.6 µs / 392 allocs / 23.3 KB; disabled non-stream gateway ~54.4 µs / 446 allocs; MASI-applied non-stream ~91.6 µs / 853 allocs. The machine was shared and noisy; no material disabled-path regression was observed in this sample. Full p50/p95 throughput and RSS testing remains pending.
"""

R["22_MASI_ELIGIBILITY_AND_COVERAGE.md"] = """# MASI eligibility and coverage

Phase 10.6 frozen corpus evidence: 452 of 3,000 records eligible (was 454); 455 root `additionalProperties:false` candidates; 3 validation-incomplete; two lost schemas use `#/properties/...` refs and are now explicitly unsupported. This is local corpus coverage, not live task applicability.

The remaining records are not all compatibility failures: many do not contain the optimization target. Live workload activation frequency is NOT TESTED.
"""

R["23_FAILURE_ROOT_CAUSE_MATRIX.md"] = """# Failure root-cause matrix

Local preflight confirmed: validator semantics, definition scoping, backend-name binding, regeneration request propagation and SDK no-retry guidance. Local preflight blocked: generated-code sandbox. Live causal, agent, efficiency and competitive outcomes are NOT RUN.

No new failure class was attributed to MASI because MASI was not live-activated.
"""

R["24_LITELLM_COMPETITIVE_SCORECARD.md"] = """# LiteLLM competitive scorecard

**NOT TESTED.** No identical fresh tasks were run against LiteLLM and Baton. The historical Q2/Phase 9 direction is not a fresh competitive result. No superiority or non-inferiority claim is made.
"""

R["25_STATISTICAL_ANALYSIS.md"] = """# Statistical analysis

**NOT RUN.** No paired observations. The frozen hypotheses H1–H10 and planned exact McNemar/bootstrap methods are in `frozen_hypotheses.json`. The fresh and general samples are explicitly insufficient for a narrow non-inferiority claim without hundreds of paired tasks.
"""

R["26_PHASE11_CROSS_MODEL_RESEARCH_PLAN.md"] = """# Phase 11 cross-model research plan

No hosted spend is authorized. Future research should test the same schema manipulations across Qwen, Llama, DeepSeek, GPT Luna, Claude Haiku and Gemini Flash, with matched prompts, order-preserving schemas and independent oracles. Hosted results are model-plus-endpoint observations, not verified vLLM profiles. Do not create speculative profiles from this phase.
"""

R["27_ENGINEERING_BACKLOG.md"] = """# Engineering backlog

**P0 before any live generated-code task**

1. Sandbox the verifier: container/bwrap/firejail, empty environment, no network, bounded CPU/memory/pids, disposable workspace.
2. Verify the actual serving runtime identity.

**P1**

3. Run the corrected A/B/D/E/F/G causal campaign.
4. Capture rendered prompts/token IDs and enforce representation equality.
5. Complete fresh/escape/general paired blocks.
6. Measure physical attempts, tokens and per-success economics.

**P2**

7. Cross-model hosted research after separate authorization.
8. Regeneration usefulness ablation.
9. Reduce gateway allocations only if a controlled benchmark justifies it.
"""

R["28_PROFILE_PROMOTION_RECOMMENDATION.md"] = """# Profile promotion recommendation

**REMAIN DISABLED / EXPERIMENTAL OPT-IN AT MOST.** No live Phase 10.7 result exists. Phase 10.6 only establishes local correctness for the supported subset; it does not establish model intelligence, generalization, efficiency or competitive superiority.
"""

R["29_FINAL_QUALIFICATION_VERDICT.md"] = """# Final qualification verdict

**Causal verdict: BLOCKED / NOT RUN. Intelligence verdict: INCONCLUSIVE. Efficiency verdict: INCONCLUSIVE. Safety verdict: PASS WITH CONDITIONS locally, live BLOCKED. Profile: REMAIN DISABLED. Championship: DO NOT INITIATE.**

The candidate is locally frozen and reproducible; the corrected proxy and validator preflight pass. The live experiment is not authorized, and the generated-code verifier is not sandboxed, so executing it would violate the safety requirements. No GPU was rented and no hosted spend occurred.

Required next actions: authorize GPU, sandbox the verifier, verify actual runtime identity, run the 16-task bidirectional causal block, then fresh/escape/general blocks, preserve evidence and terminate the instance.

Evidence: `reports/phase10.7/evidence/`. Bundle hash is in `bundle_sha256.json` after bundle creation.
"""

R["README.md"] = """# Phase 10.7 live MASI qualification

Status: **local preflight complete; live campaign NOT RUN**. No GPU or hosted authorization. The generated-code verifier is a blocking sandbox issue.

See `02_LOCAL_PREFLIGHT_RESULTS.md`, `03_ACTUAL_GPU_RUNTIME_IDENTITY.md`, `04_CAPTURE_AND_PROXY_VERIFICATION.md`, `23_FAILURE_ROOT_CAUSE_MATRIX.md`, and `29_FINAL_QUALIFICATION_VERDICT.md`.
"""
for name, body in R.items():
    (out / name).write_text(body, encoding="utf-8", newline="\n")
print(len(R), "reports")
