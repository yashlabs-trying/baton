# 17 Cache residency and backend awareness

**Observed:**
- vLLM `/metrics` prefix-cache query and hit counters, from 13.6.
- Every arm queried about 1,190 tokens and hit 1,184 on repeat.
- Usage `cached_tokens` was 0 in every vLLM 0.10.2 response, so per-request usage gives no cache evidence. Only the counter deltas are actual observations.

**Estimated:** Phase 13.5's placement evidence levels (placement 0.50, observed 0.85, telemetry 0.95). Two-replica routing has still never been tested live.

**KV-event residency: designed, not implemented.**
- vLLM can publish `BlockStored`, `BlockRemoved` and `AllBlocksCleared` events over ZMQ, with replay and a high-water mark past which events are dropped.
- A safe consumer would need: a bounded per-replica block-hash set; sequence or epoch checks that mark a replica's state *unknown* on gaps; reset on `AllBlocksCleared` or restart; and fallback to the existing estimates.
- Go has no ZMQ consumer in the module's current dependencies. Adding one is a new dependency, which this phase did not authorize.

**Reusable-prefix estimate:**
- On 13.6, 39% of prompt tokens are the stable tools block plus system prompt, all reusable when bytes are preserved.
- Baton preserves them in transparent and recover modes.
- Always-on MASI also preserves them across turns, but the prefix differs from other clients'.

**Re-evaluation after failover:**
- A replay is a new physical attempt through the shared transport.
- With replicas, the pool's existing per-attempt selection applies.
- MASI recovery re-checks backend identity before applying (`masiRecover` abstains on a backend or runtime mismatch).
