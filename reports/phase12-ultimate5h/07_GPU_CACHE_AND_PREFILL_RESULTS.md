# GPU cache and prefill results

Native vLLM prefix caching verified:

- repeated 1,773-token prefix: 2.334 s ? 0.819 s, **1,760 cached tokens**.
- direct repeated arm prefix: 1,220 prompt tokens, 1,216 cached.
- Baton MASI-on repeated prefix: 1,222 prompt tokens, 1,216 cached; Baton preserved the prefix with ~2 extra prompt tokens.

Single backend only; no multi-replica fleet routing.
