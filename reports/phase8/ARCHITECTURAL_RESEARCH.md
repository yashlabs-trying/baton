# Architectural research

Findings reused from Phase 7/Qualification 3/live rounds: the gateway is already one lifecycle; OpenAI-wire selective transformation is the efficient path; cross-protocol engines are shared; MCP/tool execution should remain external; strict validation is a product advantage but unknown-field rejection is a migration cost.

Research reviewed: LiteLLM 1.111.1 behaviour (permissive fields, provider catalog, temperature restriction), OpenAI Responses stateless shape, Gemini function-schema dialect, AICredits/Composio live evidence. Bifrost/Portkey/Envoy AI Gateway/llm-d were reviewed conceptually only; no source was vendored or dependency added. No new runtime dependency is justified.
