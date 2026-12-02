# Inference systems — source-level research

Commits, licenses and files are in `source_research_manifest.json` and `evidence/research_source_commits.txt`. "Not reproduced" means no measurement was made here; published claims are not transferred to Baton.

## vLLM (`db3dae1d79fc`, Apache-2.0)

- **Prefix caching**: `hash_block_tokens` chains a block's hash from its parent hash, token ids and extra keys; `generate_block_hash_extra_keys` adds `cache_salt` **only to block 0**, plus LoRA and multimodal keys. Free blocks live in `FreeKVCacheBlockQueue`, an allocation-free doubly linked LRU. Consequence for a gateway: any byte change early in the rendered prompt invalidates everything after it; a constant per-tenant salt partitions the cache without affecting intra-tenant reuse.
- **Isolation**: `cache_salt` (1–1024 chars; docs recommend ~256-bit random) on Chat and Completions requests.
- **Observability**: `usage.prompt_tokens_details.cached_tokens` when `--enable-prompt-tokens-details`; Prometheus `vllm:num_requests_waiting`, `vllm:num_requests_running`, `vllm:kv_cache_usage_perc`, `vllm:prefix_cache_queries/hits`; ZMQ KV events (`BlockStored`, `BlockRemoved`, `AllBlocksCleared`).
- **Cancellation**: chat routes use `@with_cancellation`, aborting generation when the HTTP client disconnects.

## SGLang router (`80cd98f56c75`, Apache-2.0)

Cache-aware policy builds candidates from an indexer; affinity is soft: `pressure_guard` (absolute 1,024 tokens, relative 1.5), `cache_switch_margin_tokens` 1,024, minimum matched 1,024 tokens, power-of-two fallback, sticky sessions with idle eviction. Baton adopted the switch-margin hysteresis.

## NVIDIA Dynamo (`a65403d1133e`)

`DefaultWorkerScorer` computes a logit: prefill load scaled by uncached blocks minus an overlap credit that decays with excess prefill backlog, plus decode blocks and an active-request weight; softmax with temperature. Residency comes from engine KV events. Dynamo also normalizes Claude Code, Codex and OpenCode session headers (public docs). Baton adopted the cost-model form but not the event-driven index.

## llm-d router (`51738cb4f644`, Apache-2.0) and Gateway API Inference Extension (`f6274684049e`)

Weighted scorers (default chart: queue 2, KV-utilization 2, prefix 3) feed a picker. The approximate prefix index uses 64-token blocks and an LRU of 31,250 blocks per server. The load-aware scorer maps waiting-queue size to [0, 0.5]. Relevance: bounded indexes; Baton chooses session-level affinity instead of per-block state.

## vLLM production-stack (`405a2fa79992`)

`SessionRouter` uses a consistent-hash ring; `PrefixAwareRouter` uses a 128-character xxhash chunk trie, longest match, random among ties and least-inflight below a minimum. The trie has no eviction and matched prefixes ignore load. In Baton's simulator a policy modeled on this logic herded all sessions onto one replica when sessions share a long system prefix.

## LMCache, Mooncake, TensorRT-LLM, TGI

LMCache and Mooncake move or share KV across engines and hosts; they are backend infrastructure a gateway can route around but not implement. TensorRT-LLM was not inspected at source level this phase. TGI's README states it is in maintenance mode.

## What belongs where

| Mechanism | Backend | Gateway can influence |
|---|---|---|
| Prefix caching, RadixAttention, eviction | yes | prefix byte stability; placement; salts |
| Continuous batching, chunked prefill | yes | no (admission only) |
| Prefill/decode disaggregation, KV transfer | yes (Dynamo, llm-d, Mooncake) | no |
| Cache-aware placement | router | **yes** (Baton pool) |
| Residency telemetry | engine metrics/events | consume (not yet) |
| Tenant cache partitioning | engine (`cache_salt`) | **inject** (Baton) |
