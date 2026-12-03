# Actual cache and computation

- Cache probe: two repeated 284-token requests; latency 1,389 → 840 ms; `prompt_tokens_details.cached_tokens=0`; prefix-cache metric deltas were 0.
- Therefore actual cached/uncached computation is **UNKNOWN**; the probe cannot establish cache savings or cache disruption.
- No prefill/decode duration, TTFT, GPU utilization attribution or GPU-hour throughput was captured.
- Token savings are model-visible billed/token counts, not proven GPU-compute savings. Do not claim 1.5–3x runtime speedup.
