# Architectural opportunities

Smallest high-value fixes: (1) wire allowlist into all ingress paths; (2) use 4xx/typed error for model tool-call validation to stop SDK retries; (3) expose Responses outbound capability/live matrix; (4) policy choice for Gemini approximation with original-schema enforcement; (5) keep MCP/tool execution external; (6) optional schema cache. No new runtime dependency or MCP platform.
