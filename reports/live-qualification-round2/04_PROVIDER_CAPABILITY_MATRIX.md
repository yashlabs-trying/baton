# Provider capability matrix

| Capability | OpenAI Chat | Anthropic outbound | Gemini outbound |
|---|---|---|---|
| Text | pass | pass | pass |
| System instruction | pass | pass (top-level system) | pass (system_instruction) |
| Tool call | pass | pass | not emitted by tested model |
| Tool result continuation | pass (round 1) | not live tested | not live tested |
| Streaming text | pass | pass | pass |
| Streaming tools | pass (round 1) | pass | not emitted |
| Structured output | pass | explicit unsupported | not mapped for native tools |
| Parallel tools | pass (round 1) | not tested | not emitted |
| Usage | tokens (cost dropped) | tokens (cost dropped) | tokens (cost dropped) |

LiteLLM native Anthropic/Gemini comparison was not equivalent through AICredits auth; not claimed.
