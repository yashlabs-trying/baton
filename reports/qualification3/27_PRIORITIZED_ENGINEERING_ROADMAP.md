# Prioritized engineering roadmap

## P0 ? before championship

1. Authorize and run the Q3 GPU campaign on `q3_gpu_manifest.json` with
   byte-level upstream capture. Primary five arms first; no extra arms at their
   expense.
2. Resolve the Q2 escaping divergence: first-difference labels for all 36
   discordant tasks; raw request/response capture; repeated identical generation.
3. Replay and fix the four Q2 raw gateway errors; keep schema validation intact.
4. Run an approved $5 live ProviderBench across available direct providers.
5. Freeze primary hypotheses and statistics before execution.

## P1 ? required for credible efficiency/robustness claims

6. Test encoded-history and double-escape repair as secondary arms only.
7. Real context ladder with tokenizer counts at 25/50/75/90% and near-limit.
8. Session/SQLite load at c=64..1000 and long-turn sessions.
9. Reproduce Linux build without the x/sys substitution; update bundle hashes.
10. Repeat Stage C on a quiet host with randomized arm order.
11. Add per-stage request/response capture hashes to the GPU runner and operator
    diagnostics.
12. Decide repair fate: keep as opt-in safeguard or remove if no natural
    benefit is demonstrated.

## P2 ? coverage and refinements

13. Capture/verify the 37 registered-only providers.
14. Live-verify representative protocol families.
15. Evaluate Anthropic/Bedrock structured output.
16. Add device-code OAuth/IAM flows only if product-required.
17. Consolidate compat/protocol OpenAI chunk types.
18. Investigate cache/prefix reuse and context externalization without silent
    truncation.

## Do not do

- Do not adopt encoded history or escaping repair globally.
- Do not add a second transport, recovery controller or speculative provider
  layer.
- Do not relax validation to improve success.
- Do not claim live/GPU results before execution.
