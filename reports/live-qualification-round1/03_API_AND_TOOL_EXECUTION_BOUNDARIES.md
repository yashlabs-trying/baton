# API and tool execution boundaries

| Component | Role |
|---|---|
| AICredits | Hosted model aggregator; translates formats internally |
| Baton | Inference gateway; preserves/validates tool calls; does not execute tools |
| LiteLLM 1.111.1 | Comparison inference gateway/proxy |
| Independent harness | Agent loop and local tool executor |
| Composio | Tool discovery/schema/session service; no Baton integration |
| MCP | Composio session exposes an HTTP MCP URL; Baton has no native MCP |

A successful model through AICredits does not verify the original provider's direct API. Native Anthropic and Gemini endpoints were tested directly but only via AICredits.
