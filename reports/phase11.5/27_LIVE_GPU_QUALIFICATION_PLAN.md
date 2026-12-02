# Live GPU qualification plan

**NOT AUTHORIZED / NOT RUN.** Prepare two identical replicas with pinned Qwen2.5-7B-Instruct-AWQ, vLLM 0.10.2 + prefix caching + prompt token details, same template/tokenizer/generation settings. Arms: single caching off/on, two-replica round-robin, least-loaded, session affinity, cache_load. A/B separates engine-native caching; C?F isolates Baton placement.

Minimum pilot: 90 minutes if throughput allows; full: 3?4 hours. Measure actual cached/uncached prompt tokens, prefix-cache queries/hits, TTFT/ITL/e2e p50/p95/p99, goodput, GPU-seconds and verified success. Retain the local sandbox if the GPU host denies bwrap namespaces.
