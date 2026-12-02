# Developer experience

- Migration to Baton for OpenAI Chat is a base URL + model route + token change; live tool/stream/structured cases worked.
- Baton rejects unknown fields that OpenAI-compatible clients may send; migrating clients may need strict request cleanup.
- Baton's client-facing model is the profile ID unless configured; responses show `qwen2.5-0.5b-instruct` for routes. Operators need model-display clarity.
- LiteLLM accepts those unknown fields and has a broader provider/auth catalog, but adds Python/proxy overhead and its own parameter validation quirks (GPT-6 Luna temperature).
