# Routing simulation (SIMULATED)

`tools/phase11/routesim` drives the production `backend.Pool` selection against simulated replicas: block-level
prefix caches (16-token blocks, chained hashes, LRU), a serialized prefill engine, and decode slots. It compares
Baton's policy with comparator policies on identical agent-session traces. Every row is labeled simulated. Nothing
here is a GPU measurement. Phase 13 did not change routing code; this run re-establishes the Phase 11 result on the
candidate build. Means over seeds:

| scenario | policy | seeds | sim. hit ratio | mean TTFT s | p95 latency s | goodput/s | deadline misses |
|---|---:|---:|---:|---:|---:|---:|---:|
| S1_agent_sessions_moderate_load | A_round_robin | 3 | 0.528 | 3.43 | 15.40 | 1.94 | 0.0 |
| S1_agent_sessions_moderate_load | B2_least_tokens_baton | 3 | 0.544 | 2.88 | 13.26 | 1.94 | 0.0 |
| S1_agent_sessions_moderate_load | B_least_requests | 3 | 0.528 | 3.39 | 14.78 | 1.94 | 0.0 |
| S1_agent_sessions_moderate_load | C_session_affinity_baton | 3 | 0.930 | 0.24 | 7.46 | 1.94 | 0.0 |
| S1_agent_sessions_moderate_load | D_prefix_trie_no_load | 3 | 0.209 | 211.55 | 355.96 | 0.27 | 2993.0 |
| S1_agent_sessions_moderate_load | E0_cache_load_margin0 | 3 | 0.929 | 0.24 | 7.45 | 1.94 | 0.0 |
| S1_agent_sessions_moderate_load | E4_cache_load_margin4096 | 3 | 0.930 | 0.23 | 7.42 | 1.94 | 0.0 |
| S1_agent_sessions_moderate_load | E_cache_load_baton | 3 | 0.930 | 0.23 | 7.45 | 1.94 | 0.0 |
| S1_agent_sessions_moderate_load | G_random_litellm_shuffle | 3 | 0.480 | 6.70 | 32.19 | 1.92 | 26.0 |
| S2_agent_sessions_high_load | A_round_robin | 3 | 0.336 | 50.43 | 244.34 | 2.23 | 1750.7 |
| S2_agent_sessions_high_load | B2_least_tokens_baton | 3 | 0.267 | 43.48 | 94.72 | 1.92 | 2319.3 |
| S2_agent_sessions_high_load | B_least_requests | 3 | 0.267 | 44.40 | 97.55 | 1.89 | 2362.3 |
| S2_agent_sessions_high_load | C_session_affinity_baton | 3 | 0.885 | 2.47 | 26.55 | 3.15 | 104.3 |
| S2_agent_sessions_high_load | D_prefix_trie_no_load | 3 | 0.174 | 418.01 | 669.28 | 0.19 | 5417.3 |
| S2_agent_sessions_high_load | E0_cache_load_margin0 | 3 | 0.923 | 0.32 | 7.52 | 3.20 | 0.0 |
| S2_agent_sessions_high_load | E4_cache_load_margin4096 | 3 | 0.925 | 0.31 | 7.52 | 3.20 | 0.0 |
| S2_agent_sessions_high_load | E_cache_load_baton | 3 | 0.926 | 0.29 | 7.50 | 3.20 | 0.0 |
| S2_agent_sessions_high_load | G_random_litellm_shuffle | 3 | 0.317 | 53.57 | 204.58 | 2.13 | 1931.0 |
| S3_heterogeneous_one_slow_replica | A_round_robin | 3 | 0.428 | 125.37 | 809.55 | 1.83 | 966.0 |
| S3_heterogeneous_one_slow_replica | B2_least_tokens_baton | 3 | 0.417 | 16.26 | 48.61 | 2.27 | 169.3 |
| S3_heterogeneous_one_slow_replica | B_least_requests | 3 | 0.413 | 16.93 | 51.33 | 2.28 | 156.7 |
| S3_heterogeneous_one_slow_replica | C_session_affinity_baton | 3 | 0.872 | 8.75 | 85.71 | 2.21 | 284.3 |
| S3_heterogeneous_one_slow_replica | D_prefix_trie_no_load | 3 | 0.170 | 831.05 | 1340.03 | 0.10 | 4089.0 |
| S3_heterogeneous_one_slow_replica | E0_cache_load_margin0 | 3 | 0.928 | 0.30 | 13.94 | 2.37 | 0.0 |
| S3_heterogeneous_one_slow_replica | E4_cache_load_margin4096 | 3 | 0.930 | 0.30 | 14.55 | 2.37 | 0.0 |
| S3_heterogeneous_one_slow_replica | E_cache_load_baton | 3 | 0.929 | 0.31 | 13.75 | 2.37 | 0.0 |
| S3_heterogeneous_one_slow_replica | G_random_litellm_shuffle | 3 | 0.432 | 125.47 | 770.17 | 1.82 | 981.0 |
| S4_adversarial_hot_parallel_sessions | A_round_robin | 3 | 0.782 | 1.44 | 10.69 | 2.49 | 0.0 |
| S4_adversarial_hot_parallel_sessions | B2_least_tokens_baton | 3 | 0.783 | 1.51 | 10.85 | 2.49 | 0.0 |
| S4_adversarial_hot_parallel_sessions | B_least_requests | 3 | 0.791 | 1.41 | 10.47 | 2.49 | 0.0 |
| S4_adversarial_hot_parallel_sessions | C_session_affinity_baton | 3 | 0.930 | 1.61 | 11.05 | 2.49 | 0.0 |
| S4_adversarial_hot_parallel_sessions | D_prefix_trie_no_load | 3 | 0.214 | 291.40 | 489.07 | 0.26 | 4027.3 |
| S4_adversarial_hot_parallel_sessions | E0_cache_load_margin0 | 3 | 0.914 | 0.89 | 8.77 | 2.49 | 0.0 |
| S4_adversarial_hot_parallel_sessions | E4_cache_load_margin4096 | 3 | 0.920 | 0.92 | 8.75 | 2.49 | 0.0 |
| S4_adversarial_hot_parallel_sessions | E_cache_load_baton | 3 | 0.914 | 0.96 | 9.00 | 2.49 | 0.0 |
| S4_adversarial_hot_parallel_sessions | G_random_litellm_shuffle | 3 | 0.771 | 2.05 | 12.32 | 2.49 | 0.0 |
| S5_replica_restart_cache_flush | A_round_robin | 3 | 0.432 | 16.33 | 119.04 | 2.12 | 453.0 |
| S5_replica_restart_cache_flush | B2_least_tokens_baton | 3 | 0.450 | 7.66 | 24.34 | 2.37 | 0.0 |
| S5_replica_restart_cache_flush | B_least_requests | 3 | 0.445 | 8.01 | 25.26 | 2.37 | 0.0 |
| S5_replica_restart_cache_flush | C_session_affinity_baton | 3 | 0.928 | 0.27 | 7.49 | 2.37 | 0.0 |
| S5_replica_restart_cache_flush | D_prefix_trie_no_load | 3 | 0.314 | 115.66 | 265.70 | 0.81 | 2810.3 |
| S5_replica_restart_cache_flush | E0_cache_load_margin0 | 3 | 0.928 | 0.25 | 7.44 | 2.37 | 0.0 |
| S5_replica_restart_cache_flush | E4_cache_load_margin4096 | 3 | 0.930 | 0.24 | 7.46 | 2.37 | 0.0 |
| S5_replica_restart_cache_flush | E_cache_load_baton | 3 | 0.930 | 0.24 | 7.44 | 2.37 | 0.0 |
| S5_replica_restart_cache_flush | G_random_litellm_shuffle | 3 | 0.391 | 20.67 | 117.26 | 2.04 | 581.0 |
| S6_cache_unfriendly_unique_prompts | A_round_robin | 3 | 0.000 | 0.55 | 7.75 | 1.19 | 0.0 |
| S6_cache_unfriendly_unique_prompts | B2_least_tokens_baton | 3 | 0.000 | 0.58 | 7.77 | 1.19 | 0.0 |
| S6_cache_unfriendly_unique_prompts | B_least_requests | 3 | 0.000 | 0.58 | 7.77 | 1.19 | 0.0 |
| S6_cache_unfriendly_unique_prompts | C_session_affinity_baton | 3 | 0.000 | 0.60 | 7.79 | 1.19 | 0.0 |
| S6_cache_unfriendly_unique_prompts | D_prefix_trie_no_load | 3 | 0.000 | 0.57 | 7.77 | 1.19 | 0.0 |
| S6_cache_unfriendly_unique_prompts | E0_cache_load_margin0 | 3 | 0.000 | 0.58 | 7.77 | 1.19 | 0.0 |
| S6_cache_unfriendly_unique_prompts | E4_cache_load_margin4096 | 3 | 0.000 | 0.59 | 7.78 | 1.19 | 0.0 |
| S6_cache_unfriendly_unique_prompts | E_cache_load_baton | 3 | 0.000 | 0.58 | 7.78 | 1.19 | 0.0 |
| S6_cache_unfriendly_unique_prompts | G_random_litellm_shuffle | 3 | 0.000 | 0.60 | 7.81 | 1.19 | 0.0 |
| S7_small_cache_pressure | A_round_robin | 3 | 0.237 | 27.60 | 116.75 | 1.96 | 737.7 |
| S7_small_cache_pressure | B2_least_tokens_baton | 3 | 0.199 | 25.76 | 57.05 | 2.25 | 209.0 |
| S7_small_cache_pressure | B_least_requests | 3 | 0.205 | 25.52 | 58.38 | 2.26 | 200.7 |
| S7_small_cache_pressure | C_session_affinity_baton | 3 | 0.409 | 16.72 | 60.54 | 2.26 | 190.7 |
| S7_small_cache_pressure | D_prefix_trie_no_load | 3 | 0.157 | 294.15 | 474.29 | 0.20 | 3905.0 |
| S7_small_cache_pressure | E0_cache_load_margin0 | 3 | 0.482 | 8.84 | 33.06 | 2.37 | 0.0 |
| S7_small_cache_pressure | E4_cache_load_margin4096 | 3 | 0.473 | 9.42 | 34.11 | 2.37 | 0.0 |
| S7_small_cache_pressure | E_cache_load_baton | 3 | 0.491 | 8.17 | 30.94 | 2.37 | 0.0 |
| S7_small_cache_pressure | G_random_litellm_shuffle | 3 | 0.216 | 31.97 | 107.58 | 1.87 | 896.0 |
