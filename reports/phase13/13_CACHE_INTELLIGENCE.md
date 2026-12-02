# Cache intelligence

Existing (verified by inspection, unchanged in Phase 13):
- Observed vs estimated: provider-reported cached tokens are mapped per protocol (OpenAI
  `prompt_tokens_details.cached_tokens`, Anthropic `cache_read_input_tokens`, Bedrock `cacheReadInputTokens`, Gemini
  `cachedContentTokenCount`) and flagged as observed (`CacheObserved`); affinity uses observed values and exposes
  `X-Baton-Cache-Last-Observed`.
- Prefix identity and affinity (Phase 11), cache_salt tenant isolation (Phase 11), raw forwarding that preserves
  `prompt_cache_key`.

Researched and prepared, not implemented:
- Exact residency from engine KV events (vLLM KVEventsConfig over ZMQ; SGLang and Dynamo use the same pattern). This
  needs a ZMQ subscriber, which is a second transport dependency; the constraints exclude it as a default. A live test
  plan is in report 24.
- Anthropic cache_control injection: changes request content; needs live cost evidence.

Routing simulation (labeled simulated): see report 18.
