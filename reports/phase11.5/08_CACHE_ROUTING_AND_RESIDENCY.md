# Cache routing and residency

Local simulator (`tools/phase11/routesim`, 315 rows, five seeds) is labeled SIMULATED. At S1 moderate load, cache_load and session affinity both reached ~93.1% hit ratio and p95 ~7.45 s; round-robin ~50% / ~38.2 s. At S7 small-cache pressure, cache_load reached ~43.5% / p95 ~40.4 s; round-robin ~22.3% / ~110.2 s; session affinity ~37.2%.

These are model outputs, not GPU measurements. The simulator's fixed block size, serialized prefill, cache capacity and arrival assumptions materially affect absolute values; cache_load is directionally supported, not proven in production.
