# SDK migration analysis

- OpenAI-compatible SDK works by changing base URL, bearer token and model route.
- Baton Anthropic/Responses ingress works for tested simple requests.
- Model display returns the profile ID (`qwen2.5-0.5b-instruct`) rather than the client route; clients that echo/validate model names may be surprised.
- Unknown-field strictness requires client cleanup or a Baton compatibility policy.
- LiteLLM accepts unknown fields and has broader provider/auth catalog; Baton is simpler for OpenAI-only, stricter for mixed SDKs.
