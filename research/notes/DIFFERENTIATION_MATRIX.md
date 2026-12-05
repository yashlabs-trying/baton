# Differentiation Matrix

Scope: Phase 1 (single gateway process, OpenAI Chat Completions, vLLM and raw/CPU
backends). "Differentiated" means there is a concrete mechanism plus a test that can
falsify the claim. It does not mean "better" until measurements say so.

Legend: ✅ implemented/tested in Baton Phase 1 · 🟡 partial / interface only · ⛔ out of scope
· ❓ unverified upstream behavior

| Dimension | vLLM native | SGLang native | SGLang Model Gateway | LiteLLM | Envoy AI GW / llm-d | Baton Phase 1 |
|---|---|---|---|---|---|---|
| OpenAI Chat Completions | ✅ | ✅ | ✅ | ✅ | ✅ (routing) | ✅ proxy + canonical AgentIR |
| Anthropic Messages | ✅ separate process | ✅ | 🟡 proxy / stale native PR | ✅ | ✅ via adapters | ⛔ Phase 2 |
| Responses API | ✅ | ✅ | ✅ | ✅ | 🟡 | ⛔ Phase 2 |
| Incremental tool-call parsing | ✅ per-model, regex-ish | ✅ per-model | ✅ per-model | ✅ provider SDK | ⛔ (no host parser) | ✅ one byte-level state machine, linear, depth-capped |
| Duplicate JSON key rejection | ❓ (Python last-wins) | ❌ can emit dup keys streaming (#52878) | inherits SGLang | ❓ | n/a | ✅ scanner rejects; test corpus |
| Schema validation of arguments | ❌ (no request-schema validation in chat path) | ❌ (parser only) | ❌ | ❌ | ❌ | ✅ subset JSON Schema validator with typed paths |
| Transactional tool-call commit | ❌ deltas streamed as generated | ❌ same | ❌ | ❌ | ❌ | ✅ strict mode: buffer→validate→commit |
| Post-commit regeneration guard | ❌ no gateway layer | ❌ | ❌ | 🟡 retries stop after output (hard failure) | n/a | ✅ lifecycle gate; `uncertain_delivery` |
| Bounded recovery ladder R0-R5 | ❌ | ❌ | ❌ retry only | 🟡 retries/fallbacks, not schema-aware | 🟡 retries | ✅ explicit ladder + budgets + ledger |
| Unknown-tool handling | passes through (client errors) | silently drops by default | inherits | provider-dependent | n/a | ✅ typed `unknown_tool`, never substitute |
| Deterministic repair w/ evidence | 🟡 pythonic heuristics, model-specific | 🟡 per detector | inherits | ❌ | ❌ | ✅ small allowlist, prohibition tests, ledger |
| Streaming/non-streaming equivalence | ❓ | ❓ | ❓ | ❓ | n/a | ✅ property-tested on fixtures |
| Model profile registry (template digest, parser, syntax) | 🟡 parser+template flags | 🟡 flags | 🟡 config | 🟡 config | 🟡 config | ✅ versioned YAML + digest validation |
| Gateway-owned rendering | n/a | n/a | falls back to raw prompt for unverified templates | n/a | n/a | ✅ Qwen ChatML renderer validated byte-for-byte vs HF reference |
| Raw-generation path | n/a (`--tool-call-parser` native) | n/a | 🟡 gRPC parser | n/a | n/a | ✅ `/v1/completions` + owned parser/template |
| Session identity + turn/tool history | ❌ | ❌ | 🟡 sticky routing only | 🟡 user/team budgets | ❌ | ✅ SQLite session store, hashed prompts, no raw prompt by default |
| Loop observation (not suppression) | ❌ | ❌ | ❌ | ❌ | ❌ | ✅ repeated-signature counter → metric/log |
| Prefix/cache-aware routing | ❌ (per-engine APC) | ✅ per-engine radix | ✅ prefix-tree estimate | ❌ | ✅ (K8s EPP) | 🟡 single backend; interfaces + taxonomy only |
| Admission/queues/rate limit | ❌ | ❌ | ✅ | ✅ | ✅ | ✅ body/stream/concurrency/rate limits (single node) |
| Multi-tenant auth | 🟡 api key / `cache_salt` | 🟡 | ✅ | ✅ | ✅ | ✅ bearer tokens → tenant, tenant-scoped state |
| Cancellation propagation | ✅ | ✅ | ✅ (fixed) | ✅ | ✅ | ✅ context chain + upstream abort |
| Prometheus metrics | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ hand-rolled exposition, low overhead |
| OTel tracing | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ W3C traceparent + OTLP/HTTP JSON (no SDK) |
| GPU/vLLM live validation | n/a | n/a | n/a | n/a | n/a | ⛔ BLOCKED (no CUDA) |
| Multi-replica scheduling | ❌ | ✅ router | ✅ | ✅ | ✅ | ⛔ Phase 4 |

## Where Baton is genuinely different in Phase 1

1. **Delivery contract, not parsing coverage.** A tool call is a transaction: buffered,
   structurally parsed, schema-validated, then committed. Upstream chat servers emit
   fragments and then *declare* `tool_calls`; clients have to hope. This difference is
   observable with any backend, including one with a perfect parser.
2. **Uniform invariants across model syntaxes.** Duplicate keys, depth, truncation, and
   schema violations are handled by one component. Per-model parsers remain upstream, but
   their output cannot bypass validation.
3. **Evidence-first repair.** Repairs are enumerated, bounded, and logged with byte
   evidence; prohibited repairs (guessing arguments/tools) are covered by negative tests.
4. **Session-aware observability without control.** Repeated calls are measured, never
   silently suppressed. This is deliberately weaker than "automatic loop breaking" because
   automatic suppression can break legitimate agent retries.
5. **One config, two execution paths.** Native vLLM tool parsing and gateway-owned raw
   generation share validation, recovery, telemetry, and session semantics.

## Where Baton is not different (and will not claim to be)

- Constrained decoding: xgrammar/outlines are better positioned inside the engine. Baton
  requests them and validates the result; it does not reimplement token masking.
- Continuous batching / kernel scheduling: engine territory.
- Provider breadth: LiteLLM has far more providers.
- Kubernetes traffic management: Envoy AI Gateway / llm-d are the right layer.
- KV-cache residency truth: only the engine knows; Baton will label estimates as estimates.
- Model quality: no claim.

## Falsification tests (Phase 1)

| Claim | Test | Failure condition |
|---|---|---|
| Strict mode never delivers schema-invalid calls | `internal/reliability` tests + adversarial SSE corpus | any invalid call reaches client |
| Duplicate keys always rejected | scanner tests + fuzz | last-wins or accepted |
| Streaming == non-streaming semantics | fragmentation property tests over all fixtures | any divergence |
| Repairs never invent arguments | repair negative corpus + diff of parsed args | any added key/value or changed tool |
| No post-commit regeneration | transaction state tests + handler integration | any second backend call after commit |
| Safe unknown-tool handling | handler tests | tool substitution or silent drop |
| Bounded memory | caps tests + fuzz | buffer/depth/tool-count cap bypass |
| Overhead < 2 ms p95 (small requests) | mock backend benchmark | measured p95 above target |
| Template equivalence | byte-exact vs HF `apply_chat_template` | any byte difference |
