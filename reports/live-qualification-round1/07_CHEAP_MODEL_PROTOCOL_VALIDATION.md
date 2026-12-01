# Cheap model protocol validation

Live matrix, 90 cases:
- 83 HTTP 200.
- Gemini Flash-Lite, Claude Haiku 5.5, DeepSeek v3.2, GPT-6 Luna via direct and Baton: text, tool, multi-turn, structured, parallel and streaming passed.
- LiteLLM: 6/6 GPT-6 Luna cases failed with 400 because LiteLLM requires temperature=1 while reasoning is active; this is a LiteLLM-specific constraint, not an AICredits or Baton failure.
- Mistral Small: AICredits returns 404 ?No endpoints found that support tool use? for all arms; not tool-capable.
- Baton Haiku parallel: 502 with `$.city: schema_required` because the model omitted a required argument; direct/LiteLLM delivered the invalid call. Baton's rejection is protective, not corruption.
