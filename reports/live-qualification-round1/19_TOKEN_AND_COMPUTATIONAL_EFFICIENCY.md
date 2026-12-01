# Token and computational efficiency

Agent suite (clean):
- Direct: 1,859.5 tokens/success, 3.39 calls/success.
- Baton: 1,865.9 tokens/success, 3.39 calls/success.
- LiteLLM: 1,827.2 tokens/success, 3.33 calls/success.

Differences are under 2% on 20 tasks; no efficiency advantage or disadvantage is established. Failed tasks are included in totals. No GPU computation is measured; do not call token differences GPU savings.
