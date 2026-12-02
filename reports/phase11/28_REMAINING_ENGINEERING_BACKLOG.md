# Remaining engineering backlog (priority order)

1. **GPU qualification** of routing, isolation, production MASI profile, estimator (report 27).
2. **Single-pass request decoding** — remove the duplicate JSON validation (scanner + `checkValid` + per-message `RawMessage` re-parse); ~67% of handler CPU on agent requests. Keep duplicate-key and trailing-garbage strictness.
3. **Incremental history reuse** for long sessions (prep grows ~13 µs/KB).
4. **Backend telemetry** (async `/metrics` with freshness bounds) for multi-gateway load and deadline-aware admission.
5. **Request upstream usage** when a streaming client omits `include_usage`, strip before the client.
6. **Provider prompt-cache hints** for universal providers (OpenAI `prompt_cache_key`, Anthropic `cache_control`) and `prompt_cache_key` as a routing key.
7. Restart detection from a collapse in observed `cached_tokens`.
8. Calibrated replacement partitions for the floor-limited general/escape workloads.
9. Regeneration + MASI combination test (or forbid it).
10. Budget tracker LRU eviction; avoid full-history marshal in `promptHash`.
11. Re-run the suite on original modules (`modernc.org/sqlite`).
12. LiteLLM B/G reversal arms (Phase 10.7 carry-over).
