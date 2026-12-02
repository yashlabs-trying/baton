# Executive verdict ? AICredits + Composio round 1

**Live gateway qualification: PASS WITH CONDITIONS. Championship: NOT READY.**
No GPU. Hosted spend **?5.52** of the authorized ?70 (planned ?60).

## Established
- AICredits catalog: 560 models; 200 credits-INR starting balance.
- Live OpenAI-compatible path through Baton, LiteLLM 1.111.1 and direct AICredits passes chat, tool, streaming and structured cases for Gemini Flash-Lite, Claude Haiku, DeepSeek v3.2 and Claude Sonnet.
- Baton Anthropic Messages and OpenAI Responses **client ingress** translate to OpenAI upstream and return 200.
- 90 protocol cases: 83 HTTP 200; 6 LiteLLM `gpt-6-luna` rejections due its temperature/reasoning rule; 1 Baton 502 that was a **correct schema rejection** of an invalid parallel tool call.
- Agent suite: exact task-level parity, **18/20 per arm** (Gemini 8/10, Haiku 10/10); failures were identical model strictness failures.
- Composio: 2,108 toolkits and 117,383 tools visible; 3,000 inspected, 2,782 unique schemas; 1,000 schemas passed through six Baton engines with 0 missing tools and 0 required/property/comment loss; one Gemini `oneOf` loss.
- No connected Composio accounts: external tool execution **BLOCKED**, not failed.

## Conditions
- Q2 escaping cause remains unresolved; no GPU.
- Baton rejects unknown top-level fields that direct/LiteLLM accept (adoption incompatibility).
- Composio external tool execution and MCP protocol were not executed.
- No provider is claimed live-verified beyond the tested AICredits OpenAI-compatible route; AICredits is itself an aggregator.
