# Executive verdict ? live round 2

**Outbound compatibility: partially closed. Industrial readiness: conditional.**
Additional spend **?0.14** of ?15; no GPU, no Composio paid tools.

## Established
- Baton's **OpenAI Chat outbound** remains live-verified through AICredits.
- Baton's **Anthropic outbound adapter** emitted a valid native `/v1/messages` body and completed text, tool-call and streaming cases through an auth-only bridge to AICredits.
- Baton's **Gemini outbound adapter** emitted native `generateContent` and SSE bodies and completed text/stream cases. Native Gemini tool calling was not emitted by the tested model (direct endpoint behaved the same).
- **Responses outbound is MISSING**: Baton has Responses client ingress only, no upstream Responses engine.
- MCP protocol was executed: initialize, tools/list (6 meta tools), tools/call search. External GitHub execution correctly failed for no connected account.
- Gemini union loss is confirmed: `ABLY_PUBLISH_PUSH_NOTIFICATION`; `additionalProperties` containing `anyOf` is removed by Gemini `cleanSchema`.
- Baton rejects unknown fields that direct/LiteLLM accept (e.g., `foo` -> 400).
- Invalid parallel call remains a correct schema rejection (502), not corruption.

## Not established
- Native provider verification: AICredits is an aggregator and requires Bearer auth; Baton's native adapter tests used a disclosed auth bridge.
- Real Composio external tool execution: 0 connected accounts, 0 auth configs.
- Agent-level advantage: round 1 parity remains the evidence; no new agent campaign was needed.
- GPU/context/industrial scale: not tested.
