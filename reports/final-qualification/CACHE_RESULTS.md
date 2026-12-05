# Cache qualification — Phase F

Design frozen in `reports/ascension/08_…` §4, extended with Bifrost and a
tenant-isolation test. Raw: `raw/phaseF_cache.jsonl`; summary
`raw/phaseF_summary.json`; script `raw/scripts/cache.py`.

- Per pair: a unique ~2,475-token prefix (fresh UUID first, so no prefix is
  shared with any earlier request), one **cold** request, then one **warm**
  request with identical bytes. Streaming, `max_tokens 24`, temperature 0.
- Cache evidence from vLLM itself: `vllm:prefix_cache_hits_total` and
  `…queries_total` read before and after every request (requests strictly
  sequential, nothing else on the GPU). The per-response `cached_tokens` field
  was absent in all 240 responses (vLLM 0.34.0 does not populate it by
  default), so it was not used.
- n = 30 pairs per arm; arm order shuffled per pair (seed 20261205).

## Prefix-cache causality

| Arm | Pairs | Cold TTFT p50 (p10–p90) ms | Warm TTFT p50 (p10–p90) ms | Cold hit tokens | Warm hit / queried tokens | Cold = warm text |
|---|---|---|---|---|---|---|
| Direct | 30 | 1025 (1021–1029) | 49.5 (46.7–52.2) | 0 | 2432 / 2477 (98.2%) | 30/30 |
| Baton | 30 | 1026 (1022–1032) | 50.5 (49.8–54.5) | 0 | 2432 / 2477 (98.2%) | 30/30 |
| Bifrost | 30 | 1027 (1021–1031) | 51.8 (50.0–54.5) | 0 | 2432 / 2478 (98.2%) | 30/30 |
| LiteLLM | 30 | 1049 (1041–1057) | 72.7 (66.4–85.8) | 0 | 2432 / 2478 (98.2%) | 30/30 |

- Every arm gets the **same** cache hits: 2,432 of ~2,477 prompt tokens on the
  warm request (the 16-token-block boundary leaves the tail uncached), 0 on the
  cold one. The cache benefit (~975 ms TTFT saved) is vLLM's, identical
  through every gateway.
- Baton's warm TTFT is +1.0 ms over Direct, inside Direct's own p10–p90 spread
  (5.5 ms). Bifrost +2.3 ms. LiteLLM +23 ms.
- Outputs are byte-identical cold vs warm in every arm (30/30): prefix caching
  did not change results.

**Conclusion:** Baton adds no caching of its own and takes none away. Any
claim that Baton improves cache hit rate or cache latency on a single replica
is **not supported**. (The earlier "warm-latency advantage" was one sample per
arm with fixed order; it is withdrawn, as already recorded in the corrected
baseline.)

## Tenant isolation (leakage check)

Tenant `q` sends a prefix that starts with a unique "secret" context; tenant
`t2` (different credential) then sends the same prefix; then `q` again.
10 trials per configuration.

| Baton config | Other tenant's hit tokens | Other tenant's TTFT p50 | Owner's warm hit tokens | Owner warm TTFT p50 |
|---|---|---|---|---|
| default (no isolation) | **2432 / 2477** | **50 ms** | 2432 | 50 ms |
| `backend.cache_isolation: tenant` | **0 / 2476** | 1028 ms (cold) | 2432 | 50 ms |

- **Default configuration leaks a timing signal across tenants.** Another
  tenant who sends the same prefix gets a ~20× faster first token, which
  reveals that the prefix was recently processed. This is vLLM behaviour (a
  shared prefix cache) and applies equally to Direct, LiteLLM and Bifrost; no
  response content crosses tenants.
- **`cache_isolation: tenant` closes it:** Baton adds a per-tenant HMAC
  `cache_salt`; the other tenant gets 0 hits and cold latency, and the owner
  still gets full reuse. This is a qualified Baton capability on vLLM 0.34.0.
- Correctness: responses were identical across tenants and configurations
  (10/10, 10/10).

## Not tested

Two-replica cache-aware routing (only one GPU was available). Baton has no
consumer of vLLM KV events, so no routing claim is made.
