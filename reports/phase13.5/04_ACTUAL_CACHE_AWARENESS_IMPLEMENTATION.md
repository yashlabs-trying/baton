# Cache awareness implementation

Commits b06e874 and 2d1b12e (internal/affinity/evidence.go, internal/backend/telemetry.go, internal/backend/pool.go).

Evidence hierarchy (`affinity.AssessReuse`), smallest representation the backends support:

| level | meaning | confidence weight |
|---|---|---|
| unknown | no usable state: new session, prefix changed, restart epoch differs, older than warm horizon (10 m) | 0 |
| placement | previous turn ran on this replica in its current epoch; residency assumed | 0.50 |
| observed | the backend reported cached prompt tokens for that turn | 0.85 |
| telemetry | observed, plus a fresh scrape (same epoch) with KV utilisation below 0.85 | 0.95 |

Confidence decays linearly over the warm horizon, is capped at 0.25 after a suspected eviction (observed cached
tokens below half of the expected reuse) and halved at KV utilisation of 0.95 or more. Estimates are never reported
as observations: `X-Baton-Cache-Evidence` and `baton_cache_evidence_total{level}` expose the level.

State reused: the existing per-session affinity entry gains the replica epoch, observed cached tokens and an
eviction flag (fixed-size fields; bounded LRU unchanged). No prompts are stored; prefix identity is the existing
fingerprint (tools, leading system text, monotonic growth). Per-replica state: one parsed scrape and the previous
one. No external service; telemetry is optional (`routing.telemetry.enabled`, default off).

Design correction found by qualification: scaling the routing credit by confidence lost caches in every simulated
scenario, so valid evidence credits the whole previous prompt (as Phase 11 did) and invalid evidence voids it.
Confidence is reported, not routed on.
