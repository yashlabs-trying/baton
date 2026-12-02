# Future GPU qualification plan (prepared, not authorized, not executed)

Smallest meaningful experiment (`future_gpu_qualification_manifest.json`): **2 identical replicas** (same GPU class, e.g. 2× RTX 2000 Ada 16 GB as in Phase 10.7, or 2× L4), Qwen2.5-7B-Instruct-AWQ with a **pinned weights revision**, pinned vLLM with `--enable-prefix-caching --enable-prompt-tokens-details`, 3–4 hours.

Arms (identical traces, matched offered load): single replica caching off · single replica caching on (engine credit, not Baton's) · 2 replicas round-robin · least-loaded · session · cache_load. Workload: replayed OpenCode-style sessions (10–50 turns) at two loads plus a hot-session skew.

Metrics: `vllm:prefix_cache_queries/hits` per replica, per-request `cached_tokens`, TTFT/ITL/e2e p50/p95/p99, queue time, goodput within deadline, GPU-seconds per verified success.

Also in the same window: H11-3 tenant isolation probe (two tenants, identical prefixes → no cross-tenant `cached_tokens`), H11-5 production MASI profile on the historical 16, H11-4 estimator on long sessions. Hypotheses and falsification criteria: `frozen_future_hypotheses.json`.

A single-backend run cannot validate routing; it is not a substitute.
