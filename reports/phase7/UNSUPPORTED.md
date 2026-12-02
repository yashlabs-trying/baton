# Remaining unsupported capabilities

These are explicit. None is represented as verified.

| Capability | State | Reason |
|---|---|---|
| Anthropic `response_format` / structured output | rejected before network | Messages API has no equivalent; forced-tool mapping is not implemented |
| Bedrock Converse `response_format` | rejected before network | No Converse field; mapping would be lossy |
| ChatGPT / GitHub Copilot device-code OAuth | not registered | Requires a device/token flow and product-specific endpoints |
| Google service-account OAuth exchange | not built | Vertex accepts an externally supplied bearer token via the credential seam; automatic exchange is not implemented |
| watsonx IAM token exchange | not built | Bearer token must be supplied; URL and parameter renames are implemented |
| Bespoke LiteLLM protocols (Replicate, SageMaker, OCI, GigaChat, Cloudflare, Triton non-OpenAI, SAP, Predibase, RAGFlow, Clarifai, Bytez, NLP Cloud, LangGraph) | not integrated | Would require new protocol engines, which the architecture forbids |
| Azure AI Foundry model-aware routing | not integrated | Picks a protocol per model; out of scope |
| OpenAI Responses API as an upstream provider protocol | not integrated | Baton still exposes Responses to clients; provider-side upstream remains Chat/Anthropic/Gemini/Bedrock/Cohere/Ollama |
| Embeddings, images, audio, files, batches | not implemented | Out of scope |
| Prompt caching (`cache_control`) passthrough | not implemented | Not modelled by the engines |
| Reasoning/thinking parameter mapping beyond what fixtures cover | partial | Response reasoning fields are preserved; request-side provider-specific knobs are not universally mapped |
| Live verification of any provider | not run | No paid calls by policy; requires explicit approval |
| Race detector run | not run | cgo disabled in this environment |

## Model capability policy

- Known model with an explicit rejection: request rejected with a typed
  `unsupported` error.
- Known model with no explicit rejection: permitted, but absence of a flag is
  not proof of support.
- Unknown model: permitted by default (`allow_unknown`) for self-hosted/open
  models; `strict` rejects unknown models.
- Compiled metadata covers 2,060 model ids; it is metadata, not live evidence.
