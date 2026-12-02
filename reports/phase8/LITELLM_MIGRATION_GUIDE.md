# LiteLLM migration guide

OpenAI Chat: change base URL, token, and model route; tools/streaming/structured work in tested cases. Differences:
- Baton rejects unknown top-level fields by default; configure `security.allowed_unknown_fields` for known harmless fields.
- Baton displays the profile model ID unless a route/alias is configured.
- Baton's Responses client ingress works; Responses upstream provider is new/experimental.
- Anthropic/Gemini upstream adapters expect native auth headers; custom aggregators may need a Bearer bridge.
- MCP/tool execution stay in the agent framework; Baton is not an MCP gateway.
