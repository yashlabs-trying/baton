# Backend awareness and recovery

- Capabilities: per-backend capability flags (native tool parsing, structured output, usage, cancellation) gate
  execution paths; MASI applies only when the request is forwarded raw to the bound runtime
  (`applySchemaIntelligence` checks adapter, raw body, forwarder and backend name).
- Runtime identity on route change: pool replicas share one configuration (`Pool.ForwardsRawBody` requires all
  replicas to agree), so a failover within a pool keeps the identity the MASI decision was bound to. A request routed
  to a different backend abstains. Verified by inspection; no code change in Phase 13.
- One attempt budget across regeneration and transport retries (Phase 11).
- Phase 13 additions on this pillar: the body-bytes budget (admission by memory, not only by request count), and
  413 rejection of oversized declared lengths before reading.
- Not done: startup probe of backend `max_model_len` (no live backend available; OPP-30).
