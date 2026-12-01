# Final competitive scorecard

| Dimension | Baton | LiteLLM |
|---|---|---|
| OpenAI chat/tool/stream/structured | pass | pass |
| Anthropic outbound | pass via auth bridge | not equivalent |
| Gemini outbound | text/stream pass; native tools not emitted | not equivalent |
| Responses outbound | missing | provider-dependent |
| Unknown fields | strict 400 | permissive 200 |
| Invalid tool call | rejects 502 with details | delivers invalid call |
| Agent parity | 18/20 | 18/20 |
| Token/call efficiency | parity | parity |
| Gateway CPU/RSS | advantage | disadvantage |
| MCP | absent (external harness works) | not a gateway feature |
| External Composio execution | blocked (0 connections) | blocked (same account) |

Baton advantages are gateway efficiency, strict validation and native-protocol adapters. LiteLLM advantages are permissiveness, provider/auth breadth and catalog. No agent superiority.
