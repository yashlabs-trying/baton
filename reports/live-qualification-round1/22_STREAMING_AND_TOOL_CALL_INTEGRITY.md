# Streaming and tool-call integrity

- Streaming text and streaming tool calls passed for Gemini and Haiku through direct, Baton and LiteLLM (12 stream cases).
- Baton emitted correct tool name/arguments; IDs were provider IDs, not invented.
- Parallel tool calls passed for Gemini and Luna across all arms; Baton rejected one Haiku call with a missing required argument (protective schema rejection) while direct/LiteLLM delivered it.
- No silent tool-name or argument corruption was observed in the live corpus.
