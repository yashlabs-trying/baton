# Backend telemetry and routing

Telemetry (optional): one `/metrics` scrape per replica per interval (2 s), 1 MiB response bound, parsed for vLLM and
SGLang metric names; data older than 3 intervals is ignored; a missing or failing endpoint never affects forwarding.
No per-request network calls.

Policy `routing.policy: expected_completion` scores each replica as backlog (local placements, or the fresh
telemetry backlog when larger, which includes other gateways' load, in uncached prompt tokens plus decode) plus this
request's work: warm cost on the evidence-backed replica, cold cost elsewhere. O(replicas) arithmetic, no solver.

SIMULATED qualification (tools/phase13_5/cachesim drives the production `Pool.Select` and `AssessReuse` against
simulated replicas; mean of 3 seeds). E = Phase 11 cache_load, H0 = expected_completion without telemetry,
H = with telemetry:

| scenario | hit E | hit H | p95 TTFT E | p95 TTFT H0 | p95 TTFT H | p95 lat E | p95 lat H |
|---|---:|---:|---:|---:|---:|---:|---:|
| S1_agent_sessions_moderate_load | 93.0% | 93.1% | 0.41s | 0.41s | 0.41s | 7.45s | 7.44s |
| S2_agent_sessions_high_load | 92.6% | 92.5% | 0.52s | 0.53s | 0.53s | 7.50s | 7.52s |
| S3_heterogeneous_one_slow_replica | 92.9% | 92.9% | 0.81s | 0.77s | 0.77s | 13.75s | 13.85s |
| S4_adversarial_hot_parallel_sessions | 91.4% | 92.0% | 3.79s | 3.69s | 3.65s | 9.00s | 9.05s |
| S5_replica_restart_cache_flush | 93.0% | 92.9% | 0.42s | 0.42s | 0.43s | 7.44s | 7.45s |
| S6_cache_unfriendly_unique_prompts | 0.0% | 0.0% | 0.82s | 0.82s | 0.83s | 7.78s | 7.77s |
| S7_small_cache_pressure | 49.1% | 49.2% | 26.36s | 23.96s | 25.94s | 30.94s | 30.60s |
| S8_two_gateways_high_load | 92.7% | 92.6% | 0.50s | 0.52s | 0.50s | 7.50s | 7.51s |
| S9_stale_telemetry_after_300s | 92.6% | 92.6% | 0.52s | 0.53s | 0.53s | 7.50s | 7.49s |
| S10_four_tenants_distinct_prefixes | 92.6% | 92.7% | 0.53s | 0.51s | 0.51s | 7.47s | 7.46s |
| S11_two_gateways_one_slow_replica | 93.0% | 93.0% | 0.80s | 0.81s | 0.77s | 14.60s | 14.30s |
| S12_shared_fleet_external_load_on_r0 | 92.8% | 92.8% | 2.29s | 2.18s | 1.57s | 7.81s | 7.62s |
| S13_shared_fleet_external_load_stale_telemetry | 92.8% | 93.0% | 2.29s | 2.18s | 1.82s | 7.81s | 7.70s |

Reading: expected_completion matches cache_load where the gateway sees all load (most scenarios). It helps when load
is invisible to local accounting (shared fleet with external load: S12) and under cache pressure without telemetry
(S7). Its main contribution is correctness of what Baton claims (evidence levels, restart invalidation), not a large
simulated latency gain. Round-robin and session affinity are far worse under load and with a slow replica (full
table in evidence/cachesim_summary.txt). Nothing here is a GPU measurement.
