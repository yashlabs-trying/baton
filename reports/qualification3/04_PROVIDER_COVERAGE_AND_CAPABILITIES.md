# Provider coverage and capabilities

## Status vocabulary

- REGISTERED ? definition exists.
- IMPLEMENTED ? shared engine/path exists.
- CONTRACT VERIFIED ? local contract cases pass.
- LIVE VERIFIED ? real upstream call passed; **0 in Q3**.
- PARTIALLY SUPPORTED ? some capabilities verified, others explicitly rejected.
- UNSUPPORTED ? explicit rejection or absent engine.

## Frozen registry

| Metric | Value |
|---|---:|
| Definitions | 114 |
| Canonical unique providers | 105 |
| Aliases/deployments | 9 |
| Locally contract-verified definitions | 77 |
| Locally contract-verified after ProviderBench (all definitions) | 114 |
| Registered-only (no LiteLLM capture) | 37 |
| Live verified | 0 |

Engine distribution: OpenAI Chat 106, Anthropic 1, Gemini 3, Bedrock 1,
Cohere v2 2, Ollama 1. Canonical SHA-256 `4a5a2389...`; full definitions in
`evidence/provider_coverage.json`.

## Capability results

ProviderBench ran 7 scenarios per definition: chat, tools, multi-turn history,
structured output, streaming, streaming tools, error fidelity.

| Result | Count |
|---|---:|
| pass | 796 |
| fail | 0 |
| explicit unsupported | 2 |

The two unsupported are Anthropic and Bedrock structured output; both lack
`response_format` and reject before network. This is correct rejection, not
verified support.

## Supported mechanics by engine

- OpenAI wire: selective same-protocol rewrite, tool pass-through, streaming.
- Anthropic: system hoisting, tool schemas, tool_result mapping, max_tokens.
- Gemini: roles, function declarations, generationConfig, response_schema.
- Bedrock: Converse blocks, toolConfig, inferenceConfig, SigV4.
- Cohere v2: parameter renames, tools, response_format.
- Ollama: native chat, tools, history retention, schema `format`.

## Authentication

Bearer, custom header, Azure `api-key`, AWS SigV4. A cached token source exists
for OAuth/IAM-style externally supplied tokens; device-code flows are absent.

## Model metadata

2,060 model ids compiled with limits and capability flags. Enforcement rejects
only explicit `false` flags; absence is not proof of support. Unknown models are
allowed by default (`allow_unknown`) and rejected under `strict`.

## Do not claim

105 live integrations. 37 definitions have no equivalent capture. Local mock
contracts do not prove live provider behavior.
