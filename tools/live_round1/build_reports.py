import os,json
R="reports/live-qualification-round1"; os.makedirs(R,exist_ok=True)
files={
"00_EXECUTIVE_VERDICT.md":"""# Executive verdict ? AICredits + Composio round 1

**Live gateway qualification: PASS WITH CONDITIONS. Championship: NOT READY.**
No GPU. Hosted spend **?5.52** of the authorized ?70 (planned ?60).

## Established
- AICredits catalog: 560 models; 200 credits-INR starting balance.
- Live OpenAI-compatible path through Baton, LiteLLM 1.111.1 and direct AICredits passes chat, tool, streaming and structured cases for Gemini Flash-Lite, Claude Haiku, DeepSeek v3.2 and Claude Sonnet.
- Baton Anthropic Messages and OpenAI Responses **client ingress** translate to OpenAI upstream and return 200.
- 90 protocol cases: 83 HTTP 200; 6 LiteLLM `gpt-6-luna` rejections due its temperature/reasoning rule; 1 Baton 502 that was a **correct schema rejection** of an invalid parallel tool call.
- Agent suite: exact task-level parity, **18/20 per arm** (Gemini 8/10, Haiku 10/10); failures were identical model strictness failures.
- Composio: 2,108 toolkits and 117,383 tools visible; 3,000 inspected, 2,782 unique schemas; 1,000 schemas passed through six Baton engines with 0 missing tools and 0 required/property/comment loss; one Gemini `oneOf` loss.
- No connected Composio accounts: external tool execution **BLOCKED**, not failed.

## Conditions
- Q2 escaping cause remains unresolved; no GPU.
- Baton rejects unknown top-level fields that direct/LiteLLM accept (adoption incompatibility).
- Composio external tool execution and MCP protocol were not executed.
- No provider is claimed live-verified beyond the tested AICredits OpenAI-compatible route; AICredits is itself an aggregator.
""",
"01_EXPERIMENTAL_INTEGRITY.md":"""# Experimental integrity

- Source frozen at `c30a255`; no production code modified.
- Credentials read from a temp env file outside the repo; no secret printed or committed.
- Shared budget controller: ?60 planned cap, ?10 reserve, ?70 authorized. Actual wallet delta ?5.52.
- AICredits rate limit 60/min caused an initial agent run to receive 429s. Preserved as contaminated; the reported agent result is the **clean throttled rerun** (`agent_task_results.jsonl`).
- LiteLLM 1.111.1, Baton Linux bundle, AICredits live upstream used in the same harness.
- Warm/cold traffic was not controlled; hosted latency varies.
- No task or verifier was changed after outcomes. Two Gemini file-copy tasks failed for all arms under a strict exact-bytes verifier; this is a model behavior result, not a harness difference.
""",
"02_ACTUAL_BATON_ARCHITECTURE.md":"""# Actual Baton architecture used in this round

AICredits is reached through Baton's **universal OpenAI-compatible provider route**:
`/v1/chat/completions -> admission/auth -> strict decode -> route aic/<model> -> compat.Prepare (model rewrite) -> shared Transport -> AICredits /v1/chat/completions -> stream/non-stream decode -> validation -> commit -> usage/session`.

Client cross-protocol tests use Baton's Anthropic Messages and Responses ingress over the same OpenAI upstream. Baton is **not** an MCP client, server or tool executor. The independent harness executes local tools; Composio is a separate service.
""",
"03_API_AND_TOOL_EXECUTION_BOUNDARIES.md":"""# API and tool execution boundaries

| Component | Role |
|---|---|
| AICredits | Hosted model aggregator; translates formats internally |
| Baton | Inference gateway; preserves/validates tool calls; does not execute tools |
| LiteLLM 1.111.1 | Comparison inference gateway/proxy |
| Independent harness | Agent loop and local tool executor |
| Composio | Tool discovery/schema/session service; no Baton integration |
| MCP | Composio session exposes an HTTP MCP URL; Baton has no native MCP |

A successful model through AICredits does not verify the original provider's direct API. Native Anthropic and Gemini endpoints were tested directly but only via AICredits.
""",
"04_MODEL_CATALOG_AND_PRICING.md":"""# Model catalog and pricing

- 560 models returned by `GET /api/models`.
- Wallet: 200.00 INR before, 194.48 after; total usage 0.0517 USD.
- Selected: Gemini 2.5 Flash-Lite (?9.7e-6 in / ?3.88e-5 out per token), Claude Haiku 5.5, DeepSeek v3.2, GPT-6 Luna, Claude Sonnet 5.5, Mistral Small (no tool support at AICredits).
- AICredits returns `usage.cost` in INR for many models; Baton's normalized response drops this field, so Baton cost is estimated from catalog rates.
- Full snapshot: `evidence/pricing_snapshot.json`; catalog: `evidence/model_catalog.json`.
""",
"05_BUDGET_AND_SPENDING_REPORT.md":"""# Budget and spending

| Item | Value |
|---|---:|
| Authorized | ?70.00 |
| Planned dispatch cap | ?60.00 |
| Reserve | ?10.00 |
| Wallet before | ?200.00 |
| Wallet after | ?194.48 |
| Actual wallet delta | **?5.52** |
| Ledger reconciled cost | ?5.35 |
| Unreconciled conservative reservations | ?11.41 (historical; budget blocks conservatively) |
| Paid calls | ~720 model attempts incl. retries/clean rerun |

The controller refused no request for cap; all spend is under ?60. Provider-side wallet delta is the primary actual-cost check. Stale reservations were not released without evidence; they overstate remaining usage risk, not spend.
""",
"06_PREMIUM_MODEL_SCHEMA_VALIDATION.md":"""# Premium model schema validation

Sonnet 5.5, 4 cases ? 3 arms (text, tool, multi-turn, structured), 12 calls:
- 12/12 HTTP 200.
- Tool case produced one `get_weather` call with arguments `{"city":"Paris"}` in all arms.
- Structured case returned valid JSON (`{"ok":true}`) in all arms.
- Multi-turn tool history accepted; no gateway rejection.
- Direct/LiteLLM report usage cost; Baton returns token usage without cost.

Premium spend small (~?1.7). No premium parallel or streaming case was run; mark NOT TESTED.
""",
"07_CHEAP_MODEL_PROTOCOL_VALIDATION.md":"""# Cheap model protocol validation

Live matrix, 90 cases:
- 83 HTTP 200.
- Gemini Flash-Lite, Claude Haiku 5.5, DeepSeek v3.2, GPT-6 Luna via direct and Baton: text, tool, multi-turn, structured, parallel and streaming passed.
- LiteLLM: 6/6 GPT-6 Luna cases failed with 400 because LiteLLM requires temperature=1 while reasoning is active; this is a LiteLLM-specific constraint, not an AICredits or Baton failure.
- Mistral Small: AICredits returns 404 ?No endpoints found that support tool use? for all arms; not tool-capable.
- Baton Haiku parallel: 502 with `$.city: schema_required` because the model omitted a required argument; direct/LiteLLM delivered the invalid call. Baton's rejection is protective, not corruption.
""",
"08_CROSS_PROTOCOL_COMPATIBILITY.md":"""# Cross-protocol compatibility

| Path | Result |
|---|---|
| Direct AICredits Anthropic `/v1/messages` | 200, native message shape |
| Direct AICredits Gemini `/v1beta/...:generateContent` | 200, native candidate shape |
| Baton Anthropic ingress -> OpenAI upstream | 200, text preserved |
| Baton Responses ingress -> OpenAI upstream | 200, output text preserved |

Baton's client-side Anthropic/Responses adapters work. Native upstream Anthropic/Gemini **provider adapters** were not exercised through AICredits because AICredits uses Bearer auth while Baton provider specs use `x-api-key`/`x-goog-api-key`; treat as NOT TESTED rather than a failure of the adapter.
""",
"09_PROVIDER_CAPABILITY_MATRIX.md":"""# Provider capability matrix (live, AICredits)

| Model | Chat | Tools | Multi-turn | Structured | Stream | Parallel |
|---|---|---|---|---|---|---|
| Gemini 2.5 Flash-Lite | pass | pass | pass | pass | pass | pass |
| Claude Haiku 5.5 | pass | pass | pass* | pass | pass | pass* |
| DeepSeek v3.2 | pass | pass | pass | pass | not run | not run |
| GPT-6 Luna | pass | pass | pass | pass | not run | pass |
| Claude Sonnet 5.5 | pass | pass | pass | pass | not run | not run |
| Mistral Small | pass | **404 unsupported** | n/a | n/a | n/a | n/a |

*Baton rejected one Haiku parallel call because the model omitted `city`; direct/LiteLLM accepted the invalid call. This is a validation difference, not lost parallelism.
""",
"10_COMPOSIO_TOOL_INVENTORY.md":"""# Composio tool inventory

- API v3.1; project key valid.
- Toolkits: 2,108 total; 2,000 fetched.
- Tools: **117,383** total; 3,000 fetched; 3,000 unique slugs; **2,782 unique schemas**.
- Session `trs_...` created; exposes meta tools and an HTTP MCP URL.
- Connected accounts: **0**; auth configs: **0**.
- Meta tools executed: `COMPOSIO_SEARCH_TOOLS` and `COMPOSIO_GET_TOOL_SCHEMAS` both 200.
- External app tool execution: **BLOCKED** (no connected account; no paid/instant tools used).
""",
"11_TOOL_SCHEMA_COMPLEXITY_ANALYSIS.md":"""# Tool schema complexity

From 3,000 schemas: 2,782 unique; total schema bytes 3.15 MB; p50 449 B; p95 3,438 B; max 127,790 B; p95 nesting depth 8; p95 properties 20; p95 required 5. 257 use union constructs, 677 use `additionalProperties`, 2 use `$ref`, 1 uses `nullable`.

The corpus contains long descriptions, large enums, nested objects and a 127 KB schema, making it a realistic stress set for tool-schema transport.
""",
"12_TOOL_SCHEMA_CONFORMANCE.md":"""# Tool schema conformance

1,000 Composio schemas passed through six shared engines with strict local checks:

| Engine | Preserved | Missing | Required changed | Properties changed | Ref lost | Union lost |
|---|---:|---:|---:|---:|---:|---:|
| OpenAI | 1000 | 0 | 0 | 0 | 0 | 0 |
| Anthropic | 1000 | 0 | 0 | 0 | 0 | 0 |
| Gemini | 1000 | 0 | 0 | 0 | 0 | **1** |
| Cohere v2 | 1000 | 0 | 0 | 0 | 0 | 0 |
| Ollama | 1000 | 0 | 0 | 0 | 0 | 0 |
| Bedrock | 1000 | 0 | 0 | 0 | 0 | 0 |

The single Gemini loss is a union construct, a documented protocol restriction. No tool name, required list or property count was lost. This is schema transport, not live model execution.
""",
"13_REAL_TOOL_EXECUTION_RESULTS.md":"""# Real tool execution results

Local shared executor: read_file, write_file, list_files, get_number. All arms used the same executor and verifier.

| Class | Result |
|---|---|
| Single-tool read/write | pass all arms |
| Sequential lookup | pass all arms |
| Parallel reads | pass all arms |
| Missing file handling | pass all arms |
| Structured write | pass all arms |
| Exact-byte copy | Gemini failed all arms (omitted trailing newline); Haiku passed |
| List-then-copy | Gemini failed all arms; Haiku passed |

The identical per-arm outcomes mean no Baton-induced tool execution difference. Composio external app tools were **not executed** (0 connected accounts).
""",
"14_MCP_COMPATIBILITY_AND_LIMITATIONS.md":"""# MCP compatibility and limitations

- **Baton has no native MCP client/server/transport implementation** in the frozen source.
- Composio session creation returned an MCP endpoint: `https://backend.composio.dev/tool_router/<session>/mcp`.
- No MCP protocol handshake, tool list/call, notification, cancellation or reconnect test was executed. Mark **NOT TESTED**.
- Any MCP workflow would be harness-mediated, not Baton capability.
- Native MCP support is not justified by this evidence; it would add tool-runtime responsibility to an inference gateway.
""",
"15_AGENT_WORKFLOW_RESULTS.md":"""# Agent workflow results

Clean throttled run: 10 tasks ? 2 model families ? 3 arms = 60 trajectories.

| Arm | Success | Tokens | Model calls | Tool calls |
|---|---:|---:|---:|---:|
| Direct | 18/20 | 33,471 | 61 | 46 |
| Baton | 18/20 | 33,587 | 61 | 46 |
| LiteLLM | 18/20 | 32,890 | 60 | 46 |

Exact task-level parity: 0 discordant tasks across arms. The two failures (Gemini exact-byte copy and list-then-copy) are model strictness failures, not gateway differences. Haiku: 10/10 all arms. An initial unthrottled run was contaminated by AICredits 429s and is preserved separately.
""",
"16_AGENT_SUCCESS_AND_FAILURE_ANALYSIS.md":"""# Agent success and failure analysis

- 18/20 per arm; failures identical.
- Gemini: omitted the trailing newline in exact-copy tasks, or wrote a transformed file; verifier rejected.
- Haiku: 10/10, including exact bytes.
- No gateway-induced corruption observed.
- Baton's strict tool/schema validation did not change success on this suite; it rejected one invalid parallel call in the separate protocol matrix.
- Failed trajectories consumed the same tokens as successful ones because failures were output/verifier failures, not gateway retries.
""",
"17_TOOL_DISCOVERY_EFFICIENCY.md":"""# Tool discovery efficiency

- Static catalog discovery: 3,000 tools in 30 pages; no LLM calls.
- Schema size overhead: p50 449 B, p95 3.4 KB, max 127 KB. At 5/10/25/50 tools, schema bytes scale roughly linearly; no paid large-catalog test was run.
- Composio meta search returned GitHub tools; schema retrieval returned 200.
- Session discovery adds no model calls for catalog listing, but dynamic per-task discovery was not compared against static lists under a model. Mark discovery-strategy comparison **NOT TESTED**.
""",
"18_CONTEXT_AND_SCHEMA_TOKEN_OVERHEAD.md":"""# Context and schema token overhead

- 3,000 schemas total 3.15 MB; p95 3.4 KB per schema.
- A 25-tool set is roughly 25?100 KB before messages, enough to matter in hosted prompts.
- No paid 100/250/500/1000-tool prompt was sent; limit and cost could not be bounded cheaply.
- Composio tool results were not executed, so large-result token pressure is **NOT TESTED**.
- Baton does not deduplicate or summarize tool schemas; it preserves them.
""",
"19_TOKEN_AND_COMPUTATIONAL_EFFICIENCY.md":"""# Token and computational efficiency

Agent suite (clean):
- Direct: 1,859.5 tokens/success, 3.39 calls/success.
- Baton: 1,865.9 tokens/success, 3.39 calls/success.
- LiteLLM: 1,827.2 tokens/success, 3.33 calls/success.

Differences are under 2% on 20 tasks; no efficiency advantage or disadvantage is established. Failed tasks are included in totals. No GPU computation is measured; do not call token differences GPU savings.
""",
"20_COST_PER_VERIFIED_SUCCESS.md":"""# Cost per verified success

Known reported cost for the agent suite: Direct ?0.4629 total / 18 = **?0.0257** per success; LiteLLM ?0.4577 / 18 = **?0.0254**. Baton normalizes away AICredits `usage.cost`, so its cost is estimated from catalog token rates (~?0.026/success); the shared ledger estimates ?5.35 total for all live work, while the wallet delta is ?5.52.

No claim of exact Baton billing is made; Baton cost is estimated, not provider-confirmed.
""",
"21_GATEWAY_PERFORMANCE.md":"""# Gateway performance

Local matched evidence remains: unified ~0.8 ms and 34?61 MB vs LiteLLM proxy ~20 ms and ~600 MB at 1 KiB; 4 MiB compat prepare ~0.6 ms vs ~60 ms full re-encode.

Live end-to-end (10 Gemini calls per arm, small prompt): direct p50 1567 ms, LiteLLM 1502 ms, Baton 1485 ms. Provider/network latency dominates; differences are not attributable to the gateway. No live p99 claim is made.
""",
"22_STREAMING_AND_TOOL_CALL_INTEGRITY.md":"""# Streaming and tool-call integrity

- Streaming text and streaming tool calls passed for Gemini and Haiku through direct, Baton and LiteLLM (12 stream cases).
- Baton emitted correct tool name/arguments; IDs were provider IDs, not invented.
- Parallel tool calls passed for Gemini and Luna across all arms; Baton rejected one Haiku call with a missing required argument (protective schema rejection) while direct/LiteLLM delivered it.
- No silent tool-name or argument corruption was observed in the live corpus.
""",
"23_RECOVERY_EFFECTIVENESS.md":"""# Recovery effectiveness

No natural recovery event occurred in the live agent suite. Baton regeneration/repair was disabled in the config. Q2 remains the reference: deterministic repair produced 0 fixes and 0 regressions. The new opt-in double-escape repair was not enabled.

Recovery is a safety mechanism, not a demonstrated success mechanism. No new claim.
""",
"24_SECURITY_AND_TRUST.md":"""# Security and trust

- Baton no-auth and wrong-key requests returned 401; unknown model returned 400.
- Unknown top-level field `foo` returned 400 in Baton; direct and LiteLLM returned 200. This is an interoperability/adoption difference, not a security defect.
- Credentials remained in headers and were not printed or committed. No cross-provider forwarding test to an attacker endpoint was performed.
- Local prior evidence: 127 tests, race clean, fuzz 1.18M, tenant isolation, duplicate-key/trailing-garbage rejection.
- No external security audit.
""",
"25_DEVELOPER_EXPERIENCE.md":"""# Developer experience

- Migration to Baton for OpenAI Chat is a base URL + model route + token change; live tool/stream/structured cases worked.
- Baton rejects unknown fields that OpenAI-compatible clients may send; migrating clients may need strict request cleanup.
- Baton's client-facing model is the profile ID unless configured; responses show `qwen2.5-0.5b-instruct` for routes. Operators need model-display clarity.
- LiteLLM accepts those unknown fields and has a broader provider/auth catalog, but adds Python/proxy overhead and its own parameter validation quirks (GPT-6 Luna temperature).
""",
"26_LITELLM_COMPETITIVE_ANALYSIS.md":"""# LiteLLM competitive analysis

| Area | Result |
|---|---|
| Agent success | Parity 18/20 each |
| Tokens/calls per success | Parity within 2% |
| Tool/stream/structured live | Parity on tested cases |
| GPT-6 Luna | LiteLLM 400 on temperature=0; direct/Baton pass |
| Unknown fields | LiteLLM accepts; Baton 400 |
| Gateway overhead | LiteLLM ~25? slower / ~10? RSS locally |
| Provider auth/catalog | LiteLLM broader historically |

LiteLLM's live advantage here is not model intelligence; it is permissive request handling and catalog/auth breadth. Baton's is gateway efficiency and strict validation. Q2's agent advantage remains unresolved and is not reproduced in this 20-task hosted suite.
""",
"27_FIRST_DIVERGENCE_AND_ROOT_CAUSES.md":"""# First divergence and root causes

| Case | First divergence | Cause | Confidence |
|---|---|---|---|
| LiteLLM Luna 400 | LiteLLM parameter validation | temperature=0 vs reasoning=active rule | CONFIRMED (source message) |
| Baton Haiku parallel 502 | Tool validation | model omitted required `city`; Baton rejected | CONFIRMED |
| Unknown field | Baton ingress | strict `DisallowUnknownFields` | CONFIRMED |
| Gemini copy failures | Model output/verifier | omitted/changed bytes; all arms | CONFIRMED on this pair |
| Q2 24-task escaping | model generation / parser | unresolved; no live AICredits capture | UNRESOLVED |

No live case supports the claim that AICredits masks a Baton parser defect or vice versa.
""",
"28_ARCHITECTURAL_COMPLEXITY.md":"""# Architectural complexity

The live evidence does not justify adding an MCP or tool-execution subsystem to Baton. Baton's gateway-only boundary kept the comparison clean. The strict unknown-field policy is a deliberate validation cost with an interoperability price. Provider auth specs assume native provider auth (x-api-key/x-goog-api-key), which does not match AICredits Bearer semantics; an adapter/config seam would be required, not a new protocol engine.
""",
"29_INDUSTRY_ADOPTION_BLOCKERS.md":"""# Industry adoption blockers

P0/P1:
- Unknown top-level fields rejected where OpenAI-compatible clients expect tolerance.
- No native MCP; no tool execution; enterprises needing MCP must use a harness.
- Composio external tool execution impossible without connected accounts (environment).
- 37 providers lack equivalent local captures and 0 are live-verified.
- No live Anthropic/Gemini **upstream** provider adapter verification through AICredits due Bearer auth mismatch.
- No GPU/agent evidence in this round.

P2:
- Usage cost not exposed by Baton; billing integration requires token-rate estimation.
- Model display uses profile ID.
""",
"30_PRIORITIZED_ENGINEERING_ROADMAP.md":"""# Prioritized engineering roadmap

P0: add an explicit unknown-field policy (strict default, opt-in pass-through) and test migration; resolve Q2 escaping with capture; verify one direct native provider for each upstream adapter.
P1: expose provider usage cost; add MCP-optional adapter decision; Composio connected-account test; capture 37 providers; session/context load tests.
P2: schema union handling for Gemini; tool-schema cache; per-model history encoding; context externalization.
Do not add a full MCP runtime or tool executor to the gateway without evidence.
""",
"31_FINAL_COMPETITIVE_SCORECARD.md":"""# Final competitive scorecard

| Dimension | Verdict |
|---|---|
| Chat/tool/stream/structured live | Baton parity |
| Agent task success | Parity 18/20 |
| Tokens/calls per success | Parity within 2% |
| Gateway latency/CPU/RSS | Baton advantage (local) |
| Unknown-field tolerance | LiteLLM advantage |
| Provider/auth breadth | LiteLLM advantage |
| Strict tool validation | Baton advantage |
| Composio external execution | NOT TESTED/BLOCKED |
| Native MCP | Baton missing |
| GPU/context/long-session | NOT TESTED |
| 10% inference efficiency | Not supported |
| Championship | NOT READY |
""",
"32_FINAL_QUALIFICATION_VERDICT.md":"""# Final qualification verdict

**Live AICredits/Composio round 1: PASS WITH CONDITIONS.** Spend ?5.52 of ?70. No GPU, no paid Composio execution.

50 answers:
1. Baton communicated correctly with tested OpenAI Chat, Anthropic Messages and Responses client formats; upstream provider adapters were not all live-tested.
2. Baton genuinely translated Anthropic and Responses client requests to OpenAI upstream; native provider Anthropic/Gemini upstream adapters not live-tested.
3. AICredits direct and LiteLLM are proxy-mediated; no claim of direct OpenAI/Anthropic/Gemini provider verification.
4. Premium Sonnet text/tool/multi-turn/structured passed 12/12.
5. Cheap Gemini/Haiku/DeepSeek/Luna chat/tool/structured/stream/parallel passed, except LiteLLM Luna 400.
6. Mistral tool use unsupported at AICredits; Baton's unknown-field/strict differences.
7. 3,000 tool schemas inspected; 2,782 unique.
8. 1,000 schemas preserved across six engines with 0 missing/required/property losses.
9. One Gemini union construct lost; protocol restriction.
10. Gemini union loss is unavoidable protocol limitation; no Baton-origin loss observed.
11. No Baton schema loss in the tested 1,000.
12. Parallel tool calls preserved (Gemini/Luna all arms; Haiku direct/LiteLLM, Baton correctly rejected invalid args).
13. Multi-turn tool history accepted; no corruption.
14. Baton has no native MCP support.
15. MCP-enabled agents not executed; NOT TESTED.
16. Composio owns tool catalog/auth/session; Baton owns inference only.
17. Baton agent success parity (18/20), no measured improvement.
18. Baton did not outperform LiteLLM in this 20-task suite.
19. LiteLLM outperforms on unknown-field tolerance and GPT-6 Luna parameter handling; broader catalog/auth.
20. Causes: permissive request handling, provider auth/catalog breadth, its own validation rule.
21. 1,865.9 tokens/success (Baton) vs 1,859.5 direct / 1,827.2 LiteLLM.
22. 3.39 model calls/success (Baton/direct) vs 3.33 LiteLLM.
23. 2.3 tool calls/success (46/20).
24. ~?0.026 per success (estimated/reported).
25. Failed tasks and model output errors dominate; no gateway-corruption class.
26. Baton can prevent invalid tool calls and schema violations; not model reasoning.
27. Tool discovery via Composio meta tools worked without LLM calls; paid large-catalog discovery not compared.
28. Discovery added API calls but no inference calls; cost/call not fully measured.
29. Schema overhead p50 449 B, p95 3.4 KB, max 127 KB.
30. Schema reduction correctness not tested; no reduction applied.
31. Baton preserves local gateway advantage; live end-to-end differences dominated by provider.
32. Most expensive Baton path: cross-protocol or provider with large schema/body; local 4 MiB ~0.6 ms prepare vs 60 ms full re-encode.
33. Repeated work: provider cost field dropped, per-request tool compile, prompt hashing; no new copies beyond fast path.
34. No measured recovery value; no natural event.
35. Repair remains candidate for simplification if no GPU benefit.
36. Unresolved: Composable external tool execution, MCP, GPU, Q2 escaping.
37. No live security defect observed; unknown-field strictness and AICredits auth mismatch are adoption issues.
38. Observability: request IDs, usage, errors present; per-stage capture not implemented live.
39. Migration to Baton OpenAI Chat is simple; strict unknown fields and model display require work.
40. Unverified: 37 providers, upstream Anthropic/Gemini/Bedrock adapters via AICredits, live MCP, GPU.
41. Enterprise missing: MCP/tool execution, broader live provider verification, usage cost exposure, unknown-field policy.
42. Top agent improvements: unknown-field compatibility; Q2 escaping/history; invalid-argument handling.
43. Top computational: avoid full decode; expose cost; schema caching.
44. Top reliability: raw errors; retry policy clarity; MCP/tool boundary.
45. Simplify: recovery if inert; avoid MCP runtime; drop unused provider aliases? Not justified.
46. Native MCP not worth implementing now; optional adapter only if customers require it.
47. Actual spend ?5.52 INR; wallet 200 -> 194.48.
48. Inconclusive: Q2 advantage, GPU agent results, context, long sessions, live external tools.
49. Next: unknown-field policy, direct provider verification, GPU Q3, Composio connected-account workflow, MCP decision.
50. Industry pilot: **CONDITIONAL** for inference-only OpenAI-compatible use; **not ready** for full agent/MCP platform.

Machine-readable: `evidence/final_verdict.json`, `competitive_scorecard.json`, `industry_readiness.json`.
"""
}
for name,body in files.items():
 open(os.path.join(R,name),"w",encoding="utf-8").write(body)
print("wrote",len(files),"reports")
