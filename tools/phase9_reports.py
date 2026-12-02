import os
R="reports/phase9"; os.makedirs(R,exist_ok=True)
F={
"00_EXECUTIVE_VERDICT.md":"""# Executive verdict

**Phase 8.5: PASS WITH CONDITIONS. Phase 9 causal: INCONCLUSIVE / GPU-BLOCKED.**
Additional spend ?0.0105; no GPU; no Composio paid tools.

Confirmed:
- Phase 8 Responses outbound works live on AICredits for text, streaming and a tool call.
- Gemini strict rejection prevents silent schema weakening; union case rejected before upstream.
- **Frozen Phase 8 allowlist is not wired on the OpenAI Chat path** (`gateway.go` still called strict decoder). A one-line qual4 build fixed it; allowed `foo` then passed Baton, denied `bar` still 400.
- OpenAI SDK retried a Baton model-tool-call 502 **3 times** with max_retries=2; metadata does not stop SDK retry amplification.
- Q2 causal gap remains unresolved; no GPU.

Verdict: fix the two Phase 8 defects before any industrial claim. GPU campaign is prepared but not run.
""",
"01_REPOSITORY_AND_EXPERIMENTAL_INTEGRITY.md":"""# Repository and experimental integrity

- Phase 8 frozen: `bc8728e` / source `a9b2bc7`; worktree `C:/Users/yashs\baton-phase8`.
- Qual4 worktree `C:/Users/yashs\baton-qual4`, branch `qualification/phase8-9-causal`, based on `bc8728e`.
- Frozen production `c30a255` and prior artifacts untouched.
- Qual4 has one deliberate diagnostic source fix: `gateway.go` uses `DecodeOpenAIChatRequestAllow`; this is identified as a Phase 8 defect and was used only to validate the design, not to redefine the frozen candidate.
- Spend controller reused; ledger `evidence/spending_ledger.jsonl`; actual ?0.0105.
- Secrets only in temp env; no secret in reports.
""",
"02_PHASE85_LIVE_REGRESSION.md":"""# Phase 8.5 live regression

| Area | Result |
|---|---|
| Responses outbound text | direct 200, Baton 200 |
| Responses outbound tool | Baton emitted 1 tool call; direct response emitted 0 in this sample |
| Responses streaming | Baton 200, 3 events |
| Gemini union schema | Baton 502 `unsupported_capability`, explicit `additionalProperties` reason, before upstream |
| Gemini simple schema | Baton 200 text |
| Extension allowlist | frozen Phase8 **FAIL** (not wired); qual4 fix allowed `foo` (200), denied `bar` 400 |
| Tool-error SDK retry | 3 upstream hits with max_retries=2 |

No claim of direct OpenAI provider verification; AICredits is aggregator-mediated.
""",
"03_RESPONSES_OUTBOUND_LIVE_VALIDATION.md":"""# Responses outbound live validation

Baton route `p9/responses` (provider `openai_responses`) to AICredits:
- text: 200, content `OK.`, usage input 7/output 2.
- tool: 200, one tool call, finish `tool_calls`, usage 41/15.
- streaming: 200, content `OK.`, 3 events, usage 5/2.

Unit test verifies outbound URL `/responses`, `input`, `tools`, `max_output_tokens`, `text.format`, SSE event decoding. Limitations: stateless only; no server-managed continuation, stored responses, cancel, or provider-specific reasoning mapping. Live direct Responses tool call was not emitted by the same model in this run; do not use that as a Baton advantage.
""",
"04_GEMINI_SCHEMA_POLICY_RESEARCH.md":"""# Gemini schema policy research

Strict policy: rejects `oneOf`, `anyOf`, `allOf`, `not`, `$ref`, `$defs`, `definitions`, `additionalProperties`, pattern/dependent/conditional keywords; preserves simple schemas and removes `$schema` only. Audit: 618/1,000 accepted, 382 rejected (261 additionalProperties, 120 anyOf, 1 $ref).

This prevents silent weakening but costs 38.2% coverage. Equivalent translation for arbitrary unions/`additionalProperties` is not established. Future policy C (opt-in approximation + Baton validation against original schema) is the only plausible coverage recovery, but it may weaken model guidance and must be live-evaluated. Do not implement now.
""",
"05_PROVIDER_EXTENSION_VALIDATION.md":"""# Provider extension validation

Frozen Phase 8 defect: config allowlist existed but `gateway.go` called `DecodeOpenAIChatRequest`; request with `foo` returned 400. Qual4 one-line fix (`DecodeOpenAIChatRequestAllow`) made allowed `foo` pass Baton; denied `bar` remained 400. AICredits upstream ignored `foo` in a simple no-tool request, returning 200.

Security policy: allowlist is deployment-only, names validated, sensitive/routing names rejected. Allowed fields are ignored for IR but remain in RawBody for same-protocol forwarding; cross-protocol dropping must be documented. This is a **P0 Phase 10 fix**.
""",
"06_TOOL_ERROR_AND_SDK_RETRY_BEHAVIOR.md":"""# Tool error and SDK retry behavior

Local mock returned a parallel call with `get_time` missing `city`. Baton returned 502 `schema_invalid` with tool id/name/path, executed=false and corrective-inference headers.

OpenAI Python SDK with `max_retries=2` made **3 upstream attempts** (mock hits = 3). Therefore Baton's internal non-retryable metadata does not stop SDK retry amplification. Recommendation: return a client-actionable 4xx (e.g., 422) for model-tool-call validation, or use an error class the SDK does not retry. This is a P0 reliability fix.
""",
"07_HISTORICAL_Q2_RECONCILIATION.md":"""# Historical Q2 reconciliation

Frozen Q2: direct 52/160, LiteLLM 82/160, Baton native 52/160, direct raw 52/160, Baton raw 78/160, repair 78/160. Pairings verified from source JSONL:
- Baton native vs direct: 52 both, 0/0.
- LiteLLM vs Baton: 49 both, 33 LiteLLM-only, 3 Baton-only.
- Baton raw vs native: 52 both, 26 raw-only.
- Repair vs no-repair: 78 both, 0/0.

36 discordant LiteLLM/Baton tasks; 26 differ first by assistant-argument escaping; 24 are double?normal (Baton 0/24, LiteLLM 23/24). Q2 raw reliability: 4 gateway errors. Unresolved.
""",
"08_EXPERIMENTAL_HYPOTHESES.md":"""# Frozen hypotheses

H1 native equivalence if effective inputs match; H2 LiteLLM advantage is upstream-request difference; H3 history representation affects outcomes; H4 controlled representation reproduces discordance; H5 residual gateway effect after equivalence; H6 recovery improves natural success; H7 failed-trajectory spend preventable; H8 context pressure differences; H9 Phase 8 preserves correctness.

Primary metrics: verified success, first-divergence stage, tokens/calls per success, upstream/prompt/token hashes. Acceptance/rejection/inconclusive rules are frozen in `evidence/frozen_hypotheses.json` before GPU.
""",
"09_UPSTREAM_REQUEST_FORENSICS.md":"""# Upstream request forensics

Available evidence: Q2 transcripts (parsed messages/tool calls), LiteLLM 1.111.1 direct/proxy probes, exact request-equivalence capture, Phase 8 Responses payloads and qual4 outbound bodies. Q2 lacks raw upstream bytes.

Known: LiteLLM differs from direct only by omitting `content:null` in the captured request; prompt rendering null vs missing is byte-identical. Q2 argument escaping differs at model output. No raw Q2 request/response capture exists; causal proof requires GPU capture.
""",
"10_RENDERED_PROMPT_AND_TOKEN_ANALYSIS.md":"""# Rendered prompt and token analysis

Pinned Qwen template:
- object history SHA `8cff269b...`, 964 B;
- encoded history SHA `17ede018...`, 973 B;
- null content == missing content SHA `181e9aba...`, 928 B.

Encoded vs object changes prompt bytes; null vs missing does not. No tokenizer token-ID capture exists for Q2; token-ID equality is unverified. Do not label reconstructed prompts as actual backend prompts.
""",
"11_TOOL_HISTORY_REPRESENTATION.md":"""# Tool history representation

Q2 80-task ablation: object 11/80 (13.75%), encoded 25/80 (31.25%), +17.5 pp. Baton raw 38/80 vs encoded direct 25/80 (+16.25 pp). Prompt parity for the residual was not proven. Phase 8 exposes profile `history_tool_arguments: object|encoded`, default object, experimental.

No global promotion. GPU must test model/template/task stability and whether residual survives matched upstream bytes.
""",
"12_ESCAPING_CAUSAL_ANALYSIS.md":"""# Escaping causal analysis

24 tasks double-escaped in Baton native and normal in LiteLLM: Baton 0/24, LiteLLM 23/24. LiteLLM 1.111.1 direct and proxy preserved a fixed double-escaped response; no client normalization. Null vs missing prompt identical. Therefore the source is upstream generation or an uncaptured path, not proven LiteLLM normalization. Confidence: **UNRESOLVED**. Do not add global escaping replacement.
""",
"13_GENERATION_PARAMETER_ANALYSIS.md":"""# Generation parameter analysis

Q2 settings: temperature 0, seed 123, max_tokens 1024, tool_choice auto. Captured LiteLLM/direct requests matched except content:null. Round 2 GPT-6 Luna: LiteLLM rejected temp=0, direct/Baton accepted; LiteLLM-specific policy. No evidence that generation parameters explain Q2; GPU capture needed to verify effective backend settings.
""",
"14_RESPONSE_PARSER_REPLAY.md":"""# Response parser replay

Q2 persisted parsed tool calls, not raw model text. Parser replay at envelope level is **NOT POSSIBLE** from frozen Q2 evidence. Existing conformance/protocol fixtures can replay known shapes but cannot resolve Q2. Need GPU raw response capture. No parser defect was demonstrated in Phase 8/local suites.
""",
"15_HISTORICAL_REPRODUCTION_RESULTS.md":"""# Historical reproduction results

**NOT EXECUTED (GPU unauthorized).** Historical settings identified: vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ, LiteLLM 1.111.1, temperature 0, seed 123, 160 tasks. Exact checkpoint revision and backend flags are in Q2 GPU evidence, not revalidated. No fresh reproduction claim.
""",
"16_CONTROLLED_ABLATION_RESULTS.md":"""# Controlled ablation results

**NOT EXECUTED.** Designed: history representation (object/encoded/native), escaping control, generation-setting single-variable, parser replay, recovery, Phase 8 effects. Partitions and manifests prepared; GPU pending. Local prompt hashes show object?encoded and null=missing, but not behavioral outcomes.
""",
"17_FRESH_HOLDOUT_RESULTS.md":"""# Fresh holdout results

**NOT EXECUTED.** Sealed partition created from Q3 manifest (`evidence/sealed_holdout_manifest.json`, 60 tasks) and must not be tuned on. No holdout opened.
""",
"18_RECOVERY_EFFECTIVENESS.md":"""# Recovery effectiveness

Q2 repair 78/78, 0 fixes/0 regressions. Live Round 2 corrective Haiku attempt still produced invalid call (0/1 recovered). Structured error metadata is present, but SDK retries 502 (3 attempts), increasing work. Recommendation: 4xx/typed error, bounded harness retry, never invent arguments. Keep recovery opt-in; consider removing inert repair if GPU confirms no benefit.
""",
"19_INFERENCE_WASTE_TAXONOMY.md":"""# Inference waste taxonomy

Q2 failed tasks: 43?67% of tokens by arm. Largest categories: import/execution failure and invalid JSON; both model/verifier-driven. Gateway-controllable: invalid tool calls (rejected), retry amplification, duplicate schema tokens, avoidable full re-encode. Not gateway-controllable: wrong code/reasoning. Do not count all failed tokens as avoidable.
""",
"20_COMPUTATIONAL_EFFICIENCY.md":"""# Computational efficiency

No new agent efficiency claim. Phase 8 local gateway: 161 ?s no-tools / 226 allocs; 215?235 ?s tools / 405 allocs; binary +0.22%; modules unchanged. Live Round 1 agent parity: 18/20, tokens/success within 2%. SDK retry amplification is a new efficiency risk: 502 caused 3 attempts with max_retries=2.
""",
"21_GPU_RESOURCE_ACCOUNTING.md":"""# GPU resource accounting

**No GPU used.** Plan requires one ?16 GB NVIDIA GPU, vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ, 90-minute maximum. Expected rental cost must be confirmed by provider; budget should be capped before activation. Record wall time, GPU active time, prefill/decode, VRAM, tokens and cache separately. Stopping processes does not stop billing; manual termination required.
""",
"22_GENUINE_CONTEXT_PRESSURE.md":"""# Genuine context pressure

**NOT EXECUTED.** Historical Q1 context tasks used ~323 tokens, not real pressure. Prepared 25/50/75/90% ladder with tokenizer-measured counts and reserved output; requires GPU/backend tokenizer. No claims.
""",
"23_TOOL_SCHEMA_AND_CONTEXT_EFFICIENCY.md":"""# Tool schema and context efficiency

Reused 2,782 unique Composio schemas; p50 449 B, p95 3.4 KB, max 127.8 KB. No schema-selection mechanism added: removing tools can break correctness and no independent recall verifier was run. Strict Gemini rejects 382/1,000; coverage recovery needs opt-in approximation with enforcement and live evaluation.
""",
"24_END_TO_END_AGENT_PERFORMANCE.md":"""# End-to-end agent performance

No Phase 9 agent run. Round 1 clean agent parity 18/20 per arm; 3.39 Baton/direct vs 3.33 LiteLLM calls/success; 1,866 vs 1,860/1,827 tokens/success. Hosted latency is provider-dominated. Do not extrapolate gateway 25? advantage to agent speed.
""",
"25_COMPETITIVE_SCORECARD.md":"""# Competitive scorecard

| Dimension | Verdict |
|---|---|
| Responses outbound | Baton now implemented/experimental; live basic pass |
| Gemini schema safety | Baton advantage (explicit reject vs silent drop) but coverage trade-off |
| Unknown fields | LiteLLM advantage; Phase8 allowlist broken, qual4 fix works |
| Tool errors | Baton actionable, but SDK retries 502 |
| Agent success | Parity (Round 1); Q2 causal unresolved |
| Gateway efficiency | Baton advantage |
| MCP | external; Baton no native |
| Reliability | Conditional: allowlist/wiring and retry status defects |
| Industrial readiness | NOT READY |
""",
"26_ROOT_CAUSE_CONFIDENCE_MATRIX.md":"""# Root cause confidence

| Issue | Cause | Confidence |
|---|---|---|
| Phase8 allowlist ignored | gateway.go strict decoder not allow variant | CONFIRMED |
| SDK retries 502 | SDK 5xx retry policy overrides body metadata | CONFIRMED |
| Gemini union loss | unsupported keyword strict reject; no silent loss | CONFIRMED |
| Q2 escaping advantage | model generation/parser, no capture | UNRESOLVED |
| LiteLLM Luna 400 | LiteLLM temperature/reasoning rule | CONFIRMED |
| Invalid Haiku call | model omitted city; Baton correct rejection | CONFIRMED |
| Recovery inert | no natural defect | CONFIRMED on Q2 |
""",
"27_ARCHITECTURAL_OPPORTUNITIES.md":"""# Architectural opportunities

Smallest high-value fixes: (1) wire allowlist into all ingress paths; (2) use 4xx/typed error for model tool-call validation to stop SDK retries; (3) expose Responses outbound capability/live matrix; (4) policy choice for Gemini approximation with original-schema enforcement; (5) keep MCP/tool execution external; (6) optional schema cache. No new runtime dependency or MCP platform.
""",
"28_PHASE10_IMPLEMENTATION_BACKLOG.md":"""# Phase 10 backlog

P0:
- B8-01 wire `DecodeOpenAIChatRequestAllow` in `internal/gateway/gateway.go` (currently `DecodeOpenAIChatRequest`); tests for allowed/denied/duplicate.
- B8-02 return 4xx (e.g., 422) for model-generated tool validation with structured details; re-test OpenAI SDK retries (target 1 physical attempt).
- B8-03 expose allowlist behavior across Anthropic/Responses ingress or reject config where unsupported.

P1:
- B8-04 Gemini strict policy product decision; optional approximation with original-schema enforcement.
- B8-05 Responses outbound breadth/live matrix; server-managed state explicitly unsupported.
- B8-06 usage cost propagation from AICredits.
- B8-07 schema cache/selection research; context/GPU confirmation.

P2: MCP stays external; recovery simplification if inert.
""",
"29_INDUSTRIAL_READINESS_BLOCKERS.md":"""# Industrial readiness blockers

P0: allowlist wiring defect; SDK retry amplification on 502; Responses not broadly live-verified; Gemini rejects 38% schemas; no GPU causal proof.
P1: no real Composio external execution; no native MCP (by design, but enterprise may require); provider auth differences; model display/routing clarity; cost accounting.
P2: context/session scale; schema selection; recovery value.
""",
"30_FINAL_QUALIFICATION_VERDICT.md":"""# Final qualification verdict

**Phase 8.5: PASS WITH CONDITIONS. Phase 9: INCONCLUSIVE / GPU-BLOCKED.**
Spend ?0.0105; total ?5.67; no GPU; no paid Composio.

40 answers:
1-2. Responses outbound works live for text/stream/tool on AICredits; no direct-provider claim.
3. Gemini strict policy prevents silent weakening; 38.2% coverage loss.
4. Allowlist design works only after qual4 fix; frozen Phase8 did not wire it.
5. OpenAI SDK retried 502 three times at max_retries=2.
6-7. Q2 discrepancy not reproduced; no GPU. Earliest known divergence: assistant argument escaping; source unresolved.
8-11. Q2 upstream/prompt/token-ID identity not established; null vs missing prompt identical; generation runtime settings not captured.
12-16. History representation is the strongest candidate; model-specific; escaping source unresolved; parser contribution not testable from Q2.
17-18. No single mechanism reproduced; no residual Baton claim.
19-20. Phase8 did not improve agent outcomes; recovery still no natural benefit.
21. Structured error metadata exists but SDK still retries; 4xx needed.
22-25. Failed tasks dominate tokens; gateway can prevent invalid calls/retry amplification; not reasoning.
26-29. Agent parity; gateway efficiency preserved; GPU unmeasured.
30-34. Schema reduction not tested; context not tested; strongest mechanisms are protocol correctness/retry safety, not intelligence.
35. Phase10: fix allowlist wiring and error status, finalize Gemini policy, validate Responses, then GPU.
36. Avoid native MCP/tool runtime and speculative context machinery.
37. Complexity increase small; two defects are wiring/status, not architecture.
38. Confirmed: Responses basic live, Gemini strict, allowlist wiring defect, SDK retry, Q2 correlation.
39. Unresolved: Q2 cause, history generalization, context, GPU, Composio execution.
40. **Not ready for Phase 10 engineering as a frozen candidate**; ready after P0 wiring/error fixes, or proceed with them explicitly in Phase10.

Artifacts: `reports/phase9/`, `evidence/`.
"""
}
for n,b in F.items(): open(os.path.join(R,n),"w",encoding="utf-8").write(b)
print("wrote",len(F))

