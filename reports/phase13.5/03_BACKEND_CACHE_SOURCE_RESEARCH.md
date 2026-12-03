# Backend cache source research

Pinned clones (commits in reports/phase13/source_research_manifest.json). What an external gateway can know:

| system | interface (source) | what it tells a gateway | limits |
|---|---|---|---|
| vLLM v1 | Prometheus `/metrics`: `vllm:prefix_cache_queries`, `vllm:prefix_cache_hits`, `vllm:prompt_tokens_cached`, `vllm:kv_cache_usage_perc`, `vllm:num_requests_running/waiting` (vllm/v1/metrics/loggers.py); ZMQ KV events `BlockStored/BlockRemoved/AllBlocksCleared` (vllm/distributed/kv_events.py) | per-replica cache hit counters, KV utilisation (excluding evictable blocks), queue depth; exact block residency only via ZMQ events | counters are per engine and reset on restart; events need a ZMQ subscriber and token-block hashing identical to the engine's |
| SGLang | `sglang:cached_tokens_total` and request gauges (srt/observability/metrics_collector.py); KV events publisher (srt/managers/scheduler_components/kv_events_publisher.py); router cache_aware policy (sgl-router) | cached-token counters, queue; events for residency | radix-tree state is internal; router keeps an approximate tree of its own |
| NVIDIA Dynamo | kv_router (lib/llm/src/kv_router: publisher, shared_cache, prefill_router) | engine KV events aggregated into a radix index; cost = cached prefill blocks + load | requires Dynamo's event plane |
| llm-d inference scheduler | pkg/kvcache (indexer, kvblock) | precise prefix scorer from engine events | Kubernetes-native; event ingestion required |
| LMCache / Mooncake | KV offload and transfer layers | cache in CPU/remote tiers; not a routing signal by itself | needs engine integration |
| Hosted APIs | response usage: OpenAI `prompt_tokens_details.cached_tokens`, Anthropic `cache_read_input_tokens`, Gemini `cachedContentTokenCount` | per-request observed cached tokens | billing discount, not physical GPU state |

Conclusion: without engine events, a gateway can observe (a) per-request cached tokens in responses, (b)
per-replica counters and queue gauges from bounded scraping, (c) restarts as counters going backwards. It cannot see
which blocks are resident. Baton models exactly these levels (report 04) and does not claim more.
