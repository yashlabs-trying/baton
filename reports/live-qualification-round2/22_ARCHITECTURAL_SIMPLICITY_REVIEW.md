# Architectural simplicity review

- Outbound adapters are already shared engines; no new engine needed for Responses? It is missing, not a duplicate.
- MCP/tool execution should stay outside Baton.
- Unknown-field policy can be a small decoder option, not a new layer.
- Gemini additionalProperties handling belongs in the existing Gemini engine; a warning/reject policy is smaller than schema rewriting.
- Do not add a second transport, recovery controller or provider abstraction.
