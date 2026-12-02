# Provider-specific failures and exclusions

## Explicit unsupported (correct rejection)

| Provider family | Capability | Behaviour |
|---|---|---|
| Anthropic | `response_format` / JSON schema | rejected before network |
| Bedrock Converse | `response_format` | rejected before network |

These are capability gaps, not silent drops and not corruption.

## Structural gaps

- ChatGPT and GitHub Copilot device-code auth: not registered.
- Google service-account OAuth exchange: not implemented; Vertex accepts an
  externally supplied bearer token.
- watsonx IAM exchange: not implemented; URL/parameter renames exist.
- Bespoke LiteLLM protocols (Replicate, SageMaker, OCI, GigaChat, Cloudflare,
  Triton non-OpenAI, SAP, Predibase, RAGFlow, Clarifai, Bytez, NLP Cloud,
  LangGraph): no shared engine, intentionally not integrated.
- Azure AI Foundry per-model protocol routing: not integrated.
- Embeddings, images, audio, files, batches: out of scope.

## Provider routes with special constraints

- Self-hosted vLLM/SGLang/llama.cpp/TGI/MLX/LMDeploy/OVMS/Triton: require an
  explicit base URL; no OpenAI fallback.
- Regional/Vertex: region and project required; missing values fail before I/O.
- Watsonx: `chat_stream` path, version query, parameter renames.
- Aliases are resolved to a canonical provider for unique counts; they are not
  additional integrations.

## Risk classification

No provider-specific failure in the local corpus was a silent semantic drop.
Remaining failures are capability exclusions or missing live evidence.
