# Cache routing ablation — SIMULATED

**Every number in this report comes from `tools/phase11/routesim`, a discrete-event model. It is not a GPU measurement and must not be presented as one.** The simulator calls the production `Pool.Select`/`Charge` code with a simulated clock.

Model: 4 replicas; each with a 16-token-block LRU prefix cache (150k tokens; 40k in S7), chained block hashes, one serialized prefill engine at 6,000 tok/s and 8 decode slots at 40 tok/s. Agent sessions: shared 3,000-token system+tools prefix, 300-token task, 8–30 append-only turns (200–2,500-token observations, 60–300-token outputs), 1–3 s think time, Poisson arrivals over 1,800 s, 60 s deadline. Five seeds per cell (`cache_routing_results.jsonl`, aggregated in `ablation_results.json`).

Policies: A round-robin (= Baton's previous deployment behind an external round-robin Service, F) · B least active requests · B2 Baton least-loaded (tokens) · C Baton session affinity (no load term) · D prefix trie without load (modeled on production-stack's PrefixAwareRouter logic) · E Baton cache_load (default, margin 1,024) with E0/E4 margin variants · G random (LiteLLM simple-shuffle equivalent).

Scenarios include ones designed for affinity to lose: S3 (one replica at 40% speed), S4 (15% of sessions issue 8 parallel requests per turn under one key), S5 (replica 0 restarts at 600 s: cache flushed, 10 s down), S6 (unique prompts, no reuse), S7 (small caches).

```
== S1_agent_sessions_moderate_load (SIMULATED; mean over 5 seeds)
policy                        hit% prefillM  meanLat   p95Lat  p95TTFT    queue   miss  good/s  imbal
A_round_robin                50.0%    34.4M   10.58s   38.19s   33.46s    4.51s    106   1.952   1.08
B_least_requests             50.6%    34.1M    8.68s   16.35s   11.40s    2.59s      0   2.011   1.02
B2_least_tokens_baton        51.9%    33.1M    8.20s   14.94s    9.84s    2.19s      0   2.011   1.01
C_session_affinity_baton     93.1%     4.7M    4.76s    7.45s    0.41s    0.02s      0   2.011   1.14
D_prefix_trie_no_load        19.9%    55.3M  232.34s  377.31s  372.79s  225.28s   3155   0.258   4.00
E0_cache_load_margin0        93.0%     4.8M    4.75s    7.44s    0.42s    0.02s      0   2.011   1.06
E_cache_load_baton           93.1%     4.7M    4.75s    7.45s    0.41s    0.01s      0   2.011   1.05
E4_cache_load_margin4096     93.1%     4.8M    4.72s    7.43s    0.41s    0.02s      0   2.011   1.04
G_random_litellm_shuffle     44.7%    38.3M   14.92s   51.59s   46.89s    8.66s    122   1.943   1.12

== S2_agent_sessions_high_load (SIMULATED; mean over 5 seeds)
policy                        hit% prefillM  meanLat   p95Lat  p95TTFT    queue   miss  good/s  imbal
A_round_robin                36.1%    69.0M   55.79s  278.97s  274.48s   49.28s   1534   2.345   1.26
B_least_requests             25.5%    80.7M   52.81s  102.30s   97.65s   45.98s   2557   1.776   1.00
B2_least_tokens_baton        25.7%    80.5M   51.80s   99.96s   95.26s   44.97s   2532   1.790   1.00
C_session_affinity_baton     88.7%    12.2M    6.82s   26.56s   21.57s    1.97s     72   3.157   1.71
D_prefix_trie_no_load        17.2%    89.5M  425.44s  670.30s  665.60s  418.35s   5419   0.186   4.00
E0_cache_load_margin0        92.4%     8.3M    4.81s    7.51s    0.59s    0.07s      0   3.197   1.06
E_cache_load_baton           92.6%     8.0M    4.80s    7.51s    0.53s    0.06s      0   3.197   1.04
E4_cache_load_margin4096     92.6%     8.0M    4.81s    7.51s    0.52s    0.07s      0   3.197   1.06
G_random_litellm_shuffle     32.5%    72.9M   60.57s  225.41s  220.84s   53.96s   1861   2.163   1.21

== S3_heterogeneous_one_slow_replica (SIMULATED; mean over 5 seeds)
policy                        hit% prefillM  meanLat   p95Lat  p95TTFT    queue   miss  good/s  imbal
A_round_robin                42.4%    48.0M  140.39s  849.13s  837.46s  131.41s   1008   1.879   2.29
B_least_requests             37.8%    52.0M   28.68s   68.53s   60.90s   21.11s    466   2.180   1.02
B2_least_tokens_baton        38.2%    51.5M   27.98s   67.00s   57.76s   20.38s    439   2.194   1.03
C_session_affinity_baton     85.3%    12.4M   20.01s  123.16s  111.31s   12.89s    410   2.211   3.08
D_prefix_trie_no_load        16.9%    69.0M  873.47s 1368.62s 1356.82s  855.71s   4217   0.096   4.00
E0_cache_load_margin0        92.9%     5.9M    5.72s   13.94s    0.82s    0.03s      0   2.438   1.13
E_cache_load_baton           92.9%     5.9M    5.72s   13.63s    0.79s    0.04s      0   2.438   1.12
E4_cache_load_margin4096     93.0%     5.8M    5.82s   14.39s    0.81s    0.04s      0   2.438   1.23
G_random_litellm_shuffle     43.4%    47.0M  136.08s  812.81s  800.86s  127.14s    995   1.886   2.32

== S4_adversarial_hot_parallel_sessions (SIMULATED; mean over 5 seeds)
policy                        hit% prefillM  meanLat   p95Lat  p95TTFT    queue   miss  good/s  imbal
A_round_robin                74.0%    23.3M    9.89s   25.99s   21.05s    4.57s    137   2.538   1.06
B_least_requests             74.5%    22.5M    8.68s   17.77s   12.81s    3.43s      7   2.610   1.03
B2_least_tokens_baton        74.6%    22.6M    8.39s   16.86s   11.89s    3.08s      0   2.614   1.03
C_session_affinity_baton     89.5%     9.3M   11.58s   41.82s   36.78s    6.77s    179   2.515   1.70
D_prefix_trie_no_load        21.2%    68.1M  316.84s  523.70s  519.40s  309.93s   4244   0.257   4.00
E0_cache_load_margin0        91.6%     7.3M    5.42s    8.90s    3.67s    0.69s      0   2.614   1.07
E_cache_load_baton           91.6%     7.4M    5.50s    9.18s    4.00s    0.75s      0   2.614   1.07
E4_cache_load_margin4096     92.1%     6.9M    5.49s    9.12s    3.75s    0.75s      0   2.614   1.07
G_random_litellm_shuffle     71.7%    25.0M   11.88s   35.26s   30.38s    6.50s    203   2.502   1.11

== S5_replica_restart_cache_flush (SIMULATED; mean over 5 seeds)
policy                        hit% prefillM  meanLat   p95Lat  p95TTFT    queue   miss  good/s  imbal
A_round_robin                41.9%    48.5M   25.32s  141.74s  137.57s   19.00s    566   2.124   1.24
B_least_requests             41.7%    48.6M   16.41s   34.28s   29.57s   10.08s     48   2.412   1.01
B2_least_tokens_baton        42.0%    48.5M   15.68s   32.30s   27.59s    9.37s      2   2.437   1.01
C_session_affinity_baton     92.9%     5.9M    4.76s    7.48s    0.46s    0.05s      0   2.438   1.10
D_prefix_trie_no_load        27.7%    60.3M  132.17s  278.60s  273.89s  125.40s   3132   0.698   2.85
E0_cache_load_margin0        92.8%     6.0M    4.74s    7.46s    0.45s    0.03s      0   2.438   1.06
E_cache_load_baton           92.9%     5.9M    4.74s    7.46s    0.42s    0.03s      0   2.438   1.04
E4_cache_load_margin4096     93.0%     5.8M    4.75s    7.46s    0.42s    0.02s      0   2.438   1.04
G_random_litellm_shuffle     38.2%    51.5M   29.98s  140.15s  135.87s   23.54s    767   2.012   1.24

== S6_cache_unfriendly_unique_prompts (SIMULATED; mean over 5 seeds)
policy                        hit% prefillM  meanLat   p95Lat  p95TTFT    queue   miss  good/s  imbal
A_round_robin                 0.0%     7.1M    5.06s    7.76s    0.55s    0.00s      0   1.196   1.00
B_least_requests              0.0%     7.1M    5.08s    7.78s    0.80s    0.03s      0   1.196   1.02
B2_least_tokens_baton         0.0%     7.1M    5.09s    7.78s    0.82s    0.03s      0   1.196   1.02
C_session_affinity_baton      0.0%     7.1M    5.11s    7.80s    0.97s    0.05s      0   1.196   1.03
D_prefix_trie_no_load         0.0%     7.1M    5.08s    7.77s    0.74s    0.02s      0   1.196   1.20
E0_cache_load_margin0         0.0%     7.1M    5.09s    7.78s    0.82s    0.03s      0   1.196   1.02
E_cache_load_baton            0.0%     7.1M    5.09s    7.78s    0.81s    0.03s      0   1.196   1.02
E4_cache_load_margin4096      0.0%     7.1M    5.09s    7.79s    0.89s    0.04s      0   1.196   1.01
G_random_litellm_shuffle      0.0%     7.1M    5.11s    7.81s    0.98s    0.05s      0   1.196   1.03

== S7_small_cache_pressure (SIMULATED; mean over 5 seeds)
policy                        hit% prefillM  meanLat   p95Lat  p95TTFT    queue   miss  good/s  imbal
A_round_robin                22.3%    64.2M   36.21s  110.21s  105.72s   29.30s    994   1.886   1.07
B_least_requests             19.5%    67.2M   35.31s   66.71s   61.94s   28.27s    704   2.047   1.00
B2_least_tokens_baton        19.2%    67.4M   34.92s   64.65s   59.93s   27.87s    633   2.087   1.00
C_session_affinity_baton     37.2%    52.4M   25.50s   67.21s   62.52s   19.02s    383   2.226   1.23
D_prefix_trie_no_load        15.6%    69.9M  311.62s  492.60s  488.41s  304.47s   4047   0.190   4.00
E0_cache_load_margin0        43.6%    47.2M   17.38s   40.77s   36.15s   11.10s     40   2.416   1.06
E_cache_load_baton           43.5%    47.2M   17.53s   40.41s   35.84s   11.26s     35   2.419   1.05
E4_cache_load_margin4096     42.5%    48.1M   18.32s   42.96s   38.36s   12.01s     89   2.389   1.04
G_random_litellm_shuffle     21.6%    65.1M   41.25s  124.31s  119.84s   34.27s   1079   1.839   1.08
```
Columns: simulated prefix-reuse ratio; computed prefill tokens (millions); mean/p95 latency; p95 TTFT; mean queue time; deadline misses; goodput within deadline per second; prefill busy-time max/mean.

## Findings (simulated)

1. The cache_load family (E and its margin variants E0/E4) is best or tied-best in every scenario that has reuse, and never collapses; which margin wins a given cell is within seed noise.
2. Pure affinity (C) matches E when load is even (S1, S5) but degrades sharply when load is uneven: S2 p95 26.6 s vs 7.5 s; S3 123 s vs 13.6 s; S4 41.8 s vs 9.2 s.
3. Load-only policies (A, B, B2, G) compute 7–10× the prefill tokens of E in S1, S2, S3 and S5, and ~3× in S4.
4. The prefix trie without a load term (D) herds every session onto the replica that first cached the shared system prefix (imbalance 4.0 of 4).
5. Where affinity should lose — S6, no reuse — round-robin has the best p95 TTFT (0.55 s vs 0.81 s for E); E's cost is small but real.
6. Switch margin 0 / 1,024 / 4,096 makes little difference; default kept at 1,024.
7. Decision cost in simulation: p50 ~126–133 ns, p99 ~0.7–0.9 µs.

## Threats to validity

Prefill serialization and fixed decode rates are simplifications; real engines batch prefill with decode and chunk prefills. The gateway's load view is assumed complete (single gateway, no foreign traffic). The comparators are models of the cited logic, not the products. A real multi-replica GPU run (report 27) is required before any production claim.
