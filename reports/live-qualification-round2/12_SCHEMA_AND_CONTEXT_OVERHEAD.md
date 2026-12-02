# Schema and context overhead

- p50 schema 449 B, p95 3.4 KB, max 127.8 KB; 257/3,000 use unions, 677 use additionalProperties.
- Local transport cost at 1,000 schemas is dominated by body size; no paid 100?1,000-tool prompt was sent.
- Gemini silently drops `additionalProperties` when it contains a schema; this can reduce constraint information but also shrink payload.
- No tokenizer-specific token count was computed for the full catalog; use bytes as a proxy and label it.
