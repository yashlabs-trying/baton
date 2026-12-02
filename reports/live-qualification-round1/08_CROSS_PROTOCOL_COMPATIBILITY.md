# Cross-protocol compatibility

| Path | Result |
|---|---|
| Direct AICredits Anthropic `/v1/messages` | 200, native message shape |
| Direct AICredits Gemini `/v1beta/...:generateContent` | 200, native candidate shape |
| Baton Anthropic ingress -> OpenAI upstream | 200, text preserved |
| Baton Responses ingress -> OpenAI upstream | 200, output text preserved |

Baton's client-side Anthropic/Responses adapters work. Native upstream Anthropic/Gemini **provider adapters** were not exercised through AICredits because AICredits uses Bearer auth while Baton provider specs use `x-api-key`/`x-goog-api-key`; treat as NOT TESTED rather than a failure of the adapter.
