import os,json
R="reports/phase8"; os.makedirs(R+"/evidence",exist_ok=True)
F={
"ARCHITECTURAL_RESEARCH.md":"""# Architectural research

Findings reused from Phase 7/Qualification 3/live rounds: the gateway is already one lifecycle; OpenAI-wire selective transformation is the efficient path; cross-protocol engines are shared; MCP/tool execution should remain external; strict validation is a product advantage but unknown-field rejection is a migration cost.

Research reviewed: LiteLLM 1.111.1 behaviour (permissive fields, provider catalog, temperature restriction), OpenAI Responses stateless shape, Gemini function-schema dialect, AICredits/Composio live evidence. Bifrost/Portkey/Envoy AI Gateway/llm-d were reviewed conceptually only; no source was vendored or dependency added. No new runtime dependency is justified.
""",
"PHASE8_IMPLEMENTATION_PLAN.md":"""# Phase 8 implementation plan

P0: Gemini schema strictness, outbound Responses, unknown-field policy, structured tool-error diagnostics.
P1: model-aware execution profiles (existing option; remains experimental), failure-prevention audit, waste attribution, schema-efficiency analysis, context plan.
P2: MCP remains external; no tool runtime.

Implemented locally: Gemini strict rejection; Responses outbound engine/provider (experimental); unknown-field allowlist; tool-error headers; tests. Not implemented: GPU interventions, live provider verification, context compaction, schema selection.
""",
"GEMINI_SCHEMA_CORRECTNESS.md":"""# Gemini schema correctness

Round 2 defect: `internal/compat/proto_gemini.go:cleanSchema` deleted `additionalProperties` including schema-valued `anyOf`, silently weakening `ABLY_PUBLISH_PUSH_NOTIFICATION`.

Phase 8 chooses **policy C: explicit rejection** for unsupported Gemini JSON-Schema constructs: `oneOf`, `anyOf`, `allOf`, `not`, `$ref`, `$defs`, `definitions`, `additionalProperties`, `patternProperties`, `dependentSchemas`, `if/then/else`. Only non-semantic `$schema` is removed. Fast path avoids decoding when no keyword is present.

Corpus audit (first 1,000 Composio schemas): 618 accepted, **382 rejected** (261 additionalProperties, 120 anyOf, 1 $ref). No silent loss remains. The rejection rate is a compatibility trade-off; an opt-in approximation with Baton enforcement of the original schema is the recommended next policy if Gemini coverage matters.
""",
"RESPONSES_OUTBOUND_IMPLEMENTATION.md":"""# Responses outbound implementation

Added `ProtoOpenAIResponses` and `internal/compat/proto_responses.go`:
- stateless ChatRequest -> Responses `input` items, `tools`, `tool_choice`, `max_output_tokens`, `text.format`, streaming.
- response decode: `output_text`, `function_call`, usage, incomplete -> length.
- SSE decoder: output text delta, function-call item/delta, completed/incomplete, error.

Provider definition `openai_responses` (`/responses`, Bearer, experimental/registered). Capability limits: no server-managed `previous_response_id`, no stored responses, no cancel, no provider-specific reasoning mapping. Live verification pending. ProviderBench now covers it with local fixtures: 7/7 cases.
""",
"PROVIDER_EXTENSION_POLICY.md":"""# Provider extension policy

Implemented `security.allowed_unknown_fields`:
- default empty -> strict `DisallowUnknownFields` unchanged.
- explicit deployment allowlist only; client cannot choose.
- allowed fields are removed from the typed decode but remain in `RawBody`, so OpenAI-wire forwarding preserves them.
- validation rejects sensitive/routing names (`base_url`, `api_key`, `authorization`, `token`, `headers`, `backend`, `tenant`, `budget`, `retries`, `timeout`, `provider`, `x-baton*`) and invalid characters.
- cross-protocol paths cannot forward unmodelled extensions; allowlist should be used only for harmless fields.

Live Round 2 case `foo` remains rejected by default; a deployment can opt in. This is the minimal safe migration policy.
""",
"TOOL_VALIDATION_ERROR_CONTRACT.md":"""# Tool validation error contract

Existing body retains tool id, name, `$.city`, violation code and `semantic_unverified`. Added headers on pre-delivery outcome failures:
`X-Baton-Error-Category: model_tool_call`, `X-Baton-Tool-Call-Executed: false`, `X-Baton-Corrective-Inference: allowed`, `X-Baton-Error-Code`, `X-Baton-Tool-Call-Id`, `X-Baton-Tool-Name`.

Status remains 502 because this is model-generated upstream output, not a client 4xx. `Retryable` remains false to prevent uncontrolled SDK retry amplification. Never invent a missing argument; never execute the invalid call. `X-Request-ID` provides correlation.
""",
"MODEL_AWARE_EXECUTION_INTELLIGENCE.md":"""# Model-aware execution intelligence

Existing mechanisms:
- profile `history_tool_arguments: object|encoded` (experimental, default object);
- reliability double-escaped string repair (allowlisted tools/fields, default off);
- provider capability policy.

Phase 8 did not add an automatic selector: no GPU evidence identifies a safe model-specific rule. Q2 history effect (+17.5 pp/80) remains a targeted hypothesis, not a production default. Profiles stay explicit/versioned/reversible; GPU plan below.
""",
"ZERO_EXTRA_INFERENCE_FAILURE_PREVENTION.md":"""# Zero-extra-inference failure prevention

Prevented/standardized without another model call:
- Gemini schema silent weakening -> explicit rejection.
- Responses outbound stateless translation.
- Unknown-field policy is explicit.
- Tool schema errors are machine-readable and marked not executed.

Not changed: deterministic repair remains inert on natural Q2 tasks; no evidence justifies expanding it. No automatic corrective inference was added.
""",
"INFERENCE_WASTE_ANALYSIS.md":"""# Inference waste analysis

Reused evidence: Q2 failed tasks consumed 43?67% of tokens. Live Round 1 agent failed tasks were dominated by model output/verifier failures, not gateway retries. Avoidable gateway work is small: one transport, one decode/re-encode when fast path not eligible (~60 ms/4 MiB), repeated tool-schema compilation (~0.2 ms/32 tools) and prompt hashing.

Five largest evidence-backed opportunities: (1) Q2 escaping/history causal; (2) raw gateway errors; (3) tool-schema selection/tokens (not implemented); (4) schema compile cache; (5) context/session pressure. Only 1?4 are plausibly gateway-owned; do not claim avoidable failed-task tokens.
""",
"TOOL_SCHEMA_EFFICIENCY.md":"""# Tool schema efficiency

Round 1 corpus: 3,000 tools, 2,782 unique schemas; p50 449 B, p95 3.4 KB, max 127.8 KB. Phase 8 transport cost remains selective; Responses/other engines copy schemas only when translating. No schema-selection or dedup mechanism was added because removing tools can break correctness and no independent recall verifier exists. A future optional selector must preserve access to required tools and be validated live.
""",
"CONTEXT_AND_SESSION_INTELLIGENCE.md":"""# Context and session intelligence

No production context compaction/cache routing added. Existing observe-only pressure and session budgets remain. Evidence does not establish real context-overflow behavior (Q1 context tasks were ~323 tokens). Plan: tokenizer-backed 25/50/75/90% ladder with reserved output and retained-information verifier; no silent summarization/discard. GPU/hosted validation pending.
""",
"OPERATIONAL_READINESS.md":"""# Operational readiness

Existing: /healthz, /readyz, graceful shutdown, request IDs, structured logs, metrics, rate/concurrency limits, redaction, session isolation, config validation.
Phase 8 adds: explicit error-code/executed/corrective headers, unknown-field policy visibility via config, Responses provider registration. Remaining gaps: operator cannot yet see dropped allowed fields on cross-protocol paths or schema-approximation warnings (strict rejection avoids the latter), and no per-stage upstream capture by default.
""",
"LITELLM_MIGRATION_GUIDE.md":"""# LiteLLM migration guide

OpenAI Chat: change base URL, token, and model route; tools/streaming/structured work in tested cases. Differences:
- Baton rejects unknown top-level fields by default; configure `security.allowed_unknown_fields` for known harmless fields.
- Baton displays the profile model ID unless a route/alias is configured.
- Baton's Responses client ingress works; Responses upstream provider is new/experimental.
- Anthropic/Gemini upstream adapters expect native auth headers; custom aggregators may need a Bearer bridge.
- MCP/tool execution stay in the agent framework; Baton is not an MCP gateway.
""",
"ARCHITECTURAL_COMPLEXITY_REPORT.md":"""# Architectural complexity report

Added ~2 new files for Gemini schema and Responses engine, one small protocol extension decoder, config field, error headers. No new dependency. No second transport/recovery loop. Provider definitions 115 (106 unique), one new experimental Responses provider. Binary Linux 19,209,940 B vs 19,167,033 B (+42,907 B, +0.22%). Modules unchanged at 28.

Largest complexity trade-off is strict Gemini rejection (382/1,000 schemas), which reduces provider breadth; approximation policy is deferred.
""",
"PERFORMANCE_REGRESSION_REPORT.md":"""# Performance regression report

Local WSL benchmarks (Linux, x/sys build-only substitution):
- Gateway no-tools: 161.1?161.8 ?s/op, 226 allocs (previous candidate 343.6 ?s median; host noise, no regression).
- Gateway tools: 214.5?234.9 ?s/op, 405 allocs.
- Gemini translate 1 MiB: 1.35?1.44 ms, 6,437 allocs; original WASM? no.
- OpenAI 4 MiB prepare fast path unchanged (14 allocs) by unit tests.
- Binary +0.22%; modules unchanged.
No material transparent-path regression. Absolute WSL numbers are noisy; compare relative.
""",
"LOCAL_VERIFICATION.md":"""# Local verification

- `go build ./...` pass; `go vet ./...` pass.
- Full `go test ./...` exit 0 (WSL run with build-only x/sys substitution; go.mod unchanged).
- Race: compat, protocol, controlplane, reliability, gateway pass.
- ProviderBench LOCAL: 115 providers, 805 cases, 803 pass, 0 fail, 2 explicit unsupported; openai_responses 7/7; unique providers 106.
- 605 conformance: pass.
- Gemini schema audit: 1,000 schemas, 618 accepted, 382 rejected, no silent loss.
- Responses unit fixtures pass; live pending.
- Unknown-field protocol/config tests pass.
- Tool-error header tests pass.
""",
"GPU_CAUSAL_CAMPAIGN_PLAN.md":"""# GPU causal campaign plan (not executed)

Use the frozen Q3 160-task manifest and a fresh independent partition if available. Single GPU, 90-minute window. Arms: direct native, LiteLLM 1.111.1, unified Baton native, direct raw, Baton raw; secondary encoded-history and double-escape repair. Capture exact upstream request/response bytes, prompt/token hashes, generation config. Answer the eight Round 2 questions and whether Phase 8 mechanisms change targeted failure classes. No GPU activated.
""",
"HOSTED_VALIDATION_PLAN.md":"""# Hosted validation plan (not executed)

Use AICredits/Composio infrastructure, ??15 future spend. Cases: Gemini strict rejection and opt-in approximation; Responses outbound through AICredits `/v1/responses`; unknown-field allowlist live; structured tool errors and SDK retry behavior; cheap-model profiles; schema selection. Composio external workflows only after disposable connected account. Fresh task partition; no paid calls in Phase 8.
""",
"FINAL_VERDICT.md":"""# Phase 8 final verdict

**Local engineering: PASS WITH CONDITIONS.** No GPU, no paid calls.

15 answers:
1. Fixed: Gemini silent constraint loss -> explicit rejection; missing Responses outbound; unknown-field policy; tool-error diagnostics.
2. Added: Responses engine/provider (experimental), allowlisted extensions, actionable headers.
3. Simplified: no new layer; MCP/tools stay external.
4. Industrial blockers: Gemini rejects 382/1000 schemas; Responses not live; unknown-field config; no real tool/MCP; GPU.
5. Gateway-controllable failures: invalid tool args/schema, protocol corruption, unknown fields, retry budgets.
6. Agent success mechanisms: history representation/escaping, Q2 causal; not yet validated.
7. Cost mechanisms: selective transform, schema cache/selection, context; only selective transform is implemented.
8. GPU: Q2 escaping, history effect, context ladder.
9. Hosted: Responses outbound, allowlist, Gemini policy, cheap profiles.
10. Local benefits: 0 conformance mismatches, 803 ProviderBench passes, strict schema safety, no regression.
11. Hypothetical: agent/cost improvements, MCP value.
12. Complexity: +2 files, +0.22% binary, no new deps.
13. Gateway efficiency: no material regression.
14. Experimental: Responses outbound, history encoding, escape repair, allowlist.
15. Ready for targeted qualification: **yes, locally**; not championship/live.

Reports in `reports/phase8/`; evidence in `evidence/`.
"""
}
for n,b in F.items(): open(os.path.join(R,n),"w",encoding="utf-8").write(b)
print("wrote",len(F))
