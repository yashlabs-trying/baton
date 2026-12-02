# Provider coverage

## Counts (definitions vs unique providers)

| Metric | Count |
|---|---:|
| Registered definitions | 114 |
| Canonical unique providers | **105** |
| Aliases / deployments excluded from unique count | 9 |
| Request-conformance verified against LiteLLM captures | 77 |
| Registered only (contract-tested locally, no LiteLLM capture) | 37 |
| Live-verified | 0 |

Aliases are explicit and counted once:
`aiohttp_openai -> openai`, `ai21_chat -> ai21`,
`cohere_chat -> cohere`, `litellm_proxy -> openai`,
`ollama -> ollama_chat`, `siliconflow_cn -> siliconflow`,
`vertex_ai_beta -> vertex_ai`, `hosted_vllm -> vllm`,
`docker_model_runner -> llamacpp`, `bedrock_mantle -> bedrock`.
Model names and deployments are never counted as providers.

## By shared engine

| Engine | Definitions | Notes |
|---|---:|---|
| OpenAI Chat Completions wire | 106 | 71 from the LiteLLM-derived block, 35 source-backed additions |
| Anthropic Messages | 1 | system hoisting, tool_result, max_tokens default |
| Gemini GenerateContent | 3 | AI Studio + Vertex v1/v1beta deployments |
| AWS Bedrock Converse | 1 | SigV4 over final bytes |
| Cohere v2 | 2 | alias pair |
| Ollama chat | 1 | retains tool history |

## Source-backed additions (37 definitions)

Regional and hosted OpenAI-compatible providers added from official docs,
including SiliconFlow, StepFun, Tencent Hunyuan, Baidu Qianfan, Baichuan,
01.AI/Yi, ModelScope, Gitee AI, iFlytek Spark, SenseNova, JD Cloud, AiHubMix,
302.AI, PPIO, Inference.net, Anyscale, Upstage, Reka, Writer, Nous Research,
Requesty, Unify, Portkey, DigitalOcean Gradient AI, Ollama Cloud.

Self-hosted engines: vLLM, SGLang, llama.cpp server, TGI, MLX-LM, LMDeploy,
OpenVINO Model Server and the Triton OpenAI frontend. These fail fast until a
base URL is configured; they never fall back to api.openai.com.

Auth/protocol: Vertex AI (Gemini engine, externally supplied OAuth bearer),
Vertex v1beta deployment, Watsonx (chat/chat_stream, version query, parameter
renames).

Every addition carries a `Source` citation and is `registered`, never
`live_verified`. The original 77 definitions remain the MIT-derived, facts-only
block documented in `providers_gen.go`.

## Verification states

- `registered`: compiles and passes local contract tests; no upstream capture.
- `locally_verified`: every supplied LiteLLM capture matched, exactly or under a
  documented deviation, against deterministic fixtures.
- `live_verified`: requires a real upstream call. **None. No paid calls were
  made.**

`reports/phase7/baton_verification.json` is the machine-readable state file.
