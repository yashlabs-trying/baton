# Provider compatibility — Stage B

## Supplied conformance suite

`go test ./tests/providerconformance/ -count=1` → pass in 0.60 s (Linux).

| Outcome | Cases |
|---|---:|
| match | 550 |
| documented deviation | 43 |
| LiteLLM invalid wire, Baton correct | 8 |
| skipped (not like-for-like) | 4 |
| **mismatch** | **0** |
| total | **605** |

Provider verification state: **77 locally_verified**, **37 registered**,
**0 live_verified**.

Documented deviations remain the Phase 7 set: null stripping, Ollama history,
DeepInfra tool_choice, HuggingFace body leak, Azure auth, Cohere/Ollama finish
reason, deterministic tool ids, compact arguments and two LiteLLM wire bugs.

## ProviderBench LOCAL

```
definitions=114 unique=105 cases=798 pass=796 fail=0 unsupported=2
```

| Engine | Pass | Fail |
|---|---:|---:|
| OpenAI Chat wire | 742 | 0 |
| Anthropic Messages | 6 | 0 |
| Gemini GenerateContent | 21 | 0 |
| Bedrock Converse | 6 | 0 |
| Cohere v2 | 14 | 0 |
| Ollama chat | 7 | 0 |

Scenarios: chat, tools, multi-turn tool history, structured output, streaming,
streaming tools, error fidelity. Independent checks cover path/query, auth
header shape, required protocol fields, tool-schema location, stream signalling,
credential non-leakage and dropped-parameter detection.

The two `unsupported` rows are Anthropic and Bedrock structured output. Both
lack `response_format`; the engine rejects before I/O. They are not passes and
are not verified capabilities.

## Authentication coverage

Bearer, custom API-key header, Azure `api-key`, AWS SigV4 (byte-identical
re-signing in conformance), and a cached OAuth/IAM-style `TokenSource` with
refresh-ahead and one-refresh concurrency. Device-code flows are not registered.

## Limits

- No provider is live-verified. Local mocks cannot prove a live contract.
- The 37 added definitions have local contracts but no LiteLLM capture.
- Metadata covers 2,060 model ids; absence of a rejection is not proof of
  support.
