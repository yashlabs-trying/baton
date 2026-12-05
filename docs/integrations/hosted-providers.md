# Hosted providers (experimental)

**Status: experimental, off by default, contract-tested against mock servers
only. No adapter has been verified against a live provider API.**

Baton's focus is self-hosted inference. The `providers` / `routes` engine
exists so one gateway can also route some model names to hosted or other
OpenAI-compatible APIs while keeping Baton's tool-call validation and error
semantics. It is not a replacement for a general-purpose multi-provider
gateway.

```yaml
providers:
  - name: groq
    provider: groq                       # adapter from the compiled catalog
    api_key_env: GROQ_API_KEY
    upstream_model: llama-3.3-70b-versatile
routes:
  - model: groq/llama-3.3-70b-versatile  # client-visible model name
    provider: groq
    upstream_model: llama-3.3-70b-versatile
```

Full example: [configs/providers.example.yaml](../../configs/providers.example.yaml).

## How it works

- Credentials are configured server-side (`api_key_env`, or `access_key_env`
  / `secret_key_env` / `session_token_env` for SigV4-style providers) and can
  be scoped per tenant (`providers[].tenants`). Clients can never supply
  provider credentials or URLs.
- Requests are translated to each provider's wire format, including tool
  schemas; `capability_policy: strict` rejects requests that use features the
  provider adapter does not declare.
- Every tool call coming back is validated against the client's original
  schema, exactly as on the self-hosted path.
- `GET /v1/models` lists route names alongside the default model.

## Limits

- Adapters were written against providers' public documentation and tested
  with mocks (`tests/providerconformance`). Provider APIs change; expect to
  find mismatches.
- No live cost, latency or reliability measurements exist.
- Budgets, key management and spend controls are not provided.
