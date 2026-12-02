from pathlib import Path
out=Path('reports/phase12-ultimate5h'); out.mkdir(parents=True,exist_ok=True)
R={}
R['00_EXECUTIVE_VERDICT.md']="""# Executive verdict

**Causal: BIDIRECTIONAL CAUSAL MECHANISM CONFIRMED for the tested historical Qwen runtime. Intelligence: NARROW TASK-SPECIFIC IMPROVEMENT. Efficiency: strong historical, fresh inconclusive. Gateway: BATON ADVANTAGE in local HTTP measurements. Competitive: agent head-to-head INCONCLUSIVE. Profile: REMAIN DISABLED. Championship: DO NOT INITIATE.**

Live GPU historical 16: A 2/16, D 2/16, E 15/16, F 15/16. A/F and D/E each had 14 transformed wins, 1 loss, 1 tie-success. Production MASI activated 16/16 without a qualification workaround; E/F normalized inputs equal 16/16. Fresh 16: D 7/16, E 8/16 (E +2 wins, D +1, 6 ties-success, 7 ties-failure; not significant). Escape/general: 0/16 both.

Native prefix caching: 1,760/1,773 cached tokens on a repeated prompt; 2.33 s ? 0.82 s. Baton preserved 1,216 cached tokens on a repeated prefix. No multi-replica routing test.

Local head-to-head with a deterministic upstream: at 1 KiB, direct 0.89 ms p50, Baton 1.34 ms, LiteLLM 18.32 ms; at 1 MiB, 9.85 / 23.74 / 29.40 ms. At 500 concurrency: Baton 687 rps p95 111 ms vs LiteLLM 65 rps p95 6.86 s. Baton RSS ~18 MB vs LiteLLM ~587 MB. This is a local Python LiteLLM proxy, not a universal production comparison.

Hosted AICredits: 5 models, 15/15 exact Direct/Baton tool-call pairs; 24/24 hosted agent tasks across 3 models, Direct and Baton. Composio: 1,000 schemas, 82,261 tools, **0 connected accounts**; real external workflows BLOCKED. Actual hosted account delta ?1.4155; no paid Composio.

GPU: RTX A5000 24 GB, vLLM 0.10.2, Qwen2.5-7B-AWQ, template matched; measured 34.12 min, GPU memory stopped at 1 MiB. Provider billing is not exposed. **Pod termination is not confirmed ? user must terminate.**
"""
R['01_CANDIDATE_AND_ENVIRONMENT.md']="""# Candidate and environment

Phase 11.5 frozen candidate tag `e61a34b`, production code `ac9281b`, tree `a2c0af4...`. Qualification worktree `C:\\Users\\yashs\\baton-qual7-ultimate5h`, branch `qualification/phase12-ultimate-five-hour`.

Measured GPU: NVIDIA RTX A5000 24,564 MiB, 96 CPUs, 503 GiB RAM, driver 595.112.07. Python 3.12.3; vLLM 0.10.2; torch 2.8.0+cu128; transformers 4.56.2. A second RTX 2000 pod was supplied later but was not used for the reported measurements.
"""
R['02_RESOURCE_AND_BUDGET_ACCOUNTING.md']="""# Resource and budget accounting

- AICredits account usage before 5.6687, after 7.084197; actual delta **?1.415497**. Remaining credits **?192.9158**; authorized cap ?70; no further calls after this batch.
- Hosted evidence: 30 tool-matrix calls and 24 agent task-runs; all HTTP 200.
- Composio: 0 connected accounts; 0 paid tools; 1,000 schemas retrieved.
- GPU measured interval 12:08:46?12:42:53 UTC (**34.12 min**); GPU memory after stop 1 MiB. Provider cost is not exposed.
- **Termination is NOT confirmed** for either supplied pod; stop/terminate them in the provider dashboard.
"""
R['03_EXPERIMENTAL_METHODOLOGY.md']="""# Experimental methodology

GPU priority: runtime identity, historical A/D/E/F, fresh D/E, escape/general controls, then native prefix-cache probes. Generated code executed in the local WSL bwrap sandbox; inference was remote. Hosted tests used AICredits OpenAI Chat; Composio v3 was catalog/schema only. Local gateway benchmarks used a deterministic Go mock upstream. LiteLLM 1.111.1 was run as a one-worker local proxy. Evidence classes are labeled; simulations and prior Phase 11.5 data are not presented as new GPU measurements.
"""
R['04_GPU_RUNTIME_VERIFICATION.md']="""# GPU runtime verification

Verified: RTX A5000 24 GB; driver 595.112.07; Python 3.12.3; vLLM 0.10.2; torch 2.8.0+cu128; transformers 4.56.2; Qwen2.5-7B-Instruct-AWQ, AWQ 4-bit; template SHA-256 `cd8e9439...527f`; Hermes parser; max model length 16,384; prefix caching and prompt-token details enabled.

Weight revision was not pinned; this is a matched-runtime replication. Production MASI activated 16/16.
"""
R['05_MASI_PRODUCTION_LIVE_RESULTS.md']="""# MASI production live results

Production profile applied on **16/16** historical first-turn requests. A/D sent 3 root `additionalProperties:false` members; E/F sent 0. E/F normalized effective inputs equal **16/16**. Success: A 2/16, D 2/16, E 15/16, F 15/16. No qualification-only profile workaround was used.
"""
R['06_REAL_AGENT_INTELLIGENCE.md']="""# Real agent intelligence

Historical selected 16: A 2/16, D 2/16, E 15/16, F 15/16. A/F and D/E: 14 wins, 1 loss, 1 tie-success. This confirms the narrow schema-generation mechanism, not broad intelligence.

Fresh first 16: D 7/16 vs E 8/16; E +2 wins, D +1, 6 ties-success, 7 ties-failure. Difference +6.25 pp, not statistically meaningful. Escape 0/16 both; general 0/16 both. Hosted agent tasks: 24/24 across Gemini, Mistral and Qwen, Direct and Baton; exact success on four tasks each per model.
"""
R['07_GPU_CACHE_AND_PREFILL_RESULTS.md']="""# GPU cache and prefill results

Native vLLM prefix caching verified:

- repeated 1,773-token prefix: 2.334 s ? 0.819 s, **1,760 cached tokens**.
- direct repeated arm prefix: 1,220 prompt tokens, 1,216 cached.
- Baton MASI-on repeated prefix: 1,222 prompt tokens, 1,216 cached; Baton preserved the prefix with ~2 extra prompt tokens.

Single backend only; no multi-replica fleet routing.
"""
R['08_CACHE_ROUTING_QUALIFICATION.md']="""# Cache routing qualification

**NOT TESTED on a real fleet.** Only one backend was used. Baton cache-load routing remains supported by the Phase 11 simulation (315 rows, five seeds), not by this campaign. A single backend cannot validate replica placement; two-replica qualification is still required.
"""
R['09_GPU_COMPUTATIONAL_EFFICIENCY.md']="""# GPU computational efficiency

Historical: A 13,275 tokens / 2 = 6,637.5 tokens, 16.5 turns and 38.5 s per success; D 6,637.5 / 16.5 / 29.5; E 12,320 / 15 = 821.3 tokens, 2.13 turns, 3.73 s per success; F same tokens/turns, 3.45 s. This reflects eliminated failed trajectories on a selected partition.

Fresh: D 16,866 / 7 = 2,409 tokens, 10.88 s per success; E 18,139 / 8 = 2,267, 11.67 s. Inconclusive. Escape/general zero-success metrics undefined.
"""
R['10_AICREDITS_MODEL_COVERAGE.md']="""# AICredits model coverage

546 models in the catalog. Five tool-capable models tested (Gemini 3.1 Flash Lite, Ministral 3B, Qwen 3.5 9B, DeepSeek V4 Flash, GPT-5.4 Nano); **30/30 HTTP 200**, **15/15 Direct/Baton tool-call pairs exact**. Agent tasks: 4 tasks ? 3 models ? Direct/Baton = **24/24 successes**. This is a small compatibility sample, not a ranking.
"""
R['11_PROVIDER_PROTOCOL_COMPATIBILITY.md']="""# Provider protocol compatibility

Verified through AICredits: OpenAI Chat Completions. **NOT TESTED:** OpenAI Responses, Anthropic Messages, Gemini GenerateContent, live streaming and multimodal through both systems. Aggregator success is not direct-provider verification.
"""
R['12_UNIVERSAL_TOOL_CALLING.md']="""# Universal tool calling

Five models ? three prompts: all 30 HTTP 200; 15/15 Direct/Baton pairs identical in tool name and arguments. Multiline arguments decoded to actual newlines on all five. No external tool executed; generated source was verified locally for the hosted agent subset.
"""
R['13_SCHEMA_VALIDATION_AND_COMPATIBILITY.md']="""# Schema validation and compatibility

Composio v3 first 1,000 tools: **1,000 compile**; 847 with no unenforced keyword; MASI applied **221**; strict Gemini rejected **317**; `nullable` 142, `propertyNames` 11. Local structural result only.
"""
R['14_COMPOSIO_SCHEMA_CORPUS.md']="""# Composio schema corpus

Actual Composio v3 catalog: **82,261 total tools**; first 1,000 retrieved. 1,000/1,000 compile; MASI eligible 221; Gemini strict rejections 317. Schema retrieval for `0CODEKIT_CALCULATE_BMI` succeeded. No external execution.
"""
R['15_REAL_COMPOSIO_AGENT_WORKFLOWS.md']="""# Real Composio agent workflows

**BLOCKED.** **0 connected accounts.** Catalog and schema discovery are real; Gmail/GitHub/Sheets/Drive workflows cannot execute. No result is fabricated.
"""
R['16_MCP_AND_TOOL_EXECUTION.md']="""# MCP and tool execution

**NOT TESTED.** No MCP lifecycle or external tool execution. Composio catalog/schema discovery succeeded; execution and MCP compatibility remain unverified.
"""
R['17_CONTEXT_AND_SESSION_INTELLIGENCE.md']="""# Context and session intelligence

Prior frozen replay: 354 requests / 166 sessions; anchored MAE **8.50%**, calibrated **2.75%** (n=29); byte heuristic 54.15%; zero lower-bound violations. No new long-session context campaign in this window.
"""
R['18_GATEWAY_LATENCY_AND_CPU.md']="""# Gateway latency and CPU

Local deterministic upstream, sequential p50/p95:

| Payload | Direct | Baton | LiteLLM |
|---|---:|---:|---:|
| 1 KiB | 0.89/2.06 ms | 1.34/2.41 ms | 18.32/25.65 ms |
| 10 KiB | 1.06/2.22 | 1.90/3.28 | 17.03/22.59 |
| 100 KiB | 1.67/3.39 | 4.03/6.85 | 17.80/22.53 |
| 1 MiB | 9.85/13.14 | 23.74/27.88 | 29.40/43.10 |

RSS during test: Baton ~18.1 MB, LiteLLM ~587 MB, mock ~14.5 MB. LiteLLM is a local one-worker Python proxy, so this is not a universal production comparison.
"""
R['19_CONCURRENCY_AND_THROUGHPUT.md']="""# Concurrency and throughput

Local small-request concurrency:

| Load | Direct | Baton | LiteLLM |
|---|---:|---:|---:|
| 128 | 822 rps, p95 53 ms | 761 rps, p95 58 ms | 60.5 rps, p95 2.18 s |
| 500 | 728 rps, p95 68 ms | 687 rps, p95 111 ms | 64.7 rps, p95 6.86 s |

All requests succeeded. No 1,000-concurrency or long overload run.
"""
R['20_STREAMING_PERFORMANCE.md']="""# Streaming performance

Local mock SSE, 20 requests, 1 KiB input: TTFT p50 direct **1.04 ms**, Baton **1.38 ms**, LiteLLM **17.83 ms**. No native GPU streaming latency or slow-client test.
"""
R['21_MEMORY_AND_LONG_SESSION_SOAK.md']="""# Memory and long-session soak

**NOT RUN.** The opt-in soak was not executed. Local gateway RSS was measured only during the short benchmark. No 10/50/100/500-turn or thousands-of-session growth result is claimed.
"""
R['22_RETRY_RECOVERY_AND_CANCELLATION.md']="""# Retry, recovery and cancellation

Prior local tests pass: transport failure is not retried by two layers (reported 6?3 physical requests in the covered case), failover stays within one budget, cancellation releases upstream context. No live GPU retry/cancellation timing.
"""
R['23_SECURITY_AND_TENANT_ISOLATION.md']="""# Security and tenant isolation

Local tests pass for tenant-scoped sessions, cache salts, original-contract enforcement and secure generated-code sandbox. Live vLLM cache-salt enforcement and cross-tenant timing isolation **NOT TESTED**. Generated code did not run on the GPU host.
"""
R['24_INFERENCE_WASTE_FORENSICS.md']="""# Inference waste forensics

Historical A/D failed 14/16; E/F failed 1/16. Fresh D/E had 9/8 failures; two gateway errors per arm were model-invented undeclared tool names. Escape/general 16/16 failures both. Hosted tool/agent batches had zero HTTP failures. Exact failed-token percentage requires per-task usage-level attribution; not separately instrumented.
"""
R['25_LITELLM_COMPETITIVE_SCORECARD.md']="""# LiteLLM competitive scorecard

Local gateway: Baton 1.34 ms p50 at 1 KiB vs LiteLLM 18.32 ms; Baton 687 rps at 500 concurrency vs 64.7; Baton RSS ~18 MB vs ~587 MB. Direct upstream is 0.89 ms/728 rps. Baton has a clear local gateway advantage in this configuration.

Agent/task comparison against LiteLLM was **NOT RUN**. No claim of better agent intelligence, token economics or GPU efficiency than LiteLLM is made.
"""
R['26_INDEPENDENT_ABLATION_RESULTS.md']="""# Independent ablation results

A vs F and D vs E establish the MASI schema intervention on the historical partition; E/F establishes Baton reproduction. Gateway head-to-head establishes local Baton-vs-LiteLLM overhead. Multi-replica routing, regeneration, cancellation and agent LiteLLM ablations are NOT RUN.
"""
R['27_FAILURE_ROOT_CAUSE_ANALYSIS.md']="""# Failure root-cause analysis

Confirmed: strict-schema Qwen generation produced literal-backslash failures; direct transformation and production MASI both reached 15/16. Fresh failures were model/task-limited; escape/general floors prevented non-inferiority measurement. Gateway advantage is Python LiteLLM proxy overhead vs native Go Baton. Cache-routing and external tools remain unresolved because there was one backend and zero connected Composio accounts.
"""
R['28_TOP_20_OPTIMIZATION_OPPORTUNITIES.md']="""# Top 20 optimization opportunities

See `evidence/optimization_register.json`. Highest-value: real two-replica cache routing; LiteLLM agent head-to-head; calibrated fresh/escape tasks; stable replica IDs; cache invalidation/restart epochs; single-pass JSON; incremental history; larger hosted model matrix; connected read-only Composio accounts; 500+ concurrency and soak; live cache-salt enforcement; streaming/cancellation GPU probes.
"""
R['29_TWELVE_HOUR_CHAMPIONSHIP_PLAN.md']="""# Twelve-hour championship plan

Prerequisites: two identical GPU replicas with pinned weights and prefix caching; secure generated-code execution; pinned LiteLLM; connected read-only Composio test accounts; frozen tasks/hypotheses; explicit budget. Plan: 2 h runtime/MASI/fresh; 3 h two-replica cache/routing; 2 h hosted protocols/models; 2 h Composio; 1.5 h concurrency/soak; 1.5 h analysis. Do not initiate without new authorization.
"""
R['30_FINAL_QUALIFICATION_VERDICT.md']="""# Final qualification verdict

**Causal: BIDIRECTIONAL CAUSAL MECHANISM CONFIRMED for the tested historical Qwen runtime. Intelligence: NARROW TASK-SPECIFIC IMPROVEMENT. Efficiency: strong historical, fresh inconclusive. Gateway: BATON ADVANTAGE locally. Competitive agent: INCONCLUSIVE. Profile: REMAIN DISABLED. Championship: DO NOT INITIATE.**

Historical A 2/16, D 2/16, E 15/16, F 15/16. A/F and D/E each 14 wins/1 loss/1 tie-success. Production MASI applied 16/16; E/F effective inputs equal 16/16. Fresh D 7/16 vs E 8/16. Escape/general 0/16 both.

Native cache: 1,760/1,773 cached tokens on repeat; 2.33 ? 0.82 s. Hosted: 15/15 Direct/Baton tool-call pairs and 24/24 hosted agent tasks. Gateway local: Baton 1.34 ms p50/687 rps at 500 vs LiteLLM 18.32 ms/64.7 rps; RSS ~18 MB vs ~587 MB. Composio external workflows blocked (0 accounts).

GPU 34.12 min; services stopped; **pod termination not confirmed**. Hosted actual delta ?1.4155; no paid Composio. Missing: LiteLLM agent comparison, multi-replica routing, concurrency soak, live cache-salt, MCP/external tools. Not championship-ready.
"""
R['README.md']="""# Phase 12 five-hour qualification

Measured GPU historical/fresh/cache, local LiteLLM gateway head-to-head, hosted model tool/agent subset and Composio schema catalog. No external Composio workflows or multi-replica routing. See `00`, `05`, `07`, `18`, `19`, `25`, `30`.
"""
for n,b in R.items(): (out/n).write_text(b,encoding='utf-8',newline='\n')
print(len(R))
