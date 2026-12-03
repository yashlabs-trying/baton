# 06 Warm-cache latency forensics

**13.6 data:** `evidence/cache_observations.jsonl`.

| Cell | Direct cold / warm | LiteLLM | Baton | Cached tokens on repeat |
|---|---|---|---|---|
| 1,187-token prefix | 2,341 / 537 ms | 3,913 / 2,216 | 5,378 / 920 | 1,184 every arm |
| Earlier 2,730-token cell | 5,597 / 643 ms | 1,975 / 736 | **1,823 / 274** | not reported (usage `cached_tokens` = 0) |

**Findings:**
- Both cells have one sample per arm, and they point in opposite directions. In the later cell Baton is 383 ms slower warm; in the earlier one it is 369 ms faster.
- Every arm reused the same 1,184 tokens. Baton forwards raw bytes, so the prefix is preserved.
- Local gateway processing at this size is 0.4–2 ms (report 21), so a 383 ms difference cannot be gateway CPU.
- The tunnel produced 13–34 s stalls on 2–50-token completions in every arm. A fresh ssh channel after an idle gap costs about one WAN round trip, which is a plausible explanation for a single slow cell.
- Neither TTFT nor output-token counts were recorded for the warm cell, so time to first token cannot be separated from full-response time.

**Classification:** UNRESOLVED. No Baton warm-latency penalty is established.

**Live protocol:** `benchmarks/phase13_7/warm_latency.py`:
- 30 interleaved cold/warm streaming pairs per arm, with arm order rotated per iteration;
- records time to first byte, time to first token, full latency, cached tokens, and vLLM prefix-cache query/hit deltas;
- run with Baton `transport_trace` on, so connection reuse on each warm request is visible.
