from pathlib import Path

out = Path("reports/phase12-ultimate5h")
out.mkdir(parents=True, exist_ok=True)
R = {}

R["00_EXECUTIVE_VERDICT.md"] = """# Executive verdict

**Causal: BIDIRECTIONAL CAUSAL MECHANISM CONFIRMED for the historical Qwen runtime. Intelligence: NARROW TASK-SPECIFIC IMPROVEMENT. Efficiency: strong historical, fresh inconclusive. Safety: PASS WITH CONDITIONS. Competitive: INCONCLUSIVE. Profile: REMAIN DISABLED. Championship: DO NOT INITIATE.**

Live GPU results on the frozen 16 historical tasks:

| Arm | Success | Tokens | Turns | Wall |
|---|---:|---:|---:|---:|
| A direct original | 2/16 | 13,275 | 33 | 77.0 s |
| D Baton MASI off | 2/16 | 13,275 | 33 | 59.0 s |
| E Baton MASI on | 15/16 | 12,320 | 32 | 56.0 s |
| F direct transformed | 15/16 | 12,320 | 32 | 51.8 s |

A vs F: F wins 14, A wins 1, one tie-success; +81.25 pp. D vs E: E wins 14, D wins 1, one tie-success; +81.25 pp. E and F both 15/16; normalized first-turn inputs equal 16/16. Production MASI now applies without the old backend_model workaround (16/16 applied). Fresh 16: D 7/16, E 8/16 (E +2 wins, D +1 win, 6 both-success, 7 both-failure; not significant). Escape and general subsets: 0/16 both arms.

Actual cache: with vLLM prefix caching, a repeated 1,773-token prompt used 1,760 cached tokens and dropped from 2.33 s to 0.82 s. Baton preserved a repeated prefix (1,216 cached tokens) while adding 2 prompt tokens; direct had 1,220 prompt tokens. No multi-replica routing test was possible.

The GPU host was a 24 GB RTX A5000. Generated code ran in the local WSL bwrap sandbox; inference crossed an SSH tunnel. No LiteLLM or Bifrost comparator was available. No hosted spend beyond the AICredits tool matrix (actual account delta ₹0.301566). The GPU pod is still billing unless the user terminates it.
"""

R["01_CANDIDATE_AND_ENVIRONMENT.md"] = """# Candidate and environment

Frozen candidate: Phase 11.5 tag `e61a34b`, production code `ac9281b`, tree `a2c0af4...`. Qualification branch `qualification/phase12-ultimate-five-hour`; worktree `C:\\Users\\yashs\\baton-qual7-ultimate5h`.

Local: Windows + WSL Ubuntu, Go 1.24.7; GPU inference through SSH tunnel; generated-code execution in local bwrap. GPU: RTX A5000 24,564 MiB, 96 CPUs, 503 GiB RAM, driver 595.112.07.
"""

R["02_RESOURCE_AND_BUDGET_ACCOUNTING.md"] = """# Resource and budget accounting

- AICredits usage before 5.6687, after 5.970266; actual delta **₹0.301566**. Remaining credits **₹194.03**; cap ₹70.
- Hosted matrix: 30 calls, no HTTP failures; final batch recorded cost ₹0.101523.
- Composio: 0 connected accounts, 0 paid tool executions; 1,000 schemas and 82,261 total catalog tools discovered.
- GPU: RTX A5000; observed from 12:08:46 to 12:42:53 UTC (**34.12 min**); service GPU memory after stop 1 MiB. Provider billing is not exposed; cost is not asserted.
- **Pod termination is NOT confirmed.** Services are stopped; the user must terminate the RunPod instance to stop billing.
"""

R["03_EXPERIMENTAL_METHODOLOGY.md"] = """# Experimental methodology

The campaign prioritized the reachable GPU: runtime verification, historical MASI, fresh tasks, escape/general controls and native prefix-cache probes. The local WSL sandbox was used because the GPU container did not permit a secure generated-code sandbox; the same sandbox policy applied to every arm. Hosted AICredits and Composio catalog work ran afterward. No paid competitor or multi-replica experiment was fabricated.
"""

R["04_GPU_RUNTIME_VERIFICATION.md"] = """# GPU runtime verification

Verified: RTX A5000 24 GB, driver 595.112.07, Python 3.12.3, vLLM **0.10.2**, torch **2.8.0+cu128**, transformers **4.56.2**, Qwen2.5-7B-Instruct-AWQ AWQ 4-bit, tokenizer template SHA-256 `cd8e9439...527f`, Hermes parser, max model length 16,384, prefix caching and prompt-token details enabled.

Weight revision was not pinned; this is a **matched-runtime replication**, not a byte-identical historical reproduction. Production MASI activated 16/16 without a profile workaround.
"""

R["05_MASI_PRODUCTION_LIVE_RESULTS.md"] = """# MASI production live results

Production profile applied to **16/16** first-turn historical requests. A/D sent 3 root `additionalProperties:false` members; E/F sent 0. E/F normalized effective inputs were equal on **16/16**. Direct transformed was 15/16, Baton MASI on 15/16; MASI disabled was 2/16; direct original was 2/16.

No profile copy or empty backend_model workaround was used.
"""

R["06_REAL_AGENT_INTELLIGENCE.md"] = """# Real agent intelligence

Historical selected diagnostic partition: A 2/16, D 2/16, E 15/16, F 15/16. This confirms the narrow Qwen schema-generation effect and Baton's production reproduction of it. It does **not** establish broad intelligence: the historical tasks were selected for the failure mechanism.

Fresh partition (first 16): D 7/16 (43.75%), E 8/16 (50%); E +2 wins, D +1 win, 6 ties-success, 7 ties-failure; difference +6.25 pp, not statistically meaningful. Escape and general subsets were 0/16 both; floor-limited.
"""

R["07_GPU_CACHE_AND_PREFILL_RESULTS.md"] = """# GPU cache and prefill results

Native vLLM prefix caching was verified with `--enable-prefix-caching --enable-prompt-tokens-details`.

- Repeated 1,773-token prefix: first request 2.334 s, second 0.819 s, **1,760 cached tokens**.
- Direct repeated arm prefix: 1,220 prompt tokens, 1,216 cached on second.
- Baton MASI-on repeated prefix: 1,222 prompt tokens, 1,216 cached on second; Baton preserved the reusable prefix, with ~2 extra prompt tokens.

These are single-backend measurements; no multi-replica fleet routing was available.
"""

R["08_CACHE_ROUTING_QUALIFICATION.md"] = """# Cache routing qualification

**NOT TESTED on a real multi-replica fleet.** Only one GPU/backend was available. Baton's cache-load routing remains supported by the Phase 11 simulation, not by this campaign. A single backend cannot validate replica placement.
"""

R["09_GPU_COMPUTATIONAL_EFFICIENCY.md"] = """# GPU computational efficiency

Historical MASI enabled: 12,320 tokens / 15 successes = 821 tokens per verified success; 32 turns / 15 = 2.13 turns per success; 56.0 s / 15 = 3.73 s per success. MASI disabled: 13,275 / 2 = 6,637.5 tokens; 33 / 2 = 16.5 turns; 59.0 / 2 = 29.5 s per success. Direct original: 13,275 / 2, 16.5 turns, 48.5 s per success. These reflect elimination of failed trajectories on a selected partition, not a general GPU compute claim.

Fresh: D 16,866 / 7 = 2,409 tokens and 10.88 s per success; E 18,139 / 8 = 2,267 tokens and 11.67 s. Inconclusive. Escape/general have zero successes, so per-success metrics are undefined.
"""

R["10_AICREDITS_MODEL_COVERAGE.md"] = """# AICredits model coverage

Catalog snapshot: **546 models**. Five representative tool-capable models tested: Gemini 3.1 Flash Lite, Ministral 3B, Qwen 3.5 9B, DeepSeek V4 Flash and GPT-5.4 Nano. Each received three prompts through Direct and Baton: **30/30 HTTP 200**, and **15/15 Direct/Baton pairs had identical tool names and arguments**. This is a compatibility matrix, not a capability ranking.
"""

R["11_PROVIDER_PROTOCOL_COMPATIBILITY.md"] = """# Provider protocol compatibility

Verified: AICredits OpenAI Chat Completions through Direct and Baton. **NOT TESTED:** OpenAI Responses, Anthropic Messages, Gemini GenerateContent, live streaming and multimodal paths through both systems. Aggregator-mediated success does not establish direct-provider integration.
"""

R["12_UNIVERSAL_TOOL_CALLING.md"] = """# Universal tool calling

Five models x three prompts: multiline file creation, weather selection, and no-tool text. All 30 requests returned HTTP 200; 15/15 direct/Baton tool-call pairs matched exactly. All multiline outputs decoded to actual newline characters. No tool was executed externally; this measures generation/protocol behavior, not task execution.
"""

R["13_SCHEMA_VALIDATION_AND_COMPATIBILITY.md"] = """# Schema validation and compatibility

Composio v3 first 1,000 tools: **1,000 compiled**, 847 with no unenforced keyword; MASI applied **221**; Gemini strict rejected **317**; unsupported keywords included `nullable` (142) and `propertyNames` (11). Local structural result only.
"""

R["14_COMPOSIO_SCHEMA_CORPUS.md"] = """# Composio schema corpus

Actual v3 catalog: **82,261 total tools**; first 1,000 retrieved. 1,000/1,000 compile; 221 MASI eligible; 317 Gemini strict rejections. Schema retrieval for `0CODEKIT_CALCULATE_BMI` succeeded. No external tool was executed.
"""

R["15_REAL_COMPOSIO_AGENT_WORKFLOWS.md"] = """# Real Composio agent workflows

**BLOCKED.** The supplied key has **0 connected accounts**. Catalog discovery and schema retrieval are real; Gmail/GitHub/Sheets/Drive or other external workflows cannot execute without user-connected accounts. No fabricated external result is reported.
"""

R["16_MCP_AND_TOOL_EXECUTION.md"] = """# MCP and tool execution

**NOT TESTED.** No MCP lifecycle or external tool execution was run. Composio catalog/schema discovery succeeded; real execution and MCP compatibility remain unverified. Baton is not claimed to implement MCP orchestration.
"""

R["17_CONTEXT_AND_SESSION_INTELLIGENCE.md"] = """# Context and session intelligence

Prior frozen replay (Phase 11.5): 354 requests / 166 sessions; anchored MAE **8.50%**, calibrated MAE **2.75%** (n=29), byte-heuristic 54.15%; zero legacy lower-bound violations. No new long-session context campaign was run in this GPU window.
"""

R["18_GATEWAY_LATENCY_AND_CPU.md"] = """# Gateway latency and CPU

No new matched LiteLLM campaign. Prior local frozen-candidate data: MASI disabled ~50 µs, applied ~82 µs on the fixture; long agent request ~693–742 µs; ShapeOf ~47.6 µs/150 KB; pool select 66–154 ns; table update ~102 ns. These are local measurements, not GPU latency or a competitor comparison.
"""

R["19_CONCURRENCY_AND_THROUGHPUT.md"] = """# Concurrency and throughput

**NOT TESTED** at 500/1,000 concurrency. The local race suite passes; no overload/goodput campaign was run. No throughput advantage is claimed.
"""

R["20_STREAMING_PERFORMANCE.md"] = """# Streaming performance

**NOT TESTED live.** The frozen local streaming/tool suites pass. No native streaming latency, slow-client or GPU cancellation measurement was performed.
"""

R["21_MEMORY_AND_LONG_SESSION_SOAK.md"] = """# Memory and long-session soak

**NOT RUN.** The opt-in `BATON_SOAK` suite was not executed. Bounded affinity/session structures are source-verified; no 10/50/100/500-turn or thousands-of-session RSS result is claimed.
"""

R["22_RETRY_RECOVERY_AND_CANCELLATION.md"] = """# Retry, recovery and cancellation

Local tests pass: transport failure is not retried by two layers (reported 6→3 physical requests in the covered case), failover stays within one budget, and cancellation releases the upstream context. No live GPU retry/cancellation timing was measured.
"""

R["23_SECURITY_AND_TENANT_ISOLATION.md"] = """# Security and tenant isolation

Local tests pass for tenant-scoped sessions, cache salts, original-contract enforcement and secure generated-code sandbox. Live vLLM cache-salt enforcement and cross-tenant timing isolation were **NOT TESTED**. No credentials were exposed to generated code.
"""

R["24_INFERENCE_WASTE_FORENSICS.md"] = """# Inference waste forensics

Historical failed trajectories dominate A/D expenditure: 14/16 failures for both; E/F had one failure each. Fresh D/E each had two gateway rejections from model-invented undeclared tool names; these were not delivered. Escape/general both failed 16/16. Exact failed-token percentage is not separately instrumented; token totals are reported whole.
"""

R["25_LITELLM_COMPETITIVE_SCORECARD.md"] = """# LiteLLM competitive scorecard

**NOT TESTED.** No verified pinned LiteLLM proxy was available; B/G, gateway comparison, cache comparison and competitive cost/success claims are BLOCKED. No Baton-vs-LiteLLM advantage is asserted.
"""

R["26_INDEPENDENT_ABLATION_RESULTS.md"] = """# Independent ablation results

Partial: A vs F and D vs E establish the schema intervention on the historical partition; E vs F establishes Baton's reproduction of the direct transformation. B/G reversal, cache-routing fleet ablation, regeneration and LiteLLM ablation are NOT RUN. Fresh D/E is a small paired subset, not a general ablation.
"""

R["27_FAILURE_ROOT_CAUSE_ANALYSIS.md"] = """# Failure root-cause analysis

Confirmed: A/D strict-schema generation produced literal-backslash syntax failures; a direct schema removal and production MASI both yielded 15/16. E/F effective inputs matched. Fresh failures were dominated by invented undeclared tools and task/model limitations; escape/general were floor-limited. Cache-routing and LiteLLM remain unresolved because the experiment was single-backend and LiteLLM was unavailable.
"""

R["28_TOP_20_OPTIMIZATION_OPPORTUNITIES.md"] = """# Top 20 optimization opportunities

The machine-readable list is `evidence/optimization_register.json`. Highest-value: two-replica cache routing; calibrated fresh tasks; LiteLLM/Bifrost matched runs; single-pass strict JSON; incremental history processing; cache-residency/restart epochs; stable replica IDs; faster deterministic fingerprint; provider-protocol breadth; connected Composio accounts; 500-concurrency and soak; live cache-salt enforcement.
"""

R["29_TWELVE_HOUR_CHAMPIONSHIP_PLAN.md"] = """# Twelve-hour championship plan

Prerequisites: two equivalent GPU replicas with pinned Qwen weights and prefix caching; verified secure code execution; pinned LiteLLM; connected read-only Composio test accounts; frozen hypotheses and budgets.

Plan: 2 h runtime/MASI/fresh; 3 h two-replica cache/routing; 2 h hosted cross-model/protocol/schema; 2 h Composio workflows; 1.5 h gateway concurrency/soak; 1.5 h analysis. Do not execute without new authorization. The final holdout must remain sealed.
"""

R["30_FINAL_QUALIFICATION_VERDICT.md"] = """# Final qualification verdict

**Causal: BIDIRECTIONAL CAUSAL MECHANISM CONFIRMED for the tested Qwen/vLLM historical runtime. Intelligence: NARROW TASK-SPECIFIC IMPROVEMENT. Efficiency: clear historical gain, fresh inconclusive. Safety: PASS WITH CONDITIONS. Competitive: INCONCLUSIVE. Profile: REMAIN DISABLED. Championship: DO NOT INITIATE.**

Live historical: A 2/16, D 2/16, E 15/16, F 15/16. A/F and D/E each +81.25 pp on paired tasks; E/F normalized inputs equal 16/16 and outcomes both 15/16. Production MASI applied 16/16 without a workaround. Fresh first 16: D 7/16 vs E 8/16; not significant. Escape/general 0/16 both.

Native prefix caching: 1,760/1,773 cached tokens on a repeated prompt; 2.33 s → 0.82 s. Baton preserved 1,216 cached tokens on a repeated prefix. Real multi-replica routing was NOT TESTED. Hosted Direct/Baton tool calls: 15/15 exact pairs across five models. Composio: 1,000 schemas, 0 connected accounts; external workflows BLOCKED.

GPU observed 34.12 min; service memory stopped at 1 MiB; **pod termination not confirmed**. AICredits actual delta ₹0.301566; no paid Composio. GPU provider cost is not available. No LiteLLM/Bifrost comparison, concurrency, soak or live cache-salt enforcement was completed. The candidate is not ready for the championship.
"""

R["README.md"] = """# Phase 12 five-hour qualification

Real GPU historical and fresh runs completed; hosted tool matrix and Composio catalog executed. GPU 34.12 min; no LiteLLM, multi-replica, concurrency/soak or external Composio workflows. See `00`, `05`, `06`, `07`, `10`, `14`, `25`, `30`.
"""
for name, body in R.items():
    (out / name).write_text(body, encoding="utf-8", newline="\n")
print(len(R))
