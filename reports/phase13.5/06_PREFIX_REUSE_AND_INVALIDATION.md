# Prefix reuse and invalidation

Reuse is credited only when all hold: the session is known; tools and leading system text are unchanged and the
conversation only grew (existing fingerprint); the previous turn completed on the replica within the warm horizon;
the replica's restart epoch is unchanged.

Invalidation events:
- Restart: a monotonic engine counter decreasing between scrapes bumps the replica epoch; a replica recovering
  after a transport failure also bumps it. Evidence from an older epoch is void.
- Staleness: confidence decays to zero over the warm horizon; telemetry older than 3 intervals is ignored.
- Eviction: observed cached tokens below half of the expected reuse mark the entry evicted (confidence 0.25) until a
  later turn observes at least half again.
- Prefix change, edited or shortened history, tool-catalog change: the fingerprint no longer matches, so evidence is
  unknown. Partial reuse after edits is not estimated: that needs engine block hashes (KV events).
- Isolation: entries are keyed by tenant-scoped session identity and model; nothing crosses tenants.

Branching and repeated structured observations are not recognised beyond the monotonic-growth test; recognising them
needs token-block identity from the engine (prepared, report 20).
