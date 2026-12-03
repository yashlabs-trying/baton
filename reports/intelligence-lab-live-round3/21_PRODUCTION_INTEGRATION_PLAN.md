# Production integration plan

No production code changed. If later authorized:
- Add a catalog-index/selector behind explicit config and a recall guard.
- Reuse existing request lifecycle and validation; do not create a second transport.
- Bound index memory by tenant/catalog version; invalidate on catalog change.
- Instrument selector CPU, memory, selected-tool count, restore counts and outcome.
- Add a safe fallback to full catalog.
- Keep guided generation separate and off by default.
- Require tests for duplicate names, stale catalogs, unauthorized tools, dependency cycles and restoration.
- Gate on sealed qualification; no rollout before that.
