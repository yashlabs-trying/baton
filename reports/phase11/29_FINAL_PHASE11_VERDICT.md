# Final Phase 11 verdict

## Verdicts

| Area | Verdict | Basis |
|---|---|---|
| Research depth | PASS WITH CONDITIONS | source-level for vLLM, SGLang router, Dynamo, llm-d, production-stack, LiteLLM, OpenCode, Codex; superficial for LMCache, Mooncake, Kong; TensorRT-LLM not inspected |
| Architecture simplicity | PASS | one hook, one bounded table, pool implements `Backend`; +7.2% production code; 0 dependencies |
| Cache intelligence | PASS WITH CONDITIONS | prefix-break detection, tenant salts, placement; no GPU evidence |
| Routing intelligence | EXPERIMENTAL | simulation only |
| Context intelligence | PASS WITH CONDITIONS | 2.75% / 8.5% MAE on real counts; advisory only |
| Model intelligence | INCONCLUSIVE | production MASI path fixed; no new model evidence |
| Computational waste reduction | PASS WITH CONDITIONS | nested retries removed (6 → 3); budgets fixed; real savings unmeasured |
| Reliability | PASS | 770 tests pass under `-race`; cancellation verified; failover within one budget |
| Security | PASS WITH CONDITIONS | tenant isolation needs engine confirmation |
| Gateway performance | PASS WITH CONDITIONS | ordinary allocations unchanged; timing within VM noise; decode cost remains the main hotspot |
| Real inference readiness | BLOCKED | no GPU authorized; plan prepared |
| Competitive readiness | INCONCLUSIVE | no competitive measurement this phase |

## 69 — What was discovered

1. **Five largest sources of waste in Baton's reach:** (a) cold re-prefill when sessions are not placed where their KV lives (simulated 44–53% vs 92–93% reuse); (b) duplicate JSON decoding (~67% of handler CPU on agent requests); (c) re-decoding unchanged history every turn (~13 µs/KB); (d) nested retries (2× physical requests in the failure case); (e) client-side prefix breaks, now detectable but not yet measured on real traffic.
2. **Five external architectural opportunities:** cost-model placement (Dynamo/Preble); hysteresis on affinity switches (SGLang); engine-salted cache partitioning (vLLM `cache_salt`); agent-native session headers (OpenCode/Codex/Claude Code; Dynamo normalizes them); bounded router-side indexes (llm-d).
3. **What to learn from vLLM/SGLang/Dynamo/llm-d:** prefix reuse is a placement problem at fleet level; affinity must be soft; residency is best observed from the engine; load is measured in tokens of work, not requests; state must be bounded.
4. **Achievable without changing the engine:** byte-stable prefixes, session-aware placement, tenant salts, accurate-enough context accounting from engine-reported counts, single-layer retries, prompt cancellation.
5. **Not realistic at the gateway:** KV block management, eviction, RadixAttention, continuous batching, chunked prefill, prefill/decode disaggregation, KV transfer.
6. **Already existed:** cancellation propagation, transactional tool calls, original-contract enforcement, repeated-call signals, SDK retry suppression header, concurrency gates.
7. **Unnecessarily complex:** none removed; the decode path is the costliest part (multi-pass). The bounded-load guard introduced early this phase was replaced by a simpler and better cost rule.
8. **Rejected:** response caching (exact and semantic), gateway summarization/compression, model cascades by default, heuristic tool pruning, adaptive output budgets, MASI classifier, KV-event subscription for now (report 06).

## 70 — What was built

9. **MASI defect resolved?** Yes. Production profile: applied 16/16, byte-identical to live Arm E/F on 16/16.
10. **New capabilities:** agent session identity; bounded session state; session-calibrated context accounting and signals; prefix-break detection; replica pool with cache_load placement; tenant KV isolation; physical-attempt accounting; single retry layer. Fixes: MASI binding, non-streaming budget usage, evidence-rewriting test.
11. **Code paths:** `backend/openai.go` (ForwardsRawBody, salt), `backend/{pool,cachesalt,tenant,transport}.go`, `affinity/*`, `gateway/{execution,gateway,protocol_http,stream,nonstream}.go`, `controlplane/config.go`, `cmd/gateway/main.go`.
12. **Computation eliminated:** re-prefill on cold replicas (simulated); duplicate physical requests on transport failure (3 of 6 locally); MASI's model-facing change now actually reaches production (its effect on failures is the Phase 10.7 result).
13. **State:** per session ~121 B in a hard-capped table; per replica two atomics and a cooldown timestamp; per tenant one memoized salt.
14. **New dependencies:** none.
15. **Production code size:** +1,486 lines (+7.2%).
16. **One lifecycle?** Yes (report 07).
17. **Independently disableable?** Yes, except attempt accounting (always on, one atomic add) and the single-retry rule.
18. **Without telemetry or identity:** prefix-group keys, labeled heuristics, cold costs, fail-open (report 19).

## 71 — Caching intelligence

19. **Prefix stability:** forwards client bytes when no rewrite is needed (now including the production profile); MASI is a deterministic splice; the salt is the last member and constant per tenant; prefix hashes detect client breaks.
20. **Cache affinity estimate:** last replica of the session (observed placement), else rendezvous owner; warm cost = input added since the last observed turn.
21. **Observed:** backend `prompt_tokens`, `cached_tokens`, placement, failures.
22. **Estimated:** residency, warm/cold cost, in-flight load, token counts between observations.
23. **Locality vs queue:** `load_i + cost_i` with a 1,024-token switch margin; warm-but-busy loses to cold-and-idle when the queue difference exceeds the cached savings.
24. **Stale knowledge:** idle TTL on session entries; failures trigger cooldown; prefix-change and cached-token signals; silent restarts are not detected (backlog).
25. **Backend restarts:** surfaced as failures → cooldown → sessions move; simulated S5 shows recovery.
26. **Memory cost:** ~121 B/session; replicas O(1); salts O(tenants).
27. **Tenant isolation:** tenant-HMAC session keys, tenant-scoped prefix-group keys, and engine-level `cache_salt`.
28. **Verified locally:** byte-level behaviour, bounds, cost, the cost model's decisions; simulated reuse/latency.
29. **Needs GPU:** real reuse, TTFT, isolation enforcement, net benefit.

## 72 — Agent intelligence and efficiency

30. **New model-specific behaviour:** none newly measured; failure classes re-analyzed.
31. **General/escape zeros:** general = read-modify-write failure (writes without reading, drops `name`); escape = literal-backslash errors in both arms; not harness or verifier defects.
32. **Can evidence identify when MASI is useful?** Only descriptively (Qwen2.5-7B-AWQ, vLLM 0.10.2, hermes, multi-line string fields under root `additionalProperties:false`).
33. **Deterministically detectable:** invalid/duplicate-key arguments, schema violations, truncation, repeated identical calls, transport/overload, cancellation, client prefix breaks, context pressure (estimated).
34. **Preventable:** delivery of invalid calls, cross-tenant cache sharing, duplicated retries, wasted work after cancellation.
35. **Need agent/model changes:** read-before-write reasoning, escape handling, undeclared tool names.
36. **Unnecessary attempts eliminated:** 3 of 6 physical requests per failing request in the nested-retry configuration (local); production frequency unknown.
37. **Token savings measured:** none on real inference.
38. **Hypothetical GPU savings:** all routing reuse gains (simulated).
39. **Growing context:** accounted and signalled, never rewritten.
40. **Harm to legitimate execution?** None observed; with unique prompts cache_load is slightly worse than round-robin on TTFT (simulated).

## 73 — Performance and competitive position

41. **Ordinary requests slower?** Not measurably: identical allocations; timing within noise.
42. **Cache-aware routing cost:** ~0.1–0.16 µs per decision.
43. **Session tracking cost:** ~0.35 µs per update, ~121 B per session.
44. **Context accounting cost:** ~1.2% of request CPU (~9 µs on a 46 KB request).
45. **Optimized schema processing cost:** not changed this phase; MASI applied path ~85–91 µs vs ~51–55 µs disabled on this machine.
46. **Memory vs sessions:** linear up to the cap, then flat.
47. **Overload behaviour:** gates return 503 with `Retry-After`; pool load returns to zero; cooldown and fail-open.
48. **Where Baton demonstrably beats LiteLLM:** nothing newly measured.
49. **Where LiteLLM is better:** provider prompt-cache handling; strategy breadth.
50. **Unproven:** every GPU-level and cost claim; competitive superiority; MASI generalization.
51. **Exceptional rather than competitive:** verified fleet-level cache reuse with transactional tool safety in one lightweight Go process, plus single-pass decoding so the gateway's own cost stays flat as agent contexts grow.
52. **Smallest milestones before the championship:** (1) the 2-replica GPU qualification (report 27); (2) single-pass decoding; (3) LiteLLM reversal arms; (4) calibrated replacement partitions; (5) re-run on original modules.
