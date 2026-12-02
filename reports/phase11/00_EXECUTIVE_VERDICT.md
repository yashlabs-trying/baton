# Phase 11 — Executive verdict

**Branch:** `feature/phase11-adaptive-inference-intelligence` (12 commits on a baseline snapshot commit `3c363a7` of `baton-qual6-masi-live-2026-12-02.zip`). **GPU spend: 0. Paid services: 0.**

## What changed, in one paragraph

The production MASI activation defect is fixed and verified against live Phase 10.7 bytes. Baton can now (opt-in) read the session headers that Claude Code, Codex and OpenCode already send; keep ~121 bytes of bounded state per session; report observed-vs-estimated context accounting anchored on the backend's own token counts; detect when a client breaks its own cached prefix; place requests across interchangeable replicas with a cache-and-load cost model; isolate tenants inside a shared vLLM prefix cache with `cache_salt`; and count every physical upstream dispatch while removing a nested retry that doubled failing requests. Two further pre-existing defects were found and fixed (non-streaming turns recorded 0 tokens in session budgets; `go test` rewrote frozen Phase 7 evidence). No dependency was added; production code grew 7.2%.

## Evidence classes

| Capability | Class | Key evidence |
|---|---|---|
| MASI production binding fix | IMPLEMENTED AND LOCALLY VERIFIED | Unmodified production profile: abstain 16/16 → applied 16/16; outbound bytes byte-identical to live Arm E and Arm F on 16/16 (`evidence/masi_binding_replay_*.jsonl`) |
| Agent-native session identity | IMPLEMENTED AND LOCALLY VERIFIED | `phase11_session_test.go` |
| Session context accounting | IMPLEMENTED AND LOCALLY VERIFIED | Replay on 354 real vLLM-counted requests: MAE 54.2% (byte heuristic) → 8.5% (anchored) → 2.75% (calibrated, n=29) |
| Prefix-break detection | IMPLEMENTED AND LOCALLY VERIFIED (mechanism) | usefulness needs real agent traces |
| Replica pool, cache_load placement | IMPLEMENTED — REAL INFERENCE VERIFICATION REQUIRED | **Simulated** 7 scenarios × 9 policies × 5 seeds |
| Tenant KV isolation (`cache_salt`) | IMPLEMENTED — REAL INFERENCE VERIFICATION REQUIRED | wire bytes verified locally; engine behaviour from vLLM source |
| Physical-attempt accounting / one retry layer | IMPLEMENTED AND LOCALLY VERIFIED | 6 → 3 physical requests per failing request |
| Cancellation | EXISTING — VERIFIED | upstream released p50 0.12–0.15 ms after disconnect |
| Non-streaming budget usage | IMPLEMENTED AND LOCALLY VERIFIED (defect fix) | failing test → passing |

## Headline numbers (with their labels)

- **Simulated** routing (4 replicas, agent sessions, shared 3k-token prefix): cache_load reaches 92–93% prefix reuse vs 44–53% for round-robin, least-loaded and random; at high load p95 latency 7.5 s vs 100–279 s; with one slow replica 13.6 s vs 67–849 s; pure session affinity collapses under skew (p95 41.8 s vs 9.2 s). On cache-unfriendly unique prompts round-robin has slightly better p95 TTFT (0.55 s vs 0.81 s). These are model outputs, not GPU measurements.
- Placement decision: ~100–160 ns, 0 allocations. Session state: ~121 B/session, hard-capped. Context hook: ~1.2% of request CPU.
- Ordinary-path allocations unchanged on every pre-existing benchmark; timing differences are within this VM's noise.

## Verdicts

Research depth PASS WITH CONDITIONS · Architecture simplicity PASS · Cache intelligence PASS WITH CONDITIONS · Routing intelligence EXPERIMENTAL · Context intelligence PASS WITH CONDITIONS · Model intelligence INCONCLUSIVE · Computational waste reduction PASS WITH CONDITIONS · Reliability PASS · Security PASS WITH CONDITIONS · Gateway performance PASS WITH CONDITIONS · Real inference readiness BLOCKED (no GPU authorized; plan prepared) · Competitive readiness INCONCLUSIVE.

## What is not proven

No GPU result exists for routing, isolation or the production MASI profile. No LiteLLM comparison was run. The 30–50% cost and 1.5–3× speed ambitions are **not** claimed. See `29_FINAL_PHASE11_VERDICT.md` and `27_FUTURE_GPU_QUALIFICATION_PLAN.md`.
