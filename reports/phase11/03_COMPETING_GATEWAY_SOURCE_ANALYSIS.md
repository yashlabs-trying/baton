# Competing gateways — source analysis

No competitor was benchmarked in Phase 11. Everything below is from source inspection at the recorded commits.

## LiteLLM (`b75475d2b6c6`, v1.113.0, MIT)

- Router strategies: simple-shuffle, least-busy, lowest latency, lowest cost, lowest TPM/RPM, tag-based, budget limiter, complexity/quality routers. No token-weighted, cache-aware cost model was found in the examined strategies.
- **Genuinely ahead of Baton**: provider prompt caching. `PromptCachingDeploymentCheck` pins prompts carrying `cache_control` to the same deployment; `get_prompt_cache_min_tokens` keeps per-model cache minimums in its cost map. Baton has nothing equivalent for hosted providers.
- A Rust router component now exists (`litellm/router_rust`), so "Python-only" assumptions about LiteLLM's hot path are outdated; prior Baton latency/memory comparisons are historical.

## Bifrost (`dbea386548ba`, Apache-2.0)

Go, `fasthttp` + `sonic` JSON on the hot path; weighted key rotation; `DefaultMaxRetries = 0`; plugins for semantic cache and LLM-classified "complexity" routing. Bifrost's JSON stack is a relevant benchmark target for Baton's decode cost (report 17); its semantic cache and LLM classifiers are outside Baton's design rules.

## Envoy AI Gateway (`ed9813a2ada7`) and Gateway API Inference Extension

Endpoint picking is delegated to an external EPP (InferencePool). Baton keeps placement in-process, which avoids an extra hop but means no cross-gateway shared state.

## Portkey gateway (`669825cbe89e`, MIT)

Retries on configured status codes with attempt counters; fallback and load-balance targets.

## Architectural costs Baton avoids

Unbounded prefix tries (production-stack), router-side LLM classifiers (Bifrost), semantic caching of executable tool calls, nested retry budgets (fixed in Baton this phase).

## Where competitors are better

Provider prompt-cache handling (LiteLLM), breadth of routing strategies (LiteLLM), engine-integrated residency (Dynamo, SGLang, llm-d), mature Kubernetes integration (Envoy AI GW, llm-d).
