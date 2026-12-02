# Source-level research

Local clones (commit-pinned in `source_research_manifest.json`) and primary documentation.

## vllm
- Files: vllm/distributed/kv_events.py (BlockStored/BlockRemoved/AllBlocksCleared), vllm/v1/structured_output/backend_xgrammar.py (has_xgrammar_unsupported_json_features), vllm/v1/core/kv_cache_utils.py
- Finding: KV cache residency is published as ZMQ events (KVEventsConfig: enable_kv_cache_events, publisher zmq, endpoint, topic, replay buffer). xgrammar rejects some JSON Schema keywords (array uniqueItems/contains, unsupported string formats, object pattern keywords), so engines also need schema-capability awareness.
- Relevance: P3 exact residency (prepared), P6 engine-side schema subsets

## sglang
- Files: python/sglang/srt/mem_cache/radix_cache.py, sgl-router/src/policies/
- Finding: Radix-tree prefix cache in the engine; router offers cache_aware/power_of_two/round_robin/random and switches from cache affinity to shortest-queue under load imbalance.
- Relevance: P3/P4 routing comparator (Baton's Phase 11 cost-model pool)

## dynamo
- Files: lib/llm/src/kv_router/
- Finding: KV router cost combines cache-aware prefill blocks and decode load, fed by engine KV events.
- Relevance: P3 cost-model reference

## llmd-sched
- Files: pkg/kvcache, pkg/kvevents
- Finding: Precise prefix-cache scoring from engine KV events in the Kubernetes inference scheduler.
- Relevance: P3 prepared live test

## litellm
- Files: litellm/llms/vertex_ai/common_utils.py
- Finding: Gemini path drops non-string enums (silent weakening), unpacks $defs, and switches to parametersJsonSchema only when the root is a union/ref chain.
- Relevance: P6 comparator; evidence that parametersJsonSchema is used in production by a peer

## bifrost
- Files: core/go.mod, transports/go.mod
- Finding: Go gateway built on bytedance/sonic.
- Relevance: P1 parser decision (ADR-13-01)

## envoy-aigw
- Files: go.mod
- Finding: Envoy AI Gateway also depends on bytedance/sonic.
- Relevance: P1 parser decision

## lmcache
- Files: n/a
- Finding: KV offload/sharing layer; relevant only with engine integration.
- Relevance: P3 out of scope without live GPUs

## mooncake
- Files: n/a
- Finding: Disaggregated KV store; out of scope without live GPUs.
- Relevance: P3

## opencode
- Files: n/a
- Finding: Agent client; resends full tool catalog each turn (the waste the schema cache removes).
- Relevance: P2/P5

## codex
- Files: n/a
- Finding: Agent client; same per-turn tool catalog pattern.
- Relevance: P2/P5

## Documentation
- Gemini FunctionDeclaration: parametersJsonSchema exists and is mutually exclusive with parameters (https://docs.cloud.google.com/gemini-enterprise-agent-platform/reference/rest/Shared.Types/FunctionDeclaration)
- Gemini Schema object: subset of OpenAPI 3.0 Schema; includes nullable, anyOf, additionalProperties, ref/defs on this surface (https://docs.cloud.google.com/gemini-enterprise-agent-platform/reference/rest/Shared.Types/Schema)
- Gemini structured outputs JSON Schema support: anyOf, $ref, min/max, additionalProperties, type null, prefixItems announced for JSON Schema (https://blog.google/technology/developers/gemini-api-structured-outputs/)
- vLLM KVEventsConfig: enable_kv_cache_events, zmq publisher, endpoint, topic, replay (https://docs.vllm.ai/en/latest/api/vllm/config/kv_events/)
- OpenAI prompt caching: cached_tokens in usage; prompt_cache_key (https://developers.openai.com/api/docs/guides/prompt-caching)
- SGLang router: cache-aware load balancing policies (https://docs.sglang.ai/advanced_features/router.html)
- XGrammar: pushdown-automaton structured generation co-designed with the engine (https://arxiv.org/html/2411.15100v3)
- llguidance: broad JSON Schema coverage via Lark-like grammars (https://sources.debian.org/src/llama.cpp/8461%2Bdfsg-1/docs/llguidance.md)
- BFCL V4: AST-based function-call evaluation incl. agentic categories (https://gorilla.cs.berkeley.edu/leaderboard)
- Go encoding/json/v2: experimental in Go 1.25 (https://go.dev/blog/jsonv2-exp)
