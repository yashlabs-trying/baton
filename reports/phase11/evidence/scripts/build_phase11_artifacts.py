#!/usr/bin/env python3
"""Builds reports/phase11/*.json(l) machine-readable artifacts from the
Phase 11 evidence files. Run from the repository root:

    python3 -I reports/phase11/evidence/scripts/build_phase11_artifacts.py
"""
import collections
import hashlib
import json
import os
import statistics as st

R = "reports/phase11"
E = R + "/evidence"


def jl(path):
    with open(path) as f:
        return [json.loads(l) for l in f if l.strip()]


def dump(name, obj):
    with open(os.path.join(R, name), "w") as f:
        json.dump(obj, f, indent=1, sort_keys=False)
        f.write("\n")


def dumpl(name, rows):
    with open(os.path.join(R, name), "w") as f:
        for r in rows:
            f.write(json.dumps(r) + "\n")


def sha(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        h.update(f.read())
    return h.hexdigest()


# ------------------------------------------------------------ research
commits = {}
for line in open(E + "/research_source_commits.txt"):
    p = line.split()
    if len(p) >= 3:
        commits[p[0]] = {"commit": p[1], "date": p[2], "license": " ".join(p[3:]).replace("LICENSE ", "").replace("LICENSE-APACHE ", "")}

def src(key, repo, files, algorithm, structures, runtime, evidence, limits, applicability, baton):
    c = commits.get(key, {})
    return {"repository": repo, "commit": c.get("commit"), "commit_date": c.get("date"), "license": c.get("license"),
            "files_examined": files, "algorithm": algorithm, "data_structures": structures, "runtime_requirements": runtime,
            "measured_evidence": evidence, "known_limitations": limits, "applicability_to_baton": applicability,
            "baton_comparable_mechanism": baton}

sources = [
    src("vllm", "vllm-project/vllm", ["vllm/v1/core/kv_cache_utils.py (hash_block_tokens, generate_block_hash_extra_keys, FreeKVCacheBlockQueue)",
        "vllm/v1/core/kv_cache_manager.py (get_computed_blocks, prefix_cache_stats)", "vllm/entrypoints/openai/chat_completion/protocol.py (cache_salt)",
        "vllm/entrypoints/openai/chat_completion/serving.py (prompt_tokens_details.cached_tokens)", "vllm/v1/metrics/loggers.py (num_requests_waiting, kv_cache_usage_perc, prefix_cache_queries/hits)",
        "vllm/distributed/kv_events.py (BlockStored/BlockRemoved/AllBlocksCleared, ZmqEventPublisher)", "vllm/entrypoints/openai/chat_completion/api_router.py (@with_cancellation)"],
        "Automatic prefix caching: chained per-block hashes (parent hash, block token ids, extra keys incl. cache_salt on block 0, LoRA, multimodal); free-block LRU queue",
        "doubly linked free-block queue; block-hash -> block map", "GPU engine", "not reproduced here (published claims only)",
        "cache scope is per engine instance; cached_tokens reported only with enable_prompt_tokens_details",
        "gateway cannot change caching but can: keep prefixes byte-stable, place sessions on the engine holding their blocks, isolate tenants with cache_salt, read cached_tokens/metrics",
        "Phase 11: cache_salt per tenant; reads cached_tokens; KV events not consumed"),
    src("sglang", "sgl-project/sglang (sgl-router)", ["sgl-router/src/policies/cache_aware.rs", "sgl-router/src/config/types.rs (AffinityConfig defaults)", "sgl-router/src/policies/sticky.rs", "python/sglang/srt/mem_cache/radix_cache.py"],
        "RadixAttention (radix tree KV reuse); router: soft cache affinity from an indexer, pressure guard (abs 1024 tokens, rel 1.5), cache_switch_margin_tokens 1024, min matched tokens 1024, power-of-two fallback, sticky sessions with idle eviction",
        "radix tree; per-worker load; sticky store with sweeper", "Rust router + engines", "not reproduced", "indexer requires engine integration",
        "switch-margin hysteresis and pressure-guard ideas adopted in Baton cache_load", "Phase 11 cache_load (cost model + switch margin)"),
    src("dynamo", "ai-dynamo/dynamo", ["lib/router/scheduler/src/selector/reference.rs (DefaultWorkerScorer)", "lib/router/scheduler/src/config.rs", "lib/llm/src/kv_router/*"],
        "KV router cost (logit) = prefill load (uncached blocks) - overlap credit (decays with prefill backlog) + decode blocks + active-request weight; softmax temperature",
        "global KV index from engine events; per-worker load", "NATS/etcd-style control plane, engine KV events", "not reproduced", "requires engine event publishing and a control plane",
        "cost-model form adopted (queue + uncached prefill); event-driven residency not adopted", "Phase 11 cache_load uses a gateway-local estimate; no events"),
    src("llmd-sched", "llm-d/llm-d-inference-scheduler (llm-d-router)", ["pkg/epp/framework/plugins/scheduling/scorer/prefix/plugin.go", "pkg/epp/framework/plugins/requesthandling/dataproducer/approximateprefix/types.go",
        "pkg/epp/framework/plugins/scheduling/scorer/loadaware/load_aware.go", "config/charts/routerlib/templates/_config.yaml (weights queue 2, kv-util 2, prefix 3)"],
        "weighted scorers (queue, kv-cache utilization, prefix) + picker; approximate prefix index of 64-token blocks, LRU capacity 31,250 blocks per server",
        "per-server LRU block-hash index", "Kubernetes Gateway API / Envoy ext-proc EPP", "not reproduced", "tokenizes requests; Kubernetes-centric",
        "bounded per-server index is the right shape; Baton avoids per-block state by using session-level affinity", "Phase 11 bounded session table (~121 B/session)"),
    src("giex", "kubernetes-sigs/gateway-api-inference-extension", ["pkg/epp (endpoint picker)", "site-src guides"], "InferencePool + endpoint picker extension", "", "Kubernetes", "not reproduced", "", "reference architecture", "none"),
    src("prodstack", "vllm-project/production-stack", ["src/vllm_router/routers/routing_logic.py (SessionRouter, KvawareRouter, PrefixAwareRouter)", "src/vllm_router/prefix/hashtrie.py"],
        "session routing via consistent hash ring; prefix-aware routing via 128-char xxhash chunk trie, longest match, random among ties, least-inflight below a minimum",
        "HashTrie without eviction", "Python router", "not reproduced", "trie has no eviction (unbounded); matched prefixes ignore load",
        "SIMULATED comparator D: herding onto one replica when all sessions share a system prefix", "Baton uses bounded state and a load term"),
    src("lmcache", "LMCache/LMCache", ["README", "integration layout"], "KV offload/sharing across engines (CacheGen/CacheBlend research lineage)", "", "engine connector", "not reproduced", "engine-side", "backend mechanism; gateway can only route", "none"),
    src("mooncake", "kvcache-ai/Mooncake", ["README", "layout"], "KVCache-centric disaggregated serving (transfer engine, store)", "", "RDMA cluster", "not reproduced", "infrastructure-level", "not a gateway mechanism", "none"),
    src("tgi", "huggingface/text-generation-inference", ["README (maintenance mode notice)"], "", "", "", "", "README states maintenance mode", "low relevance for new work", "none"),
    src("litellm", "BerriAI/litellm (v1.113.0)", ["litellm/router_strategy/*", "litellm/router_utils/pre_call_checks/prompt_caching_deployment_check.py", "litellm/utils.py get_prompt_cache_min_tokens", "litellm/router_rust/"],
        "router strategies: simple-shuffle, least-busy, lowest latency/cost/tpm; prompt-caching deployment check pins cache_control prompts to a deployment; per-model cache minimums",
        "in-memory/Redis caches", "Python proxy (now with a Rust router component)", "not reproduced in Phase 11",
        "no token-load cost model in examined strategies", "provider prompt-cache awareness is ahead of Baton (Baton has none for universal providers)", "Baton: none for providers"),
    src("bifrost", "maximhq/bifrost", ["core/schemas/provider.go (DefaultMaxRetries=0)", "core/bifrost.go (weighted key rotation)", "plugins/semanticcache", "plugins/routing (complexity routing)", "core/go.mod (fasthttp, sonic)"],
        "Go gateway: weighted key pools, retries default 0, semantic cache plugin, LLM-classified complexity routing", "", "Go", "not reproduced", "semantic cache and LLM classifiers are out of Baton's scope by design", "fasthttp/sonic hot path worth benchmarking against", "none"),
    src("envoy-aigw", "envoyproxy/ai-gateway", ["api/v1beta1/ai_gateway_route.go (InferencePool backend refs)"], "Envoy-based gateway delegating endpoint picking to GIEX EPP", "", "Envoy + Kubernetes", "", "", "endpoint picking is external", "none"),
    src("portkey", "Portkey-AI/gateway", ["src/handlers/handlerUtils.ts (retry attempts, on_status_codes)"], "retries on configured status codes; fallback/loadbalance targets", "", "TypeScript", "", "", "", "none"),
    src("opencode", "sst/opencode", ["packages/core/src/session/model-request.ts (x-session-affinity, X-Session-Id, x-opencode-session-id headers)", "packages/ai/src/protocols/shared.ts (prompt_cache_key derivation, 64-char clamp)", "packages/ai/src/protocols/openai-chat.ts (prompt_cache_key off by default for strict providers)"],
        "sends session headers on every request; prompt_cache_key only where the provider allows it", "", "", "", "", "Baton can read the session headers without agent changes", "Phase 11 sessions.agent_headers"),
    src("codex", "openai/codex", ["codex-rs/codex-api/src/requests/headers.rs (session-id, thread-id)", "codex-rs/core/src/client.rs (prompt_cache_key)"], "session-id/thread-id headers; prompt_cache_key in Responses requests", "", "", "", "", "header-based session identity", "Phase 11 sessions.agent_headers"),
    src("mini-swe", "SWE-agent/mini-swe-agent", ["layout"], "minimal bash-only agent", "", "", "", "", "workload reference", "none"),
    src("swe-agent", "SWE-agent/SWE-agent", ["layout"], "ACI agent; history processors", "", "", "", "", "observation masking implemented here in JetBrains study", "none"),
    src("openhands", "All-Hands-AI/OpenHands", ["layout"], "LLM summarization condensers", "", "", "", "", "summarization is an agent-side choice", "none"),
    src("aider", "Aider-AI/aider", ["layout"], "repo map; prompt caching flag", "", "", "", "", "", "none"),
    src("complexity-trap", "JetBrains-Research/the-complexity-trap", ["README"], "observation masking vs LLM summarization in SWE-agent", "", "", "paper: masking halves cost vs raw agent while matching summarization solve rate (SWE-bench Verified)", "SWE-agent scaffold only", "advisory-only for a gateway; masking must be agent-authorized", "none (not implemented)"),
]
papers = [
    {"title": "Efficient Memory Management for Large Language Model Serving with PagedAttention", "venue": "SOSP 2023", "id": "arXiv:2309.06180", "use": "KV block model"},
    {"title": "SGLang: Efficient Execution of Structured Language Model Programs (RadixAttention)", "venue": "NeurIPS 2024", "id": "arXiv:2312.07104", "use": "prefix reuse"},
    {"title": "Preble: Efficient Distributed Prompt Scheduling for LLM Serving", "venue": "ICLR 2025", "id": "arXiv:2407.00023", "use": "co-optimizing prefix reuse and load (E2)"},
    {"title": "Mooncake: A KVCache-centric Disaggregated Architecture for LLM Serving", "venue": "FAST 2025", "id": "arXiv:2407.00079", "use": "backend-only mechanism"},
    {"title": "Consistent Hashing with Bounded Loads", "venue": "SODA 2018", "id": "arXiv:1608.01350", "use": "affinity with capacity bounds"},
    {"title": "Auditing Prompt Caching in Language Model APIs", "venue": "ICML 2025", "id": "arXiv:2502.07776", "use": "cross-user cache timing leakage -> tenant isolation"},
    {"title": "The Complexity Trap: Simple Observation Masking Is as Efficient as LLM Summarization for Agent Context Management", "venue": "NeurIPS 2025 DL4C workshop", "id": "arXiv:2508.21433", "use": "context management evidence"},
    {"title": "Don't Break the Cache: An Evaluation of Prompt Caching for Long-Horizon Agentic Tasks", "venue": "preprint 2026", "id": "arXiv:2601.06007", "use": "prefix stability and cache boundary evidence"},
    {"title": "The Power of Two Choices in Randomized Load Balancing", "venue": "IEEE TPDS 2001 (Mitzenmacher)", "id": "", "use": "load-balancing baseline"},
]
provider_docs = [
    {"provider": "OpenAI", "url": "https://developers.openai.com/api/docs/guides/prompt-caching", "facts": "automatic; 1,024-token minimum (strict for GPT-5.6+; 1,024-2,048 for earlier models); prompt_cache_key; prompt_cache_retention in_memory|24h; cached_tokens in usage.prompt_tokens_details", "retrieved": "2026-12-02"},
    {"provider": "Anthropic", "url": "https://platform.claude.com/docs/en/build-with-claude/prompt-caching", "facts": "cache_control (block-level or top-level automatic); 5m default TTL, 1h option; writes 1.25x/2x, reads 0.1x base input; 20-block lookback; model-specific minimums", "retrieved": "2026-12-02"},
    {"provider": "Google Gemini", "url": "https://ai.google.dev/gemini-api/docs/caching", "facts": "implicit caching on 2.5+ models; minimum 2,048 (2.5) to 4,096 (3.x) tokens; explicit cachedContents with TTL (default 1h)", "retrieved": "2026-12-02"},
    {"provider": "Claude Code (client)", "url": "https://code.claude.com/docs/en/llm-gateway", "facts": "X-Claude-Code-Session-Id header on API requests for proxy session aggregation", "retrieved": "2026-12-02"},
    {"provider": "NVIDIA Dynamo (session ids)", "url": "https://docs.nvidia.com/dynamo/agents/session-i-ds", "facts": "maps x-claude-code-session-id, Codex session-id, OpenCode x-session-id to a session id", "retrieved": "2026-12-02"},
]
dump("source_research_manifest.json", {"generated": "phase11", "note": "Repositories are shallow clones at the recorded commits; 'not reproduced' means no measurement was made in Phase 11.", "repositories": sources, "papers": papers, "provider_documentation": provider_docs})

# --------------------------------------------------------- opportunities
O = []
def opp(i, title, cat, benefit, conf, workloads, cx, overhead, corr, sec, deps, test, status, decision, evidence):
    O.append({"rank": i, "title": title, "category": cat, "expected_benefit": benefit, "evidence_confidence": conf, "affected_workloads": workloads,
              "implementation_complexity": cx, "runtime_overhead": overhead, "correctness_risk": corr, "security_risk": sec, "dependencies": deps,
              "testing_cost": test, "baton_status_before_phase11": status, "phase11_decision": decision, "evidence": evidence})
opp(1, "Fix production MASI activation (ModelOverride vs ForwardsRawBody)", "model/schema", "MASI active on the frozen production profile", "high", "Qwen2.5-7B-AWQ vLLM 0.10.2 tool agents", "trivial", "none", "low", "none", "none", "low", "defect", "IMPLEMENTED AND LOCALLY VERIFIED", "masi_binding_replay before 0/16 -> after 16/16 byte-equal live Arm E/F")
opp(2, "Cache-aware replica placement (cost model + switch margin)", "cache/routing", "SIMULATED: 93% vs 44-53% prefix reuse and p95 latency 7.5 s vs 15-52 s (S1); 7.5 s vs 100-279 s at high load (S2)", "medium (simulated)", "multi-replica self-hosted engines", "medium", "~100-160 ns/decision, 0 allocs", "low (placement only)", "low", "none", "high", "absent (one backend per model)", "IMPLEMENTED - REAL INFERENCE VERIFICATION REQUIRED", "cache_routing_results.jsonl")
opp(3, "Agent-native session identity headers", "session", "session signals/affinity for unmodified Claude Code, Codex, OpenCode", "high", "all agent clients", "trivial", "one header lookup", "low", "low (tenant-scoped HMAC)", "none", "low", "only X-Baton-Session-Id", "IMPLEMENTED AND LOCALLY VERIFIED", "phase11_session_test.go")
opp(4, "Session-calibrated context accounting", "context", "real-count MAE 2.75% calibrated / 8.5% anchored vs 54% byte heuristic", "high (real vLLM counts)", "long agent sessions", "low", "~1% of request CPU", "none (advisory)", "none", "none", "medium", "16 B/token lower bound only", "IMPLEMENTED AND LOCALLY VERIFIED", "context_accounting_results.jsonl")
opp(5, "Client prefix-break detection (tools/system changed)", "cache/prefix", "surfaces client-side cache breaks (e.g. timestamps in system prompts)", "medium", "agents with dynamic system prompts", "low", "negligible", "none (advisory)", "none", "none", "low", "absent", "IMPLEMENTED AND LOCALLY VERIFIED (mechanism); usefulness needs real traces", "TestContextEstimateCalibratesFromBackendUsage")
opp(6, "Tenant KV-cache isolation via vLLM cache_salt", "security/cache", "no cross-tenant block sharing or timing leakage in shared engines", "medium (vLLM source)", "multi-tenant shared engines", "low", "one body copy when enabled", "low", "reduces risk", "vLLM with cache_salt support", "medium", "absent", "IMPLEMENTED - REAL INFERENCE VERIFICATION REQUIRED", "TestTenantCacheIsolationEndToEnd")
opp(7, "Unified physical-attempt accounting; one retry layer", "waste/reliability", "6 -> 3 physical requests per failing request when both layers enabled", "high (local)", "deployments with max_retries>0 and regeneration", "low", "one atomic add per dispatch", "low", "none", "none", "low", "attempts counted at gateway level only", "IMPLEMENTED AND LOCALLY VERIFIED", "TestTransportFailureIsNotRetriedByTwoLayers")
opp(8, "Record usage for non-streaming native turns", "budget", "token budgets enforced for non-streaming", "high", "budgeted sessions", "trivial", "none", "none", "none", "none", "low", "defect", "IMPLEMENTED AND LOCALLY VERIFIED", "TestNonStreamingTurnRecordsBackendUsage")
opp(9, "Stop tests from rewriting frozen evidence", "process", "reproducible history", "high", "-", "trivial", "none", "none", "none", "none", "low", "defect", "IMPLEMENTED", "conformance_test.go")
opp(10, "Cancellation propagation", "waste", "upstream released 0.1-0.7 ms after disconnect", "high (local)", "all", "-", "-", "-", "-", "-", "low", "existing", "EXISTING - VERIFIED, NO CHANGE", "cancellation_samples.jsonl")
opp(11, "Single-pass request decoding (strict scan + typed decode + per-message RawMessage reparse)", "gateway waste", "decode+IR ~67% of handler CPU on an 46 KB agent request", "high (profile)", "all", "high", "reduces", "medium (strictness must be kept)", "medium", "none", "high", "multi-pass", "PROMISING BUT UNIMPLEMENTED (P1 next)", "pprof in report 17")
opp(12, "Incremental history reuse across turns (avoid re-decoding unchanged history)", "gateway waste", "prep latency grows ~13 us/KB (12.8 ms p50 at ~0.9 MB)", "high (soak)", "long sessions", "high", "state per session", "high", "medium", "none", "high", "absent", "PROMISING BUT UNIMPLEMENTED", "session_resource_results.jsonl scenario B")
opp(13, "Backend load telemetry (vLLM /metrics waiting/running, kv usage) with freshness bounds", "routing", "load view across multiple gateways and non-Baton traffic", "medium", "multi-gateway", "medium", "async poll", "low", "low", "none", "medium", "absent", "PROMISING BUT UNIMPLEMENTED", "vllm/v1/metrics/loggers.py")
opp(14, "Engine KV-event residency index (ZMQ BlockStored/Removed)", "cache", "exact residency instead of estimated affinity", "medium", "large fleets", "high", "subscription + index", "medium", "low", "ZMQ client", "high", "absent", "REJECTED FOR NOW (dependency, control-plane scope)", "vllm/distributed/kv_events.py")
opp(15, "Request upstream usage when a streaming client omits include_usage", "context", "observations for every streaming turn", "medium", "streaming clients without usage", "low", "none", "low (strip before client)", "none", "none", "medium", "absent", "PROMISING BUT UNIMPLEMENTED", "-")
opp(16, "Provider prompt-cache hint pass-through for universal providers (OpenAI prompt_cache_key, Anthropic cache_control)", "provider caching", "provider discounts and lower TTFT", "medium (provider docs)", "hosted providers", "medium", "none", "medium (per-provider semantics)", "low", "none", "high", "dropped on translation", "PROMISING BUT UNIMPLEMENTED", "probe: prompt_cache_key rejected on Chat; cache_control dropped Anthropic->OpenAI")
opp(17, "Use client prompt_cache_key as a routing key", "routing", "affinity without session headers", "medium", "OpenAI-style clients", "low", "none", "low", "low", "none", "low", "rejected field", "PROMISING BUT UNIMPLEMENTED", "opencode/codex source")
opp(18, "Restart/staleness detection from observed cached_tokens collapse", "cache", "invalidate affinity after silent engine restart", "low", "self-hosted", "low", "none", "low", "none", "none", "medium", "absent", "PROMISING BUT UNIMPLEMENTED", "-")
opp(19, "Exact response caching", "cache", "-", "-", "-", "-", "-", "high (stale/duplicate tool execution)", "medium", "-", "-", "absent", "REJECTED", "agents need fresh output")
opp(20, "Semantic response caching", "cache", "-", "-", "-", "-", "-", "high", "high", "embedding model", "-", "absent", "REJECTED", "never replay executable tool calls")
opp(21, "Gateway LLM summarization/compaction", "context", "-", "-", "-", "high", "second model", "high", "medium", "LLM", "high", "absent", "REJECTED", "adds an LLM to the gateway")
opp(22, "Opt-in observation masking", "context", "paper: ~2x cost reduction vs raw agent in SWE-agent", "medium (external)", "SWE-style agents", "medium", "low", "high (task-changing)", "low", "none", "high", "absent", "PROMISING BUT UNIMPLEMENTED (requires agent authorization + real evaluation; conflicts with prefix reuse unless masked from a fixed point)", "arXiv:2508.21433")
opp(23, "Heuristic tool-catalog reduction", "context", "-", "-", "-", "-", "-", "high (recall)", "low", "-", "-", "absent", "REJECTED as default; client-authorized allowed_tools analog is PROMISING", "spec section 31")
opp(24, "Compiled tool-schema cache", "gateway waste", "not visible in current profiles", "low", "tool-heavy", "medium", "memory", "medium (stale policy)", "low", "none", "medium", "per-request compile", "INCONCLUSIVE (not justified by profile)", "pprof: schema compile not in top frames")
opp(25, "Model cascades / quality routing", "routing", "-", "-", "-", "-", "-", "high (semantics)", "low", "-", "-", "absent", "REJECTED as default (future explicit policy)", "spec section 41")
opp(26, "Loop / repeated-call diagnostics", "waste", "-", "medium", "agents", "-", "-", "-", "-", "-", "-", "existing (storage signals, MaxRepeatedCalls)", "EXISTING - NO CHANGE", "storage.RecordTurn signals")
opp(27, "Adaptive output budget reduction", "budget", "-", "-", "-", "-", "-", "high (silent quality change)", "-", "-", "-", "absent", "REJECTED", "spec section 37")
opp(28, "Deadline-aware admission", "admission", "early 503 instead of doomed work", "low", "overloaded fleets", "medium", "low", "medium", "low", "telemetry (13)", "medium", "absent", "PROMISING BUT UNIMPLEMENTED", "-")
opp(29, "Per-tenant fairness in placement load", "admission", "-", "low", "multi-tenant", "medium", "low", "low", "low", "none", "medium", "per-tenant concurrency gate exists", "PROMISING BUT UNIMPLEMENTED", "-")
opp(30, "Prefill/decode disaggregation, chunked prefill, continuous batching, RadixAttention", "backend", "-", "-", "-", "-", "-", "-", "-", "engine", "-", "n/a", "NOT A GATEWAY MECHANISM", "vLLM/SGLang/Dynamo")
opp(31, "MASI applicability classifier", "model", "-", "low", "-", "high", "-", "high", "-", "-", "high", "absent", "REJECTED NOW (floor-limited evidence)", "floor_limited_failure_classes.json")
opp(32, "Corrective regeneration by default", "waste", "unproven", "low", "-", "-", "extra inference", "-", "-", "-", "-", "disabled by default", "KEEP DISABLED", "Phase 10.7 regeneration_results")
opp(33, "Prompt compression (LLMLingua-style)", "context", "-", "-", "-", "-", "second model", "high", "-", "-", "-", "absent", "REJECTED", "changes the task")
opp(34, "Backend-enforced structured decoding instead of validate-and-retry", "model", "fewer invalid calls", "low", "tool agents", "medium", "engine", "medium (interacts with MASI evidence)", "low", "engine", "high", "absent", "FUTURE RESEARCH", "-")
opp(35, "fasthttp/sonic-style hot path (as Bifrost)", "gateway waste", "unknown", "low", "all", "high", "-", "medium", "medium", "new deps", "high", "net/http + encoding/json", "INCONCLUSIVE (benchmark before adopting)", "bifrost go.mod")
dump("opportunity_ranking.json", {"opportunities": O})

# -------------------------------------------------------- architecture
decisions = [
    {"id": "AD-1", "decision": "Fix MASI binding in ForwardsRawBody (identity unchanged, override == requested model forwards raw)", "alternatives": ["empty backend_model in production profile", "rewrite model field in raw bytes"], "why": "smallest change; does not broaden eligibility to alias requests", "evidence": "masi_binding_replay"},
    {"id": "AD-2", "decision": "Replica Pool implements backend.Backend", "alternatives": ["new routing stage before backend", "external router"], "why": "single lifecycle unchanged; MASI/attempt loop/validation untouched", "evidence": "TestPoolKeepsMASIActive"},
    {"id": "AD-3", "decision": "Placement once at admission (Place), pinned for all attempts while healthy", "alternatives": ["select per dispatch"], "why": "retries reuse the same cache; headers report true placement", "evidence": "TestPoolPinnedPlacementUsedUntilUnhealthy"},
    {"id": "AD-4", "decision": "Affinity target = last replica of session else rendezvous owner; cost model with switch margin", "alternatives": ["bounded-load guard on total tokens (rejected after simulation)", "pure affinity", "prefix trie"], "why": "simulation: guard on total tokens spilled warm sessions; pure affinity collapses under skew", "evidence": "cache_routing_results.jsonl"},
    {"id": "AD-5", "decision": "Bounded sharded LRU of fixed-size entries; no prompt text", "alternatives": ["map without bound", "per-block index"], "why": "~121 B/session, 0 allocs steady state, hard cap", "evidence": "TestTableMemoryPerEntry, soak C"},
    {"id": "AD-6", "decision": "Token estimates are affine and anchored on backend counts, always labeled", "alternatives": ["tokenizer in gateway", "proportional scaling (rejected)"], "why": "no tokenizer dependency; 2.75% MAE when calibrated on real counts", "evidence": "context_accounting_results.jsonl"},
    {"id": "AD-7", "decision": "cache_salt appended as last member after MASI", "alternatives": ["prepend", "re-encode"], "why": "model-facing bytes unchanged; per-tenant prefix reuse kept", "evidence": "TestTenantCacheIsolationEndToEnd"},
    {"id": "AD-8", "decision": "Exactly one layer retries transport failures", "alternatives": ["shared retry budget object"], "why": "smallest change removing multiplication", "evidence": "phase11_attempts_test.go"},
    {"id": "AD-9", "decision": "All Phase 11 behaviour off by default", "alternatives": [], "why": "transparent fast path; explicit operator opt-in", "evidence": "TestExecutionSignalsOffByDefault, TestAgentSessionHeadersOffByDefault"},
]
dump("architecture_decisions.json", {"decisions": decisions})

# ---------------------------------------------------- candidate & commits
head = open(E + "/commit_log.tsv").readline().split("\t")[0]
dump("candidate_manifest.json", {
    "branch": "feature/phase11-adaptive-inference-intelligence", "baseline_commit_local": "3c363a7",
    "baseline_source": "baton-qual6-masi-live-2026-12-02.zip (no git history in archive)", "head_commit_local": head,
    "historical_ids_not_available_in_archive": ["31b8a5e (production code candidate)", "ff891ed (frozen tag)", "phase10.7.1-secure-preflight"],
    "worktrees_preserved": "no Windows worktrees were reachable from this sandbox; historical candidates untouched",
    "toolchain": "go1.24.7 linux/amd64", "machine": "2 vCPU Intel Xeon @ 2.30GHz (shared VM), 7 GiB RAM",
    "test_environment_note": "proxy.golang.org, gopkg.in, golang.org and modernc.org were unreachable. A local, uncommitted -modfile overlay used GitHub clones of yaml.v3 v3.0.1 and x/sys v0.22.0 (both verified against go.sum h1 hashes) and a test-only shim registering ncruces/go-sqlite3 v0.25.0 under the 'sqlite' driver name in place of modernc.org/sqlite. go.mod/go.sum are unchanged; production builds use the original modules.",
    "go_mod_changed": False})
mech = {"fix(backend)": "M0 MASI binding", "test: stop": "test hygiene", "fix(gateway)": "budget usage defect", "feat(sessions)": "M1 agent session identity",
        "feat(affinity)": "shared state primitive", "feat(backend): replica": "M2 replica pool", "feat(gateway): session": "M3 context signals + placement",
        "feat(security)": "M4 tenant cache isolation", "feat(reliability)": "M5 attempt accounting", "feat(routing)": "M2 cost model", "test(phase11)": "verification tooling"}
cm = []
for line in open(E + "/commit_log.tsv"):
    h, s = line.rstrip("\n").split("\t", 1)
    tag = next((v for k, v in mech.items() if s.startswith(k)), "")
    cm.append({"commit": h, "subject": s, "mechanism": tag})
dump("commit_manifest.json", {"commits": list(reversed(cm))})

# ---------------------------------------------------- copied jsonl
for name in ["cache_routing_results.jsonl", "context_accounting_results.jsonl", "session_resource_results.jsonl", "performance_samples.jsonl"]:
    dumpl(name, jl(E + "/" + name))

# ---------------------------------------------------- inference waste
waste = []
for r in jl(E + "/masi_binding_replay_before.jsonl"):
    waste.append({"kind": "masi_binding", "phase": "before_fix", **r})
for r in jl(E + "/masi_binding_replay_after.jsonl"):
    waste.append({"kind": "masi_binding", "phase": "after_fix", **r})
waste.append({"kind": "nested_retry", "phase": "before_fix", "physical_requests_per_failing_request": 6, "config": "max_retries=2, regeneration max_attempts=1, upstream always 503", "label": "local"})
waste.append({"kind": "nested_retry", "phase": "after_fix", "physical_requests_per_failing_request": 3, "config": "same", "label": "local"})
waste.append({"kind": "pool_failover", "physical_attempts": 2, "gateway_attempts": 2, "label": "local"})
for r in jl(E + "/cancellation_samples.jsonl"):
    waste.append({"kind": "cancellation_release", **r})
dumpl("inference_waste_results.jsonl", waste)

# ---------------------------------------------------- ablation
cells = collections.defaultdict(list)
for r in jl(E + "/cache_routing_results.jsonl"):
    cells[(r["scenario"], r["policy"])].append(r)
abl = []
for (sc, pol), rs in sorted(cells.items()):
    def m(k):
        v = [x[k] for x in rs if x.get(k) is not None]
        return {"mean": st.mean(v), "sd": st.pstdev(v)} if v else None
    abl.append({"label": "simulated", "scenario": sc, "policy": pol, "seeds": len(rs), "hit_ratio": m("simulated_hit_ratio"),
                "computed_prefill_tokens": m("computed_prefill_tokens"), "mean_latency_s": m("mean_latency_s"), "p95_latency_s": m("p95_latency_s"),
                "p95_ttft_s": m("p95_ttft_s"), "deadline_misses": m("deadline_misses"), "goodput_per_s": m("goodput_within_deadline_per_s"),
                "prefill_imbalance": m("prefill_busy_max_over_mean"), "select_ns_p50": m("select_ns_p50"), "select_ns_p99": m("select_ns_p99")})
dump("ablation_results.json", {"label": "SIMULATED - not a GPU measurement", "cells": abl,
     "mechanism_ablation_local": [
         {"mechanism": "context observe off vs on", "cpu_share_of_request": "~1.2% (pprof)", "allocs_delta": "+14 allocs/op, +2.7 KB/op (headers)"},
         {"mechanism": "pool off vs 3 replicas", "bench": "BenchmarkP11_AgentLong_Pool3 vs ContextOff", "result": "within run-to-run noise on this VM"},
         {"mechanism": "MASI fix", "result": "abstain 16/16 -> applied 16/16"},
         {"mechanism": "single retry layer", "result": "6 -> 3 physical requests"}]})

# ---------------------------------------------------- security
sec_tests = [
    ("cross-tenant KV sharing in shared vLLM", "TestTenantCacheIsolationEndToEnd, TestCacheSaltOnRawAndRebuiltBodies", "pass (local wire bytes); engine enforcement verified from vLLM source only"),
    ("client-controlled cache_salt while isolation on", "TestCacheIsolationConfigGuards", "pass (rejected at config load)"),
    ("weak / missing salt key", "TestCacheIsolationConfigGuards", "pass"),
    ("session id aliasing across tenants (agent headers)", "TestAgentSessionHeadersResolveIdentity", "pass"),
    ("credential headers as session identity", "TestSessionHeaderConfigRejectsCredentialHeaders", "pass"),
    ("invalid session id values", "TestAgentSessionHeadersResolveIdentity", "pass"),
    ("prefix-group keys tenant scoped", "TestShapeAndKeys", "pass"),
    ("unbounded session state", "TestTableBoundedLRU, soak C (200k sessions, cap 4096)", "pass"),
    ("route change reusing transformed body on incompatible backend", "TestPoolForwardsRawBodyRequiresAllReplicas", "pass (pool forwards raw only if every replica would)"),
    ("down/stale replica selection", "TestPoolCooldownAndFailOpen", "pass"),
    ("MASI alias requests not broadened", "TestMASIAbstainsWhenModelRewriteRequired", "pass"),
    ("client RawBody mutation", "TestCacheSaltOnRawAndRebuiltBodies", "pass"),
]
dump("security_results.json", {"results": [{"threat": a, "tests": b, "result": c} for a, b, c in sec_tests],
     "open_items": ["cache_salt enforcement must be confirmed on the target vLLM version (GPU run)", "anonymous tenant (auth disabled) shares one salt by definition", "timing side channels within a tenant remain by design"]})

# ---------------------------------------------------- regression
dump("regression_results.json", {"head": {"tests_pass": 770, "tests_skip": 7, "packages_pass": 15, "race": True},
     "baseline": {"tests_pass": 731, "tests_skip": 6, "race": False}, "go_vet": "clean", "gofmt": "clean for changed files (pre-existing gofmt drift in internal/compat/proto_*.go untouched)",
     "binary_bytes": {"baseline": 12726564, "head": 12792100, "note": "-trimpath -s -w, local module overlay"},
     "production_loc": {"baseline": 20774, "head": 22260}, "test_loc": {"baseline": 9074, "head": 10904}, "new_dependencies": 0})

# ---------------------------------------------------- scorecard
dump("competitive_scorecard.json", {"basis": "source inspection at recorded commits; no new competitive measurements in Phase 11",
  "rows": [
    {"capability": "cache-aware replica placement with load term", "baton": "yes (simulated evidence)", "litellm": "no token-load cost model in examined strategies; provider prompt-cache deployment pinning", "sglang_router": "yes", "dynamo": "yes (KV events)", "llm_d": "yes (scorers)"},
    {"capability": "agent session headers", "baton": "yes (opt-in)", "litellm": "not examined", "dynamo": "yes"},
    {"capability": "tenant KV-cache isolation (cache_salt)", "baton": "yes (opt-in)", "litellm": "not found in examined code", "others": "not examined"},
    {"capability": "provider prompt-cache hints", "baton": "no", "litellm": "yes"},
    {"capability": "transactional tool-call validation", "baton": "yes (pre-existing)", "litellm": "no equivalent examined"},
    {"capability": "gateway latency / memory vs LiteLLM", "baton": "historical only (Phase 6-9); NOT re-measured", "litellm": "-"}]})

# ---------------------------------------------------- hypotheses, GPU plan, verdict
dump("frozen_future_hypotheses.json", {"hypotheses": [
    {"id": "H11-1", "statement": "On 2+ identical vLLM replicas serving multi-turn agent sessions, cache_load yields higher vllm:prefix_cache_hits/queries and lower p95 TTFT than round_robin and least_loaded at matched offered load.", "primary_metric": "prefix cache hit ratio from vLLM metrics; p95 TTFT", "falsified_if": "hit ratio difference < 10 points or p95 TTFT not lower"},
    {"id": "H11-2", "statement": "Under a skewed load (hot parallel sessions), cache_load has lower p95 latency than pure session affinity.", "primary_metric": "p95 end-to-end latency"},
    {"id": "H11-3", "statement": "With cache_isolation=tenant, two tenants sending identical prefixes show no cross-tenant cached_tokens while same-tenant repeats do.", "primary_metric": "usage.prompt_tokens_details.cached_tokens"},
    {"id": "H11-4", "statement": "Session-calibrated estimates stay within 5% MAE of vLLM prompt_tokens on 20+ turn sessions.", "primary_metric": "absolute percentage error"},
    {"id": "H11-5", "statement": "The production MASI profile (backend_model set) reproduces Arm E 15/16 on the historical partition.", "primary_metric": "verified successes"}]})
dump("future_gpu_qualification_manifest.json", {"status": "PREPARED - NOT AUTHORIZED - NOT EXECUTED",
  "smallest_meaningful_experiment": {"replicas": 2, "gpu": "2x same-class 16-24 GB GPUs (e.g. RTX 2000 Ada 16 GB as in Phase 10.7, or L4)", "model": "Qwen2.5-7B-Instruct-AWQ, weights revision pinned", "engine": "vLLM pinned version with --enable-prefix-caching and --enable-prompt-tokens-details", "duration_hours": "3-4",
     "arms": ["single replica caching off", "single replica caching on", "2 replicas round_robin", "2 replicas least_loaded", "2 replicas session", "2 replicas cache_load"],
     "matched": "same model, engine version, cache settings and replica capacity across routing arms; gateway gets no credit for enabling engine caching",
     "workload": "replayed agent traces (OpenCode-style sessions, 10-50 turns) at 2 offered loads + hot-session skew",
     "metrics": ["vllm:prefix_cache_queries/hits per replica", "cached_tokens per request", "TTFT, ITL, e2e p50/p95/p99", "queue time", "goodput within deadline", "GPU-seconds per verified success"],
     "also_run": ["H11-3 isolation probe", "H11-5 MASI production profile on historical 16", "H11-4 estimator on long sessions"]}})
dump("final_verdict.json", {"verdicts": {
    "research_depth": "PASS WITH CONDITIONS", "architecture_simplicity": "PASS", "cache_intelligence": "PASS WITH CONDITIONS",
    "routing_intelligence": "EXPERIMENTAL", "context_intelligence": "PASS WITH CONDITIONS", "model_intelligence": "INCONCLUSIVE",
    "computational_waste_reduction": "PASS WITH CONDITIONS", "reliability": "PASS", "security": "PASS WITH CONDITIONS",
    "gateway_performance": "PASS WITH CONDITIONS", "real_inference_readiness": "BLOCKED", "competitive_readiness": "INCONCLUSIVE"},
    "masi_production_defect_resolved": True, "gpu_spend": 0, "paid_services": 0})

# ---------------------------------------------------- SHA256SUMS
lines = []
for root, _, files in os.walk(R):
    for fn in sorted(files):
        p = os.path.join(root, fn)
        if fn == "SHA256SUMS":
            continue
        lines.append(f"{sha(p)}  {os.path.relpath(p, R)}")
with open(os.path.join(R, "SHA256SUMS"), "w") as f:
    f.write("\n".join(sorted(lines, key=lambda x: x.split('  ')[1])) + "\n")
print("artifacts written")
