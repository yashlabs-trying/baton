# GPU cache and prefill results

Native vLLM prefix caching was verified with `--enable-prefix-caching --enable-prompt-tokens-details`.

- Repeated 1,773-token prefix: first request 2.334 s, second 0.819 s, **1,760 cached tokens**.
- Direct repeated arm prefix: 1,220 prompt tokens, 1,216 cached on second.
- Baton MASI-on repeated prefix: 1,222 prompt tokens, 1,216 cached on second; Baton preserved the reusable prefix, with ~2 extra prompt tokens.

These are single-backend measurements; no multi-replica fleet routing was available.
