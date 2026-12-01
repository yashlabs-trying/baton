import os
R="reports/live-qualification-round2"; os.makedirs(R,exist_ok=True)
F={}
F={
"00_EXECUTIVE_VERDICT.md": """# Executive verdict ? live round 2

**Outbound compatibility: partially closed. Industrial readiness: conditional.**
Additional spend **?0.14** of ?15; no GPU, no Composio paid tools.

## Established
- Baton's **OpenAI Chat outbound** remains live-verified through AICredits.
- Baton's **Anthropic outbound adapter** emitted a valid native `/v1/messages` body and completed text, tool-call and streaming cases through an auth-only bridge to AICredits.
- Baton's **Gemini outbound adapter** emitted native `generateContent` and SSE bodies and completed text/stream cases. Native Gemini tool calling was not emitted by the tested model (direct endpoint behaved the same).
- **Responses outbound is MISSING**: Baton has Responses client ingress only, no upstream Responses engine.
- MCP protocol was executed: initialize, tools/list (6 meta tools), tools/call search. External GitHub execution correctly failed for no connected account.
- Gemini union loss is confirmed: `ABLY_PUBLISH_PUSH_NOTIFICATION`; `additionalProperties` containing `anyOf` is removed by Gemini `cleanSchema`.
- Baton rejects unknown fields that direct/LiteLLM accept (e.g., `foo` -> 400).
- Invalid parallel call remains a correct schema rejection (502), not corruption.

## Not established
- Native provider verification: AICredits is an aggregator and requires Bearer auth; Baton's native adapter tests used a disclosed auth bridge.
- Real Composio external tool execution: 0 connected accounts, 0 auth configs.
- Agent-level advantage: round 1 parity remains the evidence; no new agent campaign was needed.
- GPU/context/industrial scale: not tested.
""",
"01_EXPERIMENTAL_INTEGRITY.md":"""# Experimental integrity

- Frozen source `c30a255`; no production code changed; git clean before and after.
- Reused Round 1 budget controller, catalog, schemas and agent results.
- Round 2 budget: ?12 planned dispatch / ?15 authorized. Actual wallet delta **?0.14**.
- AICredits balance: 194.4834 -> 194.3417 INR; total usage 0.053027 USD.
- Native adapter tests used a local auth-only bridge because AICredits expects Bearer while Baton's Anthropic/Gemini specs use native headers. The bridge rewrites auth only; outbound bodies were captured.
- No secrets in repo/reports. Credentials read from the Round 1 temp env only.
- One direct Anthropic tool attempt used OpenAI-shaped tools and returned 400; corrected to Anthropic tools and rerun. Both preserved; the corrected run is the comparison.
""",
"02_BUDGET_AND_SPENDING.md":"""# Budget and spending

| Item | Value |
|---|---:|
| Round 2 authorized | ?15.00 |
| Planned dispatch | ?12.00 |
| Wallet opening | ?194.4834 |
| Wallet closing | ?194.3417 |
| Round 2 actual | **?0.14** |
| Round 1 actual | ?5.52 |
| Total two-round actual | ?5.66 |
| Unreconciled conservative reservations | small; ledger is conservative |

No paid Composio tool, subscription or GPU was used.
""",
"03_NATIVE_OUTBOUND_PROTOCOL_VALIDATION.md":"""# Native outbound protocol validation

| Adapter | Evidence | Status |
|---|---|---|
| OpenAI Chat | Round 1 live route + Round 2 route | LIVE (AICredits-mediated) |
| Anthropic Messages | native `/v1/messages` body captured; text/tool/stream passed | LIVE via auth bridge |
| Gemini GenerateContent | native `generateContent` body captured; text/stream passed | LIVE via auth bridge |
| Gemini streaming | `streamGenerateContent` + `alt=sse` captured and parsed | LIVE via auth bridge |
| OpenAI Responses outbound | no engine in `internal/compat`; only client ingress exists | **MISSING** |

Baton Anthropic body included `system` blocks, `tools[].input_schema`, `max_tokens`; Gemini body included `system_instruction`, `contents`, `function_declarations`, `toolConfig`. Destination/body hashes are in `evidence/outbound_requests.jsonl`. AICredits remains the upstream; no direct native provider claim.
""",
"04_PROVIDER_CAPABILITY_MATRIX.md":"""# Provider capability matrix

| Capability | OpenAI Chat | Anthropic outbound | Gemini outbound |
|---|---|---|---|
| Text | pass | pass | pass |
| System instruction | pass | pass (top-level system) | pass (system_instruction) |
| Tool call | pass | pass | not emitted by tested model |
| Tool result continuation | pass (round 1) | not live tested | not live tested |
| Streaming text | pass | pass | pass |
| Streaming tools | pass (round 1) | pass | not emitted |
| Structured output | pass | explicit unsupported | not mapped for native tools |
| Parallel tools | pass (round 1) | not tested | not emitted |
| Usage | tokens (cost dropped) | tokens (cost dropped) | tokens (cost dropped) |

LiteLLM native Anthropic/Gemini comparison was not equivalent through AICredits auth; not claimed.
""",
"05_GEMINI_SCHEMA_UNION_ANALYSIS.md":"""# Gemini schema union analysis

- Source tool: **ABLY_PUBLISH_PUSH_NOTIFICATION**.
- Original: `additionalProperties` under `push.fcm/web/apns` is a schema containing `anyOf` of string/integer/boolean/object/array.
- Baton Gemini path: `internal/compat/proto_gemini.go:cleanSchema` deletes `additionalProperties` entirely. The union and the value constraint disappear; the parent remains `type:object`.
- Classification: documented protocol approximation with **silent constraint loss**, not a name/required/property loss.
- Recommendation: strict policy should reject schemas whose `additionalProperties` is a schema (not bool) for Gemini, or emit an explicit warning/label. Do not claim preservation. `anyOf` cannot simply replace `oneOf` without semantic proof.
""",
"06_COMPOSIO_AUTHENTICATION_AND_AVAILABILITY.md":"""# Composio authentication and availability

- API v3.1 project key works.
- Connected accounts: **0**; auth configs: **0**.
- Toolkits: 2,108; tools: 117,383.
- Session meta tools work; external toolkit execution requires connection.
- `COMPOSIO_MULTI_EXECUTE_TOOL` for `GITHUB_GET_A_REPOSITORY` returned: ?No active connection found for toolkit github?; no external operation ran.
- SAFE policy respected: no account connection, no send/post/write, no paid instant tool.
""",
"07_REAL_TOOL_EXECUTION_RESULTS.md":"""# Real tool execution results

- **Actual external tool executions: 0.**
- Meta tools executed: `COMPOSIO_SEARCH_TOOLS`, `COMPOSIO_GET_TOOL_SCHEMAS`, MCP tools/list, MCP search.
- External GitHub read was **blocked before execution** by missing connection, then not retried.
- Local shared executor results from Round 1 remain the only verified tool execution evidence: exact per-arm parity 18/20; Gemini failed exact-byte copy tasks for all arms.
- Do not claim Composio-powered agent execution.
""",
"08_MCP_PROTOCOL_VALIDATION.md":"""# MCP protocol validation

Using the Composio session MCP URL with `x-api-key`:

| Step | Result |
|---|---|
| initialize | 200, protocolVersion `2025-06-18`, tools capability |
| notifications/initialized | accepted |
| tools/list | 200, 6 meta tools |
| tools/call `COMPOSIO_SEARCH_TOOLS` | 200, returned GitHub tool candidates |
| tools/call external GitHub | not found as a direct MCP tool; via multi-execute blocked by no connection |

No Baton code was involved. MCP client/server behavior belongs to Composio/harness. No native Baton MCP.
""",
"09_MCP_ARCHITECTURAL_RECOMMENDATION.md":"""# MCP architectural recommendation

**Recommendation: keep MCP external for now (option A).** Evidence: MCP works through an independent client; Baton adds no MCP value; native MCP would duplicate agent-framework/tool-executor responsibilities and add session/auth/transport complexity. A small optional adapter may be considered only if customers require MCP termination at the gateway and can demonstrate token/call savings. No evidence of such savings exists.
""",
"10_AGENT_WORKFLOW_COMPARISON.md":"""# Agent workflow comparison

Round 2 did not repeat the full agent campaign. Reused Round 1 clean result:
- Direct 18/20, Baton 18/20, LiteLLM 18/20; exact task-level parity.
- Tokens/success: 1,859.5 / 1,865.9 / 1,827.2; calls/success 3.39 / 3.39 / 3.33.
- Round 1 initial run was 429-contaminated; the clean throttled rerun is authoritative.

Real Composio agent workflows: **NOT TESTED** (no connection). No claim of improvement.
""",
"11_TOOL_DISCOVERY_EFFICIENCY.md":"""# Tool discovery efficiency

- Round 1 harvested 3,000 tools in 30 API pages; 2,782 unique schemas.
- Round 2 used Composio MCP/meta discovery, not a paid model comparison.
- Discovery cost is API calls, not inference tokens; no model-call reduction is claimed.
- Static vs dynamic discovery under a model was not executed because external tools were unavailable. **INCONCLUSIVE/NOT TESTED.**
""",
"12_SCHEMA_AND_CONTEXT_OVERHEAD.md":"""# Schema and context overhead

- p50 schema 449 B, p95 3.4 KB, max 127.8 KB; 257/3,000 use unions, 677 use additionalProperties.
- Local transport cost at 1,000 schemas is dominated by body size; no paid 100?1,000-tool prompt was sent.
- Gemini silently drops `additionalProperties` when it contains a schema; this can reduce constraint information but also shrink payload.
- No tokenizer-specific token count was computed for the full catalog; use bytes as a proxy and label it.
""",
"13_TOOL_RESULT_EFFICIENCY.md":"""# Tool result efficiency

No external tool result was executed, so repeated observations, pagination and result-size behavior were **NOT TESTED**. Local tool results were small. Round 1 schema evidence shows result size can be large, but no safe reduction mechanism is demonstrated. Do not claim savings.
""",
"14_INVALID_TOOL_CALL_DIAGNOSIS.md":"""# Invalid tool call diagnosis

Round 1 trace: Haiku emitted two parallel calls; `get_time` arguments `{}` omitted required `city`.
- Baton returned 502 `schema_invalid` with tool id, name, `$.city`, code and `semantic_unverified`.
- Direct/LiteLLM delivered the invalid call; an agent would execute or reject later.
- Baton detected at the correct trust boundary and did not execute it.
- Error body is machine-readable but 502 suggests upstream failure; a 4xx/structured error would be more actionable.
- Round 2 corrective prompt (Baton route, Haiku) still produced an invalid call and Baton rejected again: 0/1 recovered in one attempt. This is model compliance, not gateway corruption.
""",
"15_RECOVERY_STRATEGY_COMPARISON.md":"""# Recovery strategy comparison

| Strategy | Result |
|---|---|
| A deliver invalid call | direct/LiteLLM did; unsafe for external execution |
| B Baton rejection | correct detection, generic 502; no execution |
| C structured validation error | not implemented; Baton already emits useful details |
| D corrective inference | one Haiku attempt still invalid -> 0/1 recovered |
| E deterministic repair | not attempted; missing city cannot be invented safely |

Recommendation: keep rejection, return a structured 4xx/typed error, let harness retry within budget. Never invent values.
""",
"16_UNKNOWN_FIELD_COMPATIBILITY.md":"""# Unknown field compatibility

- Request with `"foo":"bar"`: Direct 200, LiteLLM 200, Baton **400** (`json: unknown field "foo"`).
- Baton's `DecodeOpenAIChatRequest` uses `DisallowUnknownFields`.
- Classify: harmless unknown metadata likely; some fields could be dangerous (`base_url`, credentials, unsupported behavior).
- Recommendation: strict default + explicit allowlist/config for known harmless SDK/provider extensions; never unrestricted forwarding. A small compatibility policy is a P1 migration blocker.
""",
"17_SDK_MIGRATION_ANALYSIS.md":"""# SDK migration analysis

- OpenAI-compatible SDK works by changing base URL, bearer token and model route.
- Baton Anthropic/Responses ingress works for tested simple requests.
- Model display returns the profile ID (`qwen2.5-0.5b-instruct`) rather than the client route; clients that echo/validate model names may be surprised.
- Unknown-field strictness requires client cleanup or a Baton compatibility policy.
- LiteLLM accepts unknown fields and has broader provider/auth catalog; Baton is simpler for OpenAI-only, stricter for mixed SDKs.
""",
"18_GPT_LUNA_COMPETITIVE_DIAGNOSIS.md":"""# GPT-6 Luna competitive diagnosis

- Same request, `temperature:0`: Direct 200; Baton 200; LiteLLM **400** (`openai/gpt-6-luna doesn't support temperature=0 while reasoning is active`).
- This is LiteLLM parameter validation for the model, not an AICredits outage or Baton defect.
- It is not used as a manufactured advantage; an equivalent supported LiteLLM configuration (temperature=1 or reasoning_effort none) might pass.
- Fair conclusion: LiteLLM is stricter here; Baton/AICredits accept a configuration LiteLLM rejects.
""",
"19_COMPUTATIONAL_EFFICIENCY.md":"""# Computational efficiency

- Round 2 spend ?0.14; no GPU.
- Native outbound tests add tiny gateway work; no token/efficiency advantage measured.
- Round 1 agent parity: tokens/success within 2%, calls/success within 2%.
- Provider latency dominates live end-to-end; no 10% inference-efficiency claim.
""",
"20_FAILURE_ROOT_CAUSE_MATRIX.md":"""# Failure root cause matrix

| ID | Failure | Cause | Confidence |
|---|---|---|---|
| RC-R2-1 | Gemini union loss | `cleanSchema` drops additionalProperties schema | CONFIRMED |
| RC-R2-2 | Unknown field 400 | strict `DisallowUnknownFields` | CONFIRMED |
| RC-R2-3 | Haiku parallel 502 | model omitted required city; Baton schema reject | CONFIRMED |
| RC-R2-4 | LiteLLM Luna 400 | LiteLLM temperature/reasoning policy | CONFIRMED |
| RC-R2-5 | External GitHub blocked | 0 Composio connections | CONFIRMED |
| RC-R2-6 | Native Gemini tool call absent | model/provider behavior; direct same | PLAUSIBLE/UNRESOLVED |
| RC-R2-7 | Q2 escape advantage | no capture/GPU | UNRESOLVED |
""",
"21_PRODUCTION_ADOPTION_BLOCKERS.md":"""# Production adoption blockers

P0/P1: unknown-field strictness breaks some SDK/provider clients; no upstream Responses engine; native Anthropic/Gemini outbound verified only through an auth bridge; no real Composio tool execution; no native MCP; Baton cost field dropped; model display uses profile ID.
P2: Gemini additionalProperties/union policy; structured tool-error contract; session/context/GPU evidence.
No evidence justifies adding a full MCP/tool-execution runtime to the gateway.
""",
"22_ARCHITECTURAL_SIMPLICITY_REVIEW.md":"""# Architectural simplicity review

- Outbound adapters are already shared engines; no new engine needed for Responses? It is missing, not a duplicate.
- MCP/tool execution should stay outside Baton.
- Unknown-field policy can be a small decoder option, not a new layer.
- Gemini additionalProperties handling belongs in the existing Gemini engine; a warning/reject policy is smaller than schema rewriting.
- Do not add a second transport, recovery controller or provider abstraction.
""",
"23_PHASE8_ENGINEERING_BACKLOG.md":"""# Phase 8 engineering backlog

P0:
1. `internal/protocol/openai.go` unknown-field compatibility policy: strict default + explicit allowlist; tests with `foo`, `metadata`, `store`, `service_tier`.
2. Structured tool-validation error contract (4xx/typed body) with tool id, call id, path, missing field, retryable, executed=false; update `internal/reliability/validate.go`/gateway.
3. Responses upstream adapter decision: implement only if required; currently missing.
4. Gemini `additionalProperties` schema policy: reject or warn, never silent loss (`internal/compat/proto_gemini.go:cleanSchema`).

P1:
5. Expose provider usage cost in Baton normalized usage (AICredits field is dropped).
6. Composio connection/auth onboarding for a disposable benchmark identity; then 20-tool workflows.
7. Native outbound provider tests against a direct provider account (not only AICredits).
8. Model display / route alias clarity.

P2:
9. MCP optional adapter decision (evidence does not support native).
10. Tool-schema cache; context externalization; GPU Q3.
""",
"24_FINAL_COMPETITIVE_SCORECARD.md":"""# Final competitive scorecard

| Dimension | Baton | LiteLLM |
|---|---|---|
| OpenAI chat/tool/stream/structured | pass | pass |
| Anthropic outbound | pass via auth bridge | not equivalent |
| Gemini outbound | text/stream pass; native tools not emitted | not equivalent |
| Responses outbound | missing | provider-dependent |
| Unknown fields | strict 400 | permissive 200 |
| Invalid tool call | rejects 502 with details | delivers invalid call |
| Agent parity | 18/20 | 18/20 |
| Token/call efficiency | parity | parity |
| Gateway CPU/RSS | advantage | disadvantage |
| MCP | absent (external harness works) | not a gateway feature |
| External Composio execution | blocked (0 connections) | blocked (same account) |

Baton advantages are gateway efficiency, strict validation and native-protocol adapters. LiteLLM advantages are permissiveness, provider/auth breadth and catalog. No agent superiority.
""",
"25_FINAL_VERDICT.md":"""# Final verdict ? live round 2

**PASS WITH CONDITIONS.** Additional spend ?0.14 of ?15; no GPU; no paid Composio tools.

30 answers:
1. OpenAI Chat outbound live works.
2. Anthropic outbound works live through an auth bridge; native direct provider not tested.
3. Gemini outbound text/stream works live; native tool calls unverified.
4. Responses outbound is **MISSING**.
5. Gemini `additionalProperties` containing `anyOf` loses the union constraint.
6. Baton cannot yet claim full real Composio agent support: 0 connections.
7. Actual external tool executions: **0**.
8. MCP initialize/tools-list/search executed successfully in the independent harness.
9. Baton does not need native MCP now; keep MCP external.
10. Composio/MCP client/tool executor should remain external.
11. Dynamic tool discovery was not run under a model; token savings not established.
12. Task success preservation for discovery not tested.
13. Discovery adds API calls, not model calls in the tested meta path.
14. No Baton-specific discovery benefit attributed.
15. Invalid model tool calls should be rejected or repaired only with structured, safe recovery; never invent args.
16. Generic 502 is detectable but not ideal; recommendation: structured 4xx/typed error with details.
17. Structured errors can enable recovery; one Haiku corrective attempt still failed.
18. Harmless unknown SDK fields should be allowlisted/configured; dangerous/semantic fields stay rejected.
19. Migration from LiteLLM OpenAI Chat is simple; strict fields and model display need work.
20. GPT Luna advantage was fairly reproduced: LiteLLM rejects temp=0, direct/Baton accept; not a Baton model advantage.
21. LiteLLM is better at permissive compatibility/catalog; Baton at gateway cost/strict validation.
22. No measured agent-level efficiency improvement.
23. Adoption blockers: unknown fields, no Responses outbound, no real tool execution/MCP, native adapter auth gaps, cost field.
24. Top five: unknown-field policy; structured tool errors; Responses/outbound decision; Gemini schema policy; live provider auth/Composio connection.
25. Simplify: keep MCP/tools external; do not add runtime; consider dropping inert recovery.
26. Inconclusive: Q2 escaping, native Gemini tools, discovery efficiency, long context, GPU.
27. Total two-round spend: **?5.66**; Round 2 **?0.14**.
28. Limited industry pilot: **CONDITIONAL** for inference-only OpenAI/Anthropic/Gemini client use with strict inputs; not for full MCP/tool platform.
29. Phase 8: implement P0 backlog above; do not build native MCP yet.
30. GPU still required only for Q2 escaping/agent causal and context experiments; not for this round.

Artifacts: `reports/live-qualification-round2/`, `evidence/`.
""",
}
for n,b in F.items(): open(os.path.join(R,n),"w",encoding="utf-8").write(b)
print("wrote",len(F))



