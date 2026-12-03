# Live intelligence qualification plan (smallest decisive campaign)

Not run: no GPU rental, AICredits or Composio spending is authorised.

| block | resources | tasks | decides |
|---|---|---|---|
| L1 cache and routing | 2 identical GPU replicas (1x 24-48 GB each), one 7-8B instruct model with pinned weights, vLLM with prefix caching and /metrics; 3 h | Phase 11 agent-session trace replayed at 2 load levels, plus a forced restart and an external load generator on one replica | expected_completion vs cache_load vs round-robin: observed cached tokens, TTFT p95, restart handling, telemetry value |
| L2 MASI holdout | same GPU, 2 h | 48 sealed text-writing tasks plus 32 fresh, plus 16 escape and 16 general controls; arms D/E/A/F and LiteLLM | X1 and X2; tokens and calls per verified success |
| L3 provider schemas | Gemini API credits for about 500 small requests; 1 h | 128 refused schemas (X4) and 200 closed_objects tasks (X5); 142 nullable schemas under both dialects | which constructs Gemini accepts and enforces |
| L4 waste and cancellation | same GPU, 1 h | regeneration-heavy tasks with suppression on and off; mid-stream disconnects with engine metrics | physical calls per success; engine-side abort confirmed by vLLM metrics |

Metrics for every block: all attempted tasks (failures included); tokens, physical calls, spend and time per
verified success; verified successes per million tokens and per 100 calls; false rejections. Target bands (30-50%
fewer tokens per success, 25-50% fewer calls, 1.5-3x faster) are hypotheses until L2 and L4 report.
