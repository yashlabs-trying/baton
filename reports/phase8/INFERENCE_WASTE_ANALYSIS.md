# Inference waste analysis

Reused evidence: Q2 failed tasks consumed 43?67% of tokens. Live Round 1 agent failed tasks were dominated by model output/verifier failures, not gateway retries. Avoidable gateway work is small: one transport, one decode/re-encode when fast path not eligible (~60 ms/4 MiB), repeated tool-schema compilation (~0.2 ms/32 tools) and prompt hashing.

Five largest evidence-backed opportunities: (1) Q2 escaping/history causal; (2) raw gateway errors; (3) tool-schema selection/tokens (not implemented); (4) schema compile cache; (5) context/session pressure. Only 1?4 are plausibly gateway-owned; do not claim avoidable failed-task tokens.
