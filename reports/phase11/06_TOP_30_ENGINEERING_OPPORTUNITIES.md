# Ranked engineering opportunities (35)

Full fields (workloads, overhead, security risk, dependencies, testing cost, evidence pointer) are in `opportunity_ranking.json`. Ranks 1–10 are the Phase 11 selections and verified fixes; the rest are ranked by expected value per unit of risk.

## Inference waste taxonomy (with available evidence)

- **Gateway waste:** multi-pass JSON decoding (decode+IR ≈ 67% of handler CPU, profile); history re-decoded every turn (≈13 µs/KB, soak B); JSON-marshal of full history per persisted turn (code); schema compilation not visible in profiles.
- **Prefill waste:** cold re-prefill when sessions move between replicas (simulated 44–53% vs 92–93% reuse); client prefix breaks (detected, not measured on real traffic); cross-tenant sharing is a security issue, not waste.
- **Decode waste:** invalid tool arguments and escape failures (Phase 10.7 partitions; model-level).
- **Agent execution waste:** read-modify-write without reading (general partition); repeated calls (existing signals).
- **Reliability waste:** nested retries (6 → 3, local); cancellation (already correct); SDK retry amplification (Phase 10.6 header, existing).

No percentage of total inference waste is claimed: Phase 11 has no production traffic.

| # | Opportunity | Category | Expected benefit | Confidence | Complexity | Correctness risk | Before Phase 11 | Decision |
|---|---|---|---|---|---|---|---|---|
| 1 | Fix production MASI activation (ModelOverride vs ForwardsRawBody) | model/schema | MASI active on the frozen production profile | high | trivial | low | defect | **IMPLEMENTED AND LOCALLY VERIFIED** |
| 2 | Cache-aware replica placement (cost model + switch margin) | cache/routing | SIMULATED: 93% vs 44-53% prefix reuse and p95 latency 7.5 s vs 15-52 s (S1); 7.5 s vs 100-279 s at high load (S2) | medium (simulated) | medium | low (placement only) | absent (one backend per model) | **IMPLEMENTED - REAL INFERENCE VERIFICATION REQUIRED** |
| 3 | Agent-native session identity headers | session | session signals/affinity for unmodified Claude Code, Codex, OpenCode | high | trivial | low | only X-Baton-Session-Id | **IMPLEMENTED AND LOCALLY VERIFIED** |
| 4 | Session-calibrated context accounting | context | real-count MAE 2.75% calibrated / 8.5% anchored vs 54% byte heuristic | high (real vLLM counts) | low | none (advisory) | 16 B/token lower bound only | **IMPLEMENTED AND LOCALLY VERIFIED** |
| 5 | Client prefix-break detection (tools/system changed) | cache/prefix | surfaces client-side cache breaks (e.g. timestamps in system prompts) | medium | low | none (advisory) | absent | **IMPLEMENTED AND LOCALLY VERIFIED (mechanism); usefulness needs real traces** |
| 6 | Tenant KV-cache isolation via vLLM cache_salt | security/cache | no cross-tenant block sharing or timing leakage in shared engines | medium (vLLM source) | low | low | absent | **IMPLEMENTED - REAL INFERENCE VERIFICATION REQUIRED** |
| 7 | Unified physical-attempt accounting; one retry layer | waste/reliability | 6 -> 3 physical requests per failing request when both layers enabled | high (local) | low | low | attempts counted at gateway level only | **IMPLEMENTED AND LOCALLY VERIFIED** |
| 8 | Record usage for non-streaming native turns | budget | token budgets enforced for non-streaming | high | trivial | none | defect | **IMPLEMENTED AND LOCALLY VERIFIED** |
| 9 | Stop tests from rewriting frozen evidence | process | reproducible history | high | trivial | none | defect | **IMPLEMENTED** |
| 10 | Cancellation propagation | waste | upstream released 0.1-0.7 ms after disconnect | high (local) | - | - | existing | **EXISTING - VERIFIED, NO CHANGE** |
| 11 | Single-pass request decoding (strict scan + typed decode + per-message RawMessage reparse) | gateway waste | decode+IR ~67% of handler CPU on an 46 KB agent request | high (profile) | high | medium (strictness must be kept) | multi-pass | **PROMISING BUT UNIMPLEMENTED (P1 next)** |
| 12 | Incremental history reuse across turns (avoid re-decoding unchanged history) | gateway waste | prep latency grows ~13 us/KB (12.8 ms p50 at ~0.9 MB) | high (soak) | high | high | absent | **PROMISING BUT UNIMPLEMENTED** |
| 13 | Backend load telemetry (vLLM /metrics waiting/running, kv usage) with freshness bounds | routing | load view across multiple gateways and non-Baton traffic | medium | medium | low | absent | **PROMISING BUT UNIMPLEMENTED** |
| 14 | Engine KV-event residency index (ZMQ BlockStored/Removed) | cache | exact residency instead of estimated affinity | medium | high | medium | absent | **REJECTED FOR NOW (dependency, control-plane scope)** |
| 15 | Request upstream usage when a streaming client omits include_usage | context | observations for every streaming turn | medium | low | low (strip before client) | absent | **PROMISING BUT UNIMPLEMENTED** |
| 16 | Provider prompt-cache hint pass-through for universal providers (OpenAI prompt_cache_key, Anthropic cache_control) | provider caching | provider discounts and lower TTFT | medium (provider docs) | medium | medium (per-provider semantics) | dropped on translation | **PROMISING BUT UNIMPLEMENTED** |
| 17 | Use client prompt_cache_key as a routing key | routing | affinity without session headers | medium | low | low | rejected field | **PROMISING BUT UNIMPLEMENTED** |
| 18 | Restart/staleness detection from observed cached_tokens collapse | cache | invalidate affinity after silent engine restart | low | low | low | absent | **PROMISING BUT UNIMPLEMENTED** |
| 19 | Exact response caching | cache | - | - | - | high (stale/duplicate tool execution) | absent | **REJECTED** |
| 20 | Semantic response caching | cache | - | - | - | high | absent | **REJECTED** |
| 21 | Gateway LLM summarization/compaction | context | - | - | high | high | absent | **REJECTED** |
| 22 | Opt-in observation masking | context | paper: ~2x cost reduction vs raw agent in SWE-agent | medium (external) | medium | high (task-changing) | absent | **PROMISING BUT UNIMPLEMENTED (requires agent authorization + real evaluation; conflicts with prefix reuse unless masked from a fixed point)** |
| 23 | Heuristic tool-catalog reduction | context | - | - | - | high (recall) | absent | **REJECTED as default; client-authorized allowed_tools analog is PROMISING** |
| 24 | Compiled tool-schema cache | gateway waste | not visible in current profiles | low | medium | medium (stale policy) | per-request compile | **INCONCLUSIVE (not justified by profile)** |
| 25 | Model cascades / quality routing | routing | - | - | - | high (semantics) | absent | **REJECTED as default (future explicit policy)** |
| 26 | Loop / repeated-call diagnostics | waste | - | medium | - | - | existing (storage signals, MaxRepeatedCalls) | **EXISTING - NO CHANGE** |
| 27 | Adaptive output budget reduction | budget | - | - | - | high (silent quality change) | absent | **REJECTED** |
| 28 | Deadline-aware admission | admission | early 503 instead of doomed work | low | medium | medium | absent | **PROMISING BUT UNIMPLEMENTED** |
| 29 | Per-tenant fairness in placement load | admission | - | low | medium | low | per-tenant concurrency gate exists | **PROMISING BUT UNIMPLEMENTED** |
| 30 | Prefill/decode disaggregation, chunked prefill, continuous batching, RadixAttention | backend | - | - | - | - | n/a | **NOT A GATEWAY MECHANISM** |
| 31 | MASI applicability classifier | model | - | low | high | high | absent | **REJECTED NOW (floor-limited evidence)** |
| 32 | Corrective regeneration by default | waste | unproven | low | - | - | disabled by default | **KEEP DISABLED** |
| 33 | Prompt compression (LLMLingua-style) | context | - | - | - | high | absent | **REJECTED** |
| 34 | Backend-enforced structured decoding instead of validate-and-retry | model | fewer invalid calls | low | medium | medium (interacts with MASI evidence) | absent | **FUTURE RESEARCH** |
| 35 | fasthttp/sonic-style hot path (as Bifrost) | gateway waste | unknown | low | high | medium | net/http + encoding/json | **INCONCLUSIVE (benchmark before adopting)** |
