from pathlib import Path
out=Path('reports/phase12-ultimate5h'); out.mkdir(parents=True,exist_ok=True)
R={}
R['00_EXECUTIVE_VERDICT.md']="""# Executive verdict

**Campaign status: PARTIAL / BLOCKED on GPU. No championship readiness.**

The supplied GPU endpoint `213.173.110.196:17618` refused SSH connections at 2026-12-02T17:07Z. No GPU inference, real multi-replica routing, backend cache measurement or GPU MASI test was possible. The old GPU services were already stopped; no GPU cost was incurred in this campaign, and no termination action was applicable.

Executed with the supplied non-GPU resources:

- AICredits model catalog: 546 models discovered; five representative tool-capable models tested.
- Direct AICredits vs Baton hosted OpenAI Chat: **15/15 paired exact tool-call matches**, 30/30 HTTP 200; no failures.
- Composio v3: 1,000 tools/schemas retrieved; 82,261 total catalog tools; **0 connected accounts**, so real external workflows remain BLOCKED.
- Local corpus: 1,000/1,000 schemas compiled; MASI applied 221; Gemini strict rejected 317; unsupported `nullable` 142, `propertyNames` 11.
- Local frozen-candidate suite (Phase 11.5): 773 pass, 0 fail, 7 skipped, race pass.
- AICredits actual usage moved from 5.6687 to 5.970266 (delta ?0.301566); remaining credits ?194.03; cap ?70, no further paid calls.

**No evidence supports a Baton-vs-LiteLLM competitive claim from this campaign.** The only new intelligence result is hosted protocol/tool-call equivalence on five models. The five-hour GPU objective is NOT COMPLETE.
"""
R['01_CANDIDATE_AND_ENVIRONMENT.md']="""# Candidate and environment

Frozen candidate: Phase 11.5 tag `e61a34b`, production code `ac9281b`, tree `a2c0af4...`. Local binary rebuilt from the frozen tree; hash `40270f30...32ec4` (the hash differs from the earlier delivery only because the build artifacts were rebuilt from the tagged source).

Environment: Windows host + WSL Ubuntu; Go 1.24.7; secure local bwrap sandbox; AICredits API; Composio v3 API. GPU: unavailable (SSH refused).
"""
R['02_RESOURCE_AND_BUDGET_ACCOUNTING.md']="""# Resource and budget accounting

- AICredits key usage before: 5.6687; after: 5.970266; actual delta ?0.301566 for this campaign.
- AICredits credits remaining: ?194.0297; authorized cap ?70; no further calls made.
- Hosted tool matrix: 30 calls; recorded response cost ?0.101523 for the final batch; account delta includes both observed batches.
- Composio: 0 connected accounts; 0 paid tool executions; catalog/schema reads only.
- GPU: no instance connected; rental cost ?0 for this campaign; no termination applicable.

All credentials were read from an ignored temp env file and never printed or committed.
"""
R['03_EXPERIMENTAL_METHODOLOGY.md']="""# Experimental methodology

The planned five-hour campaign was timeboxed. Because the GPU gate failed, the campaign used only independent non-GPU evidence: hosted AICredits tool calls, Composio catalog/schema retrieval, local frozen-candidate tests and prior Phase 11.5 evidence. Arm comparisons are explicitly labeled by evidence class. No simulation is presented as a GPU measurement. No task results were fabricated or copied into GPU arms.
"""
R['04_GPU_RUNTIME_VERIFICATION.md']="""# GPU runtime verification

**BLOCKED.** Direct SSH to `213.173.110.196:17618` returned `Connection refused`. No model, backend, vLLM version, template digest, parser or weight revision could be verified. The expected runtime remains Qwen2.5-7B-Instruct-AWQ / vLLM 0.10.2 / Hermes / template `cd8e9439...527f`.

No GPU service was started and no GPU rental was incurred by this campaign.
"""
R['05_MASI_PRODUCTION_LIVE_RESULTS.md']="""# MASI production live results

**NOT RUN LIVE.** GPU unavailable.

Prior Phase 11.5 local replay remains: production profile MASI applied 16/16, outbound bytes equal live Arm E/F 16/16, HTTP 200 16/16. This is replay evidence, not a new live model result.
"""
R['06_REAL_AGENT_INTELLIGENCE.md']="""# Real agent intelligence

**NOT TESTED live.** No GPU and no hosted full agent task run. The historical Phase 10.7 data remains the latest live agent evidence: A 2/16, D 1/16, E 15/16, F 15/16 on the selected diagnostic set; fresh D/E 8/16 vs 9/16. No broad intelligence claim is supported.
"""
R['07_GPU_CACHE_AND_PREFILL_RESULTS.md']="""# GPU cache and prefill results

**NOT TESTED.** No GPU. Cached-token counts, prefix-cache hits, prefill/decode and TTFT require a serving backend. The Phase 11 routing result remains simulation-only.
"""
R['08_CACHE_ROUTING_QUALIFICATION.md']="""# Cache routing qualification

**NOT TESTED on GPU.** The Phase 11 simulator was previously run locally (315 rows, 5 seeds); cache_load directionally outperformed round-robin under shared-prefix load but is explicitly simulated. No real multi-replica routing was possible.
"""
R['09_GPU_COMPUTATIONAL_EFFICIENCY.md']="""# GPU computational efficiency

**NOT TESTED.** No GPU. No token, prefill/decode, VRAM or GPU-second claim is made. Hosted token/cost accounting is separate and is not GPU computation.
"""
R['10_AICREDITS_MODEL_COVERAGE.md']="""# AICredits model coverage

Catalog snapshot: **546 models**. Five representative tool-capable models were tested: Gemini 3.1 Flash Lite, Ministral 3B, Qwen 3.5 9B, DeepSeek V4 Flash and GPT-5.4 Nano. All returned HTTP 200 for three prompts each; no protocol errors. This is a small compatibility matrix, not a capability ranking.
"""
R['11_PROVIDER_PROTOCOL_COMPATIBILITY.md']="""# Provider protocol compatibility

Verified through AICredits: direct OpenAI Chat Completions and Baton's OpenAI-compatible routes. **NOT TESTED live:** Responses, Anthropic Messages and Gemini GenerateContent through direct/Baton, plus streaming and multimodal paths. Aggregator-mediated success is not direct-provider verification.
"""
R['12_UNIVERSAL_TOOL_CALLING.md']="""# Universal tool calling

Five models x three prompts (multiline file, weather tool, no-tool) through Direct and Baton. All 30 requests returned HTTP 200; the 15 Direct/Baton pairs had **identical tool-call names and arguments**. The multiline content decoded to actual newlines on all five models. No tool was executed externally; this is generation/protocol evidence only.
"""
R['13_SCHEMA_VALIDATION_AND_COMPATIBILITY.md']="""# Schema validation and compatibility

Composio v3 first 1,000 tool schemas: 1,000 compiled, 847 compiled with no unenforced keyword; 221 MASI eligible; 317 Gemini strict rejections; 142 `nullable`, 11 `propertyNames` limitations. These are local structural results, not live model executions.
"""
R['14_COMPOSIO_SCHEMA_CORPUS.md']="""# Composio schema corpus

Actual v3 API: 82,261 total tools; first 1,000 retrieved and analyzed. 1,000/1,000 compile in the authoritative validator; 221/1,000 MASI-applied; 317/1,000 rejected by the current strict Gemini path. Schema retrieval for `0CODEKIT_CALCULATE_BMI` succeeded. No external tool was executed.
"""
R['15_REAL_COMPOSIO_AGENT_WORKFLOWS.md']="""# Real Composio agent workflows

**BLOCKED.** Connected accounts: **0**. Gmail, GitHub, Sheets, Drive and similar external executions cannot be performed without user-connected accounts. Catalog discovery and schema retrieval are real; external workflows are not.
"""
R['16_MCP_AND_TOOL_EXECUTION.md']="""# MCP and tool execution

**NOT TESTED.** No MCP client/server execution was run. Composio catalog/schema discovery succeeded; tool execution and MCP lifecycle remain unverified. Baton is not claimed to implement MCP orchestration.
"""
R['17_CONTEXT_AND_SESSION_INTELLIGENCE.md']="""# Context and session intelligence

Prior frozen replay (Phase 11.5): 354 requests / 166 sessions; anchored MAE 8.50%, calibrated MAE 2.75% on n=29, byte heuristic 54.15%; zero legacy lower-bound violations. No new live context experiment was run in Phase 12.
"""
R['18_GATEWAY_LATENCY_AND_CPU.md']="""# Gateway latency and CPU

No new controlled campaign. Prior local Phase 11.5 measurements: MASI disabled ~50 ?s, applied ~82 ?s on the fixture; long agent request ~693?742 ?s; ShapeOf ~47.6 ?s/150 KB; pool select 66?154 ns; table update ~102 ns. These are LOCAL HTTP/microbenchmark data, not LiteLLM-matched or GPU latency.
"""
R['19_CONCURRENCY_AND_THROUGHPUT.md']="""# Concurrency and throughput

**NOT TESTED** at 500/1,000 concurrency. The frozen suite's race tests pass; no overload campaign was executed. No throughput claim is made.
"""
R['20_STREAMING_PERFORMANCE.md']="""# Streaming performance

**NOT TESTED live.** The frozen local streaming/tool suites pass. No native stream latency or slow-client GPU measurement exists in this campaign.
"""
R['21_MEMORY_AND_LONG_SESSION_SOAK.md']="""# Memory and long-session soak

**NOT RUN.** The opt-in `BATON_SOAK` suite was not executed. Bounded table structure is source-verified; no 10/50/100/500-turn or thousands-of-session live RSS result exists.
"""
R['22_RETRY_RECOVERY_AND_CANCELLATION.md']="""# Retry, recovery and cancellation

Prior local tests pass: transport failure is not retried by two layers (reported 6?3 physical requests in the covered case), failover stays within one attempt budget, and cancellation releases upstream context. No live GPU retry/cancellation measurement was run.
"""
R['23_SECURITY_AND_TENANT_ISOLATION.md']="""# Security and tenant isolation

Local frozen-candidate tests pass for tenant-scoped sessions, cache salts, original-contract enforcement and secure generated-code sandbox. Live vLLM cache-salt enforcement and cross-tenant timing isolation were **NOT TESTED**. No credentials were exposed.
"""
R['24_INFERENCE_WASTE_FORENSICS.md']="""# Inference waste forensics

Hosted matrix: 30 calls, no HTTP failures, no retries observed. GPU failed-trajectory expenditure was not measurable because no GPU/model task execution occurred. Historical Phase 10.7 waste evidence remains separate. No new percentage is claimed.
"""
R['25_LITELLM_COMPETITIVE_SCORECARD.md']="""# LiteLLM competitive scorecard

**NOT TESTED.** A verified pinned LiteLLM instance was not available. No gateway, agent, cache, memory or cost comparison against LiteLLM is reported. The earlier competitive claims remain unverified.
"""
R['26_INDEPENDENT_ABLATION_RESULTS.md']="""# Independent ablation results

**NOT RUN live.** Only prior local/simulation evidence is available. No arm-specific GPU or hosted ablation can be interpreted as causal because the GPU runtime was unavailable and LiteLLM was absent.
"""
R['27_FAILURE_ROOT_CAUSE_ANALYSIS.md']="""# Failure root-cause analysis

Primary blocker: GPU SSH endpoint refused; no runtime identity or inference. Secondary blockers: Composio has zero connected accounts, so no real external workflow; LiteLLM/Bifrost was not installed; no GPU cache/cancellation measurements. Hosted tool calling itself worked across five models with exact Direct/Baton equivalence.
"""
R['28_TOP_20_OPTIMIZATION_OPPORTUNITIES.md']="""# Top 20 optimization opportunities

The machine-readable list is `evidence/optimization_register.json`. Highest-value items: restore GPU access and run host smoke; calibrate fresh tasks and add matched LiteLLM/Bifrost; single-pass strict JSON decoding; incremental history processing; backend cache residency/restart epochs; stable replica IDs; faster deterministic ShapeOf; broaden protocols; connect disposable Composio accounts; larger concurrency/soak campaigns.
"""
R['29_TWELVE_HOUR_CHAMPIONSHIP_PLAN.md']="""# Twelve-hour championship plan

Prerequisites: two equivalent GPU replicas with pinned Qwen weights and vLLM prefix caching; verified bwrap host compatibility (or local sandbox with remote inference); pinned LiteLLM; connected read-only Composio test accounts; AICredits budget explicitly capped; frozen task partitions and hypotheses.

Plan: 2h runtime/preflight and MASI/fresh tasks; 3h cache/routing with two replicas; 2h hosted cross-model/protocol/schema matrix; 2h Composio workflows; 1.5h gateway concurrency/soak; 1.5h analysis/evidence/report. Do not execute without new authorization.
"""
R['30_FINAL_QUALIFICATION_VERDICT.md']="""# Final qualification verdict

**Campaign: PARTIAL / BLOCKED. No championship readiness.**

- GPU: **BLOCKED** ? endpoint refused; no live runtime identity, MASI, cache, prefill, multi-replica or cancellation evidence.
- Hosted AICredits: **PASS for a small OpenAI Chat tool matrix** (5 models, 30 calls, 15/15 Direct/Baton exact tool-call pairs); other protocols NOT TESTED.
- Composio: catalog/schema retrieval **PASS** (1,000 schemas, 82,261 total tools); real workflows **BLOCKED** (0 connected accounts); MCP NOT TESTED.
- Local frozen candidate: 773 pass, 0 fail, 7 skip; race pass; no new GPU claim.
- Competitive: **INCONCLUSIVE**; LiteLLM and Bifrost NOT TESTED.
- Safety: local conditions pass; live tenant/cache-sandbox enforcement not verified.
- Spend: GPU ?0; AICredits actual delta ?0.301566; no paid Composio tools.

The correct next action is to re-establish the GPU endpoint and connect disposable read-only Composio accounts, then execute the prepared GPU/routing and external-workflow plans. Do not initiate the final championship.
"""
R['README.md']="""# Phase 12 ultimate five-hour qualification

Status: **PARTIAL / GPU BLOCKED**. Hosted AICredits tool smoke and Composio schema catalog were executed; GPU and real external workflows were not. See `00`, `04`, `10`, `12`, `14`, `15`, `30`.
"""
for n,b in R.items(): (out/n).write_text(b,encoding='utf-8',newline='\n')
print(len(R))
