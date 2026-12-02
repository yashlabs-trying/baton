from pathlib import Path

out = Path(r"C:\Users\yashs\baton-phase10-6\reports\phase10.6")
out.mkdir(parents=True, exist_ok=True)
reports = {}

reports["00_EXECUTIVE_VERDICT.md"] = """# Executive verdict

**Validator: PASS WITH EXPLICIT LIMITATIONS. MASI safety: PASS WITH CONDITIONS. Regeneration: CORRECTED — LIVE USEFULNESS UNVERIFIED. SDK retry: PARTIALLY MITIGATED. Qualification readiness: READY FOR CONTROLLED GPU QUALIFICATION. Profile: REMAIN DISABLED.**

Phase 10.5's P0 correctness defect is fixed for the supported dialect. `$ref` siblings are now applied for 2019-09/2020-12 and absent `$schema` (ignored for draft-07), and only document-root definitions enter the resolver. The supplied P0 cases now agree with the independent oracle: 2,000 generated cases / 4,400 instances, zero mismatches. The nested `$defs` collision is gone.

The MASI gate now rests on correct semantics rather than a root-only warning check. A nested-ref schema is transformed only when its original contract is actually enforced. Remote/non-root references, `$id` base changes and unsupported keywords produce warnings; MASI abstains, and unresolved references fail closed. On the real corpus, eligibility changed from 454 to 452 of 3,000 records; the two losses are `$ref` to `#/properties/...`, deliberately unsupported.

Runtime binding is stronger but not complete: the selected backend name must match the profile, and model ID/template are checked, but actual backend version, parser flag, served template bytes and weight revision remain operator assertions. The profile cannot auto-promote.

Native regeneration now clears stale `RawBody` and rebuilds from the modified IR; a two-attempt capture contains `"tool_choice":"required"` on the second request. Model-tool-call 502s now carry `X-Should-Retry: false`; openai-python 3.19.2 drops from 3 physical requests to 1 for that tested case. Other clients may not honor the header.

Local status: 730 passed, 0 failed, 6 benchmark-gated skips; race pass; ProviderBench 803/805 with 2 explicit unsupported; 1,000 transformation cases pass; 2,000 oracle cases pass; fuzz 966,265 schema + 1,284,875 MASI executions pass. No GPU, hosted API, Composio or paid resource was used.

**Proceed to Phase 10.7 only with the corrected proxy, an external runtime attestation and this frozen candidate. Do not claim broad MASI intelligence or LiteLLM superiority.**
"""

reports["01_REPOSITORY_AND_BASELINE_INTEGRITY.md"] = """# Repository and baseline integrity

Base candidate: `da4e28a` (Phase 10.5 import, byte-identical to the supplied ZIP across 1,404 files). New Phase 10.6 branch: `feature/phase10.6-correctness-and-waste-elimination`.

Production commits:

- `a8fb076` — schema reference/dialect correction.
- `a5f2e85` — MASI selected-backend binding.
- `58bdca9` — regeneration rebuild and retry guidance.
- `a81b6f5` — corrected capture proxy and audit probes.

No historical candidate or Phase 10.5 evidence was overwritten. Production diff from `da4e28a`: 3 files, +96/−9 lines. Test additions: 5 files, 176 lines. No dependency or module change.

The Phase 10.5 worktree remains the source of the audit fixtures and evidence; this worktree is an isolated development branch.
"""

reports["02_CONFIRMED_DEFECT_REPRODUCTIONS.md"] = """# Confirmed defect reproductions

| Defect | Before | After |
|---|---|---|
| Nested `$ref` + sibling `required` (2020-12) | Oracle `[valid, invalid]`; Baton `[valid, valid]` | Both `[valid, invalid]` |
| Nested `$ref` + sibling `type` | Oracle invalid; Baton accepted object | Both reject object |
| Nested `$ref` + sibling additionalProperties | Oracle rejected both; Baton accepted both | Both reject both |
| `$defs` same name in nested scope | Decisions inverted | Root definition used; oracle agreement |
| Remote/`#/properties` reference | Unwarned, could activate MASI | Warning; MASI abstains |
| Native regeneration | 2 identical bodies, intended correction absent | 2 different bodies, second has `tool_choice:required` |
| SDK 502 | 3 physical requests | 1 with `X-Should-Retry:false` on openai-python 3.19.2 |

The P0 root causes were code-visible: `validate()` returned immediately after resolving a `$ref`; the compiler wrote every `$defs` entry into one bare-name map; and MASI only checked root shape/warnings. Evidence: `defect_reproductions.jsonl`, `schema_oracle_results.json`, `native_regen_results.json`, `sdk_retry_results.json`.
"""

reports["03_SCHEMA_DIALECT_AND_REFERENCE_SEMANTICS.md"] = """# Schema dialect and reference semantics

Documented supported policy:

- absent `$schema`: internal 2020-12-like semantics; `$ref` siblings apply;
- 2019-09/2020-12: siblings apply;
- draft-07: siblings ignored, matching that dialect;
- all other declared dialects: explicit compile error.

References supported: local `#/$defs/name` and `#/definitions/name`, root definitions only, no pointer escapes. Nested definitions are annotations and cannot collide with root definitions. Remote references, anchors, `$id` base changes, nested pointers and recursive/dynamic refs are unsupported; they produce warnings and MASI abstains. Unresolved references fail closed with `schema_ref_unresolved`; cycles hit the existing depth guard.

This is an explicitly restricted validator, not full standards compliance. It is correct for the verified subset and refuses the rest.
"""

reports["04_VALIDATOR_ARCHITECTURE_AND_CORRECTIONS.md"] = """# Validator architecture and corrections

The smallest safe correction was chosen over a new dependency:

1. Detect the root dialect once per schema.
2. In `validate`, validate the `$ref` target and, unless draft-07, continue into sibling assertions instead of returning.
3. Register only root `$defs`/`definitions`; nested definitions are not globally addressable.
4. Reject unsupported `$schema` values at compile time.
5. Add warnings for unsupported reference forms and `$id`.
6. Narrow `resolve` to the supported root-definition pointers.

This preserves one native validator and one lifecycle. No external validator is in the production runtime. The trade-off is explicit rejection/abstention for references outside the subset, not silent acceptance.
"""

reports["05_REFERENCE_RESOLUTION_REGRESSION.md"] = """# Reference resolution regression

Fixtures R01–R20 are recorded in `evidence/reference_resolution_results.jsonl`. Covered and passing locally: root and nested local refs, sibling required/type/additionalProperties, draft-07 sibling-ignore, nested-definition collision, remote-ref abstention, unresolved-ref fail-closed, and multiple-tool request isolation.

Not independently executed in this phase: refs under arrays/unions/chained schemas, recursive refs, pointer escapes, `$id` and failover. Those are marked NOT TESTED or UNSUPPORTED rather than inferred. The 2,000-case oracle suite covers nested refs, sibling constraints, draft-07/2020 dialect behavior, basic arrays, unions and collisions.

No definition name is global across schema resources. Each tool's compiled contract lives in the request's own `ToolSet`.
"""

reports["06_INDEPENDENT_SCHEMA_ORACLE_RESULTS.md"] = """# Independent schema-oracle results

Oracle: Python `jsonschema` 4.26.0, using `Draft202012Validator` and `Draft7Validator` according to the declared schema.

Suite: 2,000 generated cases, 4,400 valid/invalid instances, deterministic generation. Result: **0 mismatches** for supported semantics (`schema_oracle_results.json`).

The suite covers 500 nested-ref cases, 500 definition-collision cases, 500 basic constraint/array/union cases, and 500 dialect cases. It is not a proof of full JSON Schema compliance; unsupported keywords remain warnings and are outside the oracle agreement claim.

The original Phase 10.5 P0 fixtures are separately preserved; their before/after outcomes are in `defect_reproductions.jsonl`.
"""

reports["07_MASI_COMPLETENESS_GATE.md"] = """# MASI completeness gate

The gate still requires: OpenAI Chat, native raw-body forwarding, model match, supported top-level fields, auto/absent tool choice, no strict true, function tools, object root, zero compile warnings, and root `additionalProperties:false`. The correction is semantic: nested refs are now enforced, and unsupported reference forms produce warnings.

New backend binding: the selected backend's `Name()` must equal the profile's `Runtime.Backend`; otherwise MASI abstains. This prevents a transform selected for one backend from being forwarded through a differently named backend.

Request-wide policy remains: if any tool is unsupported or unvalidated, the whole request abstains. No partial optimization.

Corpus effect: 452 of 3,000 records applied (was 454); 455 root candidates; 3 validation-incomplete (was 1). The two lost records use `$ref` to `#/properties/...`, now an explicit unsupported warning. This is an intentional compatibility trade-off.
"""

reports["08_ORIGINAL_CONTRACT_ENFORCEMENT.md"] = """# Original-contract enforcement

Local top-level tests still pass: extra properties under a relaxed generation schema are rejected before delivery; a parallel batch with one invalid member delivers nothing; the disabled path is unchanged. The nested-ref and collision cases now match the oracle, so the previous false acceptance/false rejection classes are closed for those fixtures.

The delivered arguments are the validated bytes; Baton does not delete extra fields or invent missing required fields. It also does not rewrite literal escapes. The remaining limitation is explicit: unsupported keywords/refs are not enforced by design and MASI abstains on them.

No live downstream executor claim is made. A rejected call is not evidence that an external tool did not execute; the gateway only knows what it delivered.
"""

reports["09_RUNTIME_IDENTITY_AND_ROUTE_BINDING.md"] = """# Runtime identity and route binding

Independently checked: model profile ID, pinned chat-template digest in the loaded model profile, OpenAI adapter/raw-body protocol, and selected backend name. New test: a mismatched backend name forwards original bytes and reports `abstained`.

Still operator assertions: actual backend version, actual tool-parser launch flag, actual served template bytes, model revision, weight hash and CUDA. `model_revision` is recorded but not matched. Route failover, provider swap and config reload during a request are NOT TESTED. No per-request network probe was added.

The profile therefore remains suitable only for controlled experimental deployment with an external runtime attestation, not automatic activation.
"""

reports["10_STREAMING_AND_PARALLEL_CALL_SAFETY.md"] = """# Streaming and parallel-call safety

The existing barrier is preserved: native tool starts/fragments are buffered; validation runs after the upstream stream completes; `commitStream` emits only a fully valid batch. Local tests pass for fragmented valid calls, invalid extra properties, one-valid/one-invalid parallel batches, and race-tested concurrent requests.

Test `TestPhase106MASIBackendMismatchAbstains` confirms an unmatched backend gets original bytes. No new buffering or lifecycle was added. Live SSE, client cancellation, slow clients and a downstream executor remain NOT TESTED.
"""

reports["11_NATIVE_REGENERATION_CORRECTION.md"] = """# Native regeneration correction

Root cause: `regenRequest` copied `RawBody` while changing `ToolChoice`/`ParallelToolCalls`; the backend fast path then forwarded the stale bytes.

Correction: on native regeneration, `RawBody` is cleared so the backend rebuilds from the modified IR. `TestPhase106RegenerationSendsEscalatedBody` verifies attempt 0 is the original body and attempt 1 differs and contains `"tool_choice":"required"`. Unrelated fields reachable through the IR are rebuilt by the normal serializer; unknown raw-only fields are intentionally not preserved by a semantic correction.

Attempt budgets and the existing prohibition on combining MASI with regeneration remain. Live usefulness (does the corrected attempt improve verified task success enough to justify the extra call?) is NOT TESTED and may still recommend disabling regeneration.
"""

reports["12_SDK_RETRY_AMPLIFICATION_MITIGATION.md"] = """# SDK retry amplification mitigation

Tested client: `openai-python 3.19.2`, `max_retries=2`, deterministic 502.

| Condition | Physical requests |
|---|---:|
| no header | 3 |
| `X-Should-Retry: false` | 1 |
| `X-Should-Retry: true` | 3 |

Baton now sets `X-Should-Retry: false` on model-tool-call errors while preserving the actionable 502 and `schema_invalid` body/headers. This is an SDK-recognized non-standard header, not a universal mechanism. Other clients were not tested. Genuine 429/500/503/network failures keep their existing retry behavior. No status-code abuse or request deduplication was introduced.

Demonstrated local saving: two fewer physical requests for this tested failure. No monetary or total-inference savings are claimed; error frequency is unmeasured.
"""

reports["13_ERROR_CONTRACT_AND_CLIENT_COMPATIBILITY.md"] = """# Error contract and client compatibility

The taxonomy separates invalid client requests, unsupported capabilities, model-generated invalid tool calls, transient upstream failures, protocol failures, internal failures, budget exhaustion, interrupted streams and ambiguous execution.

Only model-generated invalid tool calls gained the no-retry header. Upstream 5xx and 429 semantics are unchanged. Streams that have already committed bytes cannot change HTTP status; they use the protocol's SSE error path. Baton records only that it did not deliver a call, not that no external application executed one.

The full matrix is in `evidence/error_contract_matrix.json`. Other SDKs and generic clients are NOT TESTED.
"""

reports["14_REAL_WORLD_SCHEMA_CORPUS_RESULTS.md"] = """# Real-world schema corpus results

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
"""

reports["15_GEMINI_FUTURE_COMPATIBILITY_ANALYSIS.md"] = """# Gemini future compatibility analysis

No Gemini approximation was implemented. The local corpus run reproduces 382 rejected records in the 1,000-record audit subset. The Phase 10 unique-schema split (167 C, 52 B+C, 3 A, 94 other) was not independently recomputed; this phase's summary is record-level.

The corrected validator makes any future `additionalProperties` generation approximation safer only where the original contract is enforceable. It does not verify Gemini's hosted generation quality or `parametersJsonSchema` behavior. Safe recovery remains NOT TESTED. Keep compatibility work separate from MASI promotion.
"""

reports["16_CAPTURE_PROXY_CORRECTNESS.md"] = """# Capture proxy correctness

The corrected `tools/phase10_5/safe_capture_proxy.py` was independently exercised (`capture_proxy_results.json`):

- capture-only: exact request bytes, exact full capture;
- drop: only root false removal on an eligible object, compact reserialization;
- restore: replaces the whole parameters object from the manifest, preserving the original key order (`additionalProperties`, `type`, `properties`);
- large request: 2,100,061 bytes captured in full (2,800,084 base64 bytes), no 2 MB truncation;
- concurrent write lock is present.

Residual limitations: the proxy still buffers responses, so it is not a streaming-latency instrument; capture output has no explicit per-attempt task ID beyond the label/path unless the harness adds it; restore is only exact when the implementation matches the frozen manifest schema. GPU use is NOT AUTHORIZED.
"""

reports["17_SECURITY_AND_RESOURCE_BOUNDS.md"] = """# Security and resource bounds

No remote schema fetch exists; unsupported remote refs warn and fail closed. Definitions are per-request and root-scoped. The existing request body, tool count, tool-schema bytes, buffer bytes, call count and JSON depth limits remain. Validation depth is bounded at 128.

The P0 correctness issue could previously release arguments that a declared original schema would reject; that is closed for supported semantics and explicitly abstained for unsupported ones. Cross-tenant live isolation, SSRF, hostile schema CPU/memory and slow-client tests remain NOT TESTED in this local phase.

No secrets were added or printed.
"""

reports["18_FULL_LOCAL_REGRESSION.md"] = """# Full local regression

Environment: Go 1.24.7 linux/amd64, WSL, CGO enabled, real `modernc.org/sqlite`, `GOPROXY=off`, module cache reused. Windows Application Control blocks Go test binaries in `%TEMP%`; WSL is the workaround, not a dependency substitution.

Results:

- `go mod verify`: pass;
- `go build ./...`: pass;
- `go vet ./...`: pass;
- `go test ./...`: **730 pass, 0 fail, 6 benchmark-gated skips**;
- `go test -race ./...`: pass;
- ProviderBench LOCAL: 115 providers, 805 cases, 803 pass, 0 fail, 2 unsupported, 106 unique;
- historical conformance: pass.

No test was excluded or converted from fail to skip.
"""

reports["19_FUZZ_AND_METAMORPHIC_TESTING.md"] = """# Fuzz and metamorphic testing

- `FuzzPhase106Compile`: 21.04 s, 966,265 executions, 0 failures.
- `FuzzApply`: 21.13 s, 1,284,875 executions, 0 failures.

The transformation invariants remain: input immutable, abstention byte-identical, applied output strictly JSON, exact byte accounting, idempotence, literal escapes unchanged, and MASI decisions stable. The new compile fuzz checks that no accepted schema/instance pair panics. Large execution counts do not prove semantic correctness; the independent oracle suite carries that burden.
"""

reports["20_PERFORMANCE_REGRESSION.md"] = """# Performance regression

Local benchmark, noisy shared machine. Phase 10.6 medians (from the latest run): transformation ~39.4 µs / 392 allocs / 23.3 KB; disabled gateway ~114.8 µs / 446 allocs; applied gateway ~138.7 µs / 853 allocs. The frozen candidate's adjacent measurements were similar in range; the machine showed substantial run-to-run variance.

Corpus quiet re-run: compile p50 7.0 µs, p99 216 µs; Apply p50 8.5 µs, p99 210 µs. No new dependency, network call or extra inference. The disabled path has the same allocation profile as Phase 10 (no MASI object). No material regression is claimed or observed; a controlled paired benchmark is still desirable.
"""

reports["21_ARCHITECTURAL_COMPLEXITY.md"] = """# Architectural complexity

Added: 96 production lines / 9 removed, three production files, no new package for the fixes, no new dependency, no new transport, no new inference runtime. The validator remains one native implementation; the backend binding is one condition; the retry hint is one header; the regeneration fix is one assignment.

Removed complexity: no second validator, no schema scripting, no global escape repair, no request cache, no profile learning. The remaining complexity is the reference subset and the operator runtime assertion. Future work should reduce unsupported-reference ambiguity before adding features.
"""

reports["22_COMPUTATIONAL_WASTE_REDUCTION.md"] = """# Computational waste reduction

Before: a native regeneration attempt could consume a full model call without sending the intended correction. After: the corrective body is rebuilt and contains `tool_choice:required`; the test proves the wire change. This eliminates a demonstrated ineffective attempt, but the corrected mechanism's live usefulness is unverified.

Before: a deterministic model-tool 502 produced 3 physical requests in openai-python 3.19.2. After: 1, via `X-Should-Retry:false`. That is a 66.7% reduction for this tested case, not a general 66.7% inference saving. Error frequency and monetary impact remain unmeasured.
"""

reports["23_PHASE10_7_GPU_QUALIFICATION_PLAN.md"] = """# Phase 10.7 GPU qualification plan

**NOT AUTHORIZED / NOT RUN.** One appropriate NVIDIA GPU, 90-minute cap, corrected candidate `a81b6f5` plus this report branch. Use `tools/phase10_5/safe_capture_proxy.py` only.

Priority: (1) runtime identity and proxy smoke; (2) A/B/D/E/F/G on the historical 16; (3) D/E fresh multiline; (4) escape controls; (5) matched LiteLLM subset; (6) evidence and shutdown. Stop if any invalid original-contract call is delivered, any restored representation differs from the manifest, or runtime identity mismatches.

Full commands, arms and stop rules: `reports/phase10.5/GPU_CAMPAIGN_CHECKPOINT.md` (updated by this phase). Do not run the 772-task plan without throughput calibration.
"""

reports["24_FROZEN_CANDIDATE_AND_PROMOTION_GATES.md"] = """# Frozen candidate and promotion gates

Code candidate: `a81b6f5` (production fixes `a8fb076`, `a5f2e85`, `58bdca9`). Reports/evidence commit follows this file. MASI remains experimental and disabled by default.

Promotion gates still open: actual runtime identity attestation; corrected live causal experiment; fresh/general/escape task evidence; cross-model sensitivity; live streaming/resource/tenant tests; matched LiteLLM competition; a stable statistical margin. Do not auto-promote or claim generalized intelligence.
"""

reports["25_FINAL_VERDICT.md"] = """# Final verdict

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
31-40. +96/−9 production lines, no dependency change, disabled-path allocation parity, validation/transform overhead ~39 µs, runtime binding one branch; remaining blockers are live evidence and actual runtime attestation.
41-46. Capture-only preserves bytes; drop and restore self-tests pass (restore preserves manifest order and a 2.1 MB capture); GPU plan is prepared but not authorized; manifests are frozen; verifier correctness remains a live prerequisite.
47-50. Unresolved: fresh/general/escape behavior, cross-model sensitivity, live SDK coverage, actual runtime identity. MASI is safe enough for controlled live qualification after the external attestation; Baton is ready for Phase 10.7, not production.

Evidence: `reports/phase10.6/evidence/`. No GPU, hosted inference, Composio or paid resource was used.
"""

reports["README.md"] = """# Phase 10.6 correctness and waste elimination

Candidate: `a81b6f5` on `feature/phase10.6-correctness-and-waste-elimination`, based on frozen Phase 10 `da4e28a`.

This phase fixes the supported-schema validator, strengthens MASI's gate and backend binding, repairs native regeneration, adds SDK no-retry guidance, and independently verifies the corrected capture proxy. No GPU or hosted spend was authorized.

Start with `00_EXECUTIVE_VERDICT.md`, `04_VALIDATOR_ARCHITECTURE_AND_CORRECTIONS.md`, `07_MASI_COMPLETENESS_GATE.md`, `11_NATIVE_REGENERATION_CORRECTION.md`, `12_SDK_RETRY_AMPLIFICATION_MITIGATION.md`, `16_CAPTURE_PROXY_CORRECTNESS.md`, and `25_FINAL_VERDICT.md`.
"""

for name, body in reports.items():
    (out / name).write_text(body, encoding="utf-8", newline="\n")
print(len(reports), "reports")
