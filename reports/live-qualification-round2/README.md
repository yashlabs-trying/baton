# AICredits + Composio live qualification round 2

Reports `00`?`25` in this directory. Frozen source `c30a255`; no production code changed. No GPU; no paid Composio tools.

Key results: ?0.14 additional spend; Baton OpenAI Chat outbound live; Anthropic and Gemini outbound passed through a disclosed auth-only bridge to AICredits; Responses outbound missing; Gemini union loss traced to `additionalProperties` removal; MCP initialize/list/search passed in the independent harness; external Composio execution blocked by 0 connected accounts; Baton rejects unknown fields direct/LiteLLM accept; invalid parallel tool call correctly rejected.

Evidence: `evidence/` (native outbound bodies, MCP traces, budget ledger, manifest). Reused Round 1 for agent parity, catalog, schema corpus and pricing.
