# Cache-aware routing

## Mechanism

`backend.replicas` builds a `Pool` (implements `Backend`; shares the one `Transport`). Placement happens once in `prepare()` (`Pool.Place`) and is pinned for every attempt while the replica is healthy.

**Affinity target:** the replica that served the session's previous turn (from the bounded table), else the rendezvous-hash (HRW) owner of the session/prefix-group key. HRW is stateless, so independent Baton instances agree, and removing a replica moves only its keys (tested).

**cache_load score** (token units, estimated): `load_i + cost_i`, where `load_i` is new work (uncached prefill + reserved output) this gateway has in flight on replica *i*, and `cost_i` is this request's **warm cost** on the target (input added since the last backend-observed turn + reserved output) or **cold cost** elsewhere (estimated input + reserved output). The target is kept unless another replica is cheaper by more than `switch_margin_tokens` (default 1,024; SGLang uses the same default). Load is charged with the same warm/cold cost. This is the spec's "queue + uncached prefill" objective in token units; decode is charged as reserved output tokens.

**Health:** unreachable/429/502/503 cools a replica down (default 5 s); request errors do not. If every replica is cooling, the pool fails open.

**Policies kept for ablation:** `round_robin`, `least_loaded` (tokens), `session` (affinity only).

## Design iteration driven by the simulator

The first version used a bounded-load guard (`load ≤ 1.5·min + 4096` on *total* in-flight tokens). Simulation showed it spilled warm sessions at moderate load (75% simulated reuse vs 93% for pure affinity) because total tokens over-count cached work. It was replaced by the cost model (commit `feat(routing): cost-model placement…`).

## Cost

`Select` ~99 ns (2 replicas) / ~163 ns (8), 0 allocations (microbenchmark); in simulation p50 ~126–133 ns, p99 ~0.7–0.9 µs. No per-request probing.

## Observed vs estimated

| Signal | Status |
|---|---|
| last replica of the session | observed placement; residency is **estimated** |
| warm/cold cost | **estimated** from session-calibrated tokens |
| in-flight load | **estimated**, this gateway's own placements only |
| `cached_tokens` per turn | **observed** when the engine reports it (`baton_backend_cached_prompt_tokens_total{replica}`) |
| engine queue / KV usage | not consumed (backlog: async `/metrics` with freshness bounds) |

## Limitations

Single-gateway load view; no detection of a silent engine restart other than failures (affinity then points at a cold replica until the next turn moves it); no GPU evidence. Results: report 21.
