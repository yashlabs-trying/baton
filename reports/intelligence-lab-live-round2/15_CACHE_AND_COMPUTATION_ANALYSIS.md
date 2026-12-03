# Cache and computation analysis

- Cached-token details were not returned in the vLLM usage objects and prefix-cache metrics were not captured before shutdown. **CACHE=UNKNOWN** for this round; the zero `cached_tokens` fields are not evidence of no cache.
- Tool pruning changes the effective prompt at the first turn and on restore; it can destroy reusable prefixes. The token counts are fallback-inclusive, but uncached prefill was not isolated.
- The oracle gap is primarily prompt-catalog size, not decode length or call count: calls/success are approximately 3.0 for lexical and oracle.
- JSON reminder increases prompt length; any cache benefit would have to be demonstrated, not assumed.
- No prefill/decode duration, TTFT or GPU utilization attribution was captured. No computation-savings claim beyond billed/model-visible tokens.
