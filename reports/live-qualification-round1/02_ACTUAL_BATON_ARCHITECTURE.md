# Actual Baton architecture used in this round

AICredits is reached through Baton's **universal OpenAI-compatible provider route**:
`/v1/chat/completions -> admission/auth -> strict decode -> route aic/<model> -> compat.Prepare (model rewrite) -> shared Transport -> AICredits /v1/chat/completions -> stream/non-stream decode -> validation -> commit -> usage/session`.

Client cross-protocol tests use Baton's Anthropic Messages and Responses ingress over the same OpenAI upstream. Baton is **not** an MCP client, server or tool executor. The independent harness executes local tools; Composio is a separate service.
