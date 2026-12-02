// Source-backed provider definitions added in Phase 7. Each definition is a
// fact table (base URL, auth header, parameter differences). No provider SDK or
// upstream source code is vendored.
//
// Provenance rules:
//   - URLs and parameter behaviour are taken from the provider's public API
//     documentation, consulted 2026-12-01.
//   - The LiteLLM-derived block in providers_gen.go remains the reference for
//     the original 77 definitions (MIT, facts only).
//   - Definitions here are registered and contract-tested locally; none is
//     live_verified. A mock endpoint cannot prove a live provider's behaviour.
package compat

// ExtraProviders are registered alongside GeneratedProviders. Names that alias
// an existing provider stay aliases; they do not inflate the unique count.
var ExtraProviders = []ProviderSpec{
	// ---- China / Asia hosted providers (OpenAI-compatible) ----
	{
		Name: "siliconflow", Protocol: ProtoOpenAIChat, BaseURL: "https://api.siliconflow.com/v1",
		APIKeyEnv: []string{"SILICONFLOW_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "docs.siliconflow.com/en/userguide/quickstart (base_url api.siliconflow.com/v1)",
	},
	{
		Name: "siliconflow_cn", Protocol: ProtoOpenAIChat, BaseURL: "https://api.siliconflow.cn/v1",
		APIKeyEnv: []string{"SILICONFLOW_CN_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "docs.siliconflow.cn/quickstart (base_url api.siliconflow.cn/v1); regional alias of siliconflow",
	},
	{
		Name: "stepfun", Protocol: ProtoOpenAIChat, BaseURL: "https://api.stepfun.ai/v1",
		APIKeyEnv: []string{"STEPFUN_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "platform.stepfun.ai/docs/en/quickstart/overview (OpenAI SDK base_url api.stepfun.ai/v1)",
	},
	{
		Name: "hunyuan", Protocol: ProtoOpenAIChat, BaseURL: "https://api.hunyuan.cloud.tencent.com/v1",
		APIKeyEnv: []string{"HUNYUAN_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "cloud.tencent.com/document/product/1729/111007 (OpenAI compatible, api.hunyuan.cloud.tencent.com/v1)",
	},
	{
		Name: "qianfan", Protocol: ProtoOpenAIChat, BaseURL: "https://qianfan.baidubce.com/v2",
		APIKeyEnv: []string{"QIANFAN_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "cloud.baidu.com/doc/WENXINWORKSHOP/s/Fm2vrveyu (OpenAI-compatible v2 endpoint)",
	},
	{
		Name: "baichuan", Protocol: ProtoOpenAIChat, BaseURL: "https://api.baichuan-ai.com/v1",
		APIKeyEnv: []string{"BAICHUAN_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "platform.baichuan-ai.com/docs/api (OpenAI-compatible chat completions)",
	},
	{
		Name: "yi", Protocol: ProtoOpenAIChat, BaseURL: "https://api.lingyiwanwu.com/v1",
		APIKeyEnv: []string{"YI_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "platform.lingyiwanwu.com/docs (OpenAI-compatible base_url)",
	},
	{
		Name: "modelscope", Protocol: ProtoOpenAIChat, BaseURL: "https://api-inference.modelscope.cn/v1",
		APIKeyEnv: []string{"MODELSCOPE_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "modelscope.cn/docs/model-service/API-Inference/intro (OpenAI compatible)",
	},
	{
		Name: "gitee_ai", Protocol: ProtoOpenAIChat, BaseURL: "https://ai.gitee.com/v1",
		APIKeyEnv: []string{"GITEE_AI_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "ai.gitee.com/docs (OpenAI-compatible endpoint)",
	},
	{
		Name: "spark", Protocol: ProtoOpenAIChat, BaseURL: "https://spark-api-open.xf-yun.com/v1",
		APIKeyEnv: []string{"SPARK_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "xfyun.cn/doc/spark/HTTP??????????????????????????? (OpenAI-compatible endpoint)",
	},
	{
		Name: "sensenova", Protocol: ProtoOpenAIChat, BaseURL: "https://api.sensenova.cn/compatible-mode/v1",
		APIKeyEnv: []string{"SENSENOVA_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "platform.sensenova.cn/docs (compatible-mode/v1)",
	},
	{
		Name: "jdcloud", Protocol: ProtoOpenAIChat, BaseURL: "https://modelservice.jdcloud.com/v1",
		APIKeyEnv: []string{"JDCLOUD_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "docs.jdcloud.com (OpenAI-compatible model service)",
	},

	// ---- Global aggregators and inference hosts ----
	{
		Name: "aihubmix", Protocol: ProtoOpenAIChat, BaseURL: "https://aihubmix.com/v1",
		APIKeyEnv: []string{"AIHUBMIX_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "docs.aihubmix.com (OpenAI-compatible base_url)",
	},
	{
		Name: "ai302", Protocol: ProtoOpenAIChat, BaseURL: "https://api.302.ai/v1",
		APIKeyEnv: []string{"AI302_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "doc.302.ai (OpenAI-compatible base_url api.302.ai/v1)",
	},
	{
		Name: "ppio", Protocol: ProtoOpenAIChat, BaseURL: "https://api.ppinfra.com/v3/openai",
		APIKeyEnv: []string{"PPIO_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "ppinfra.com/docs (OpenAI-compatible /v3/openai)",
	},
	{
		Name: "inference_net", Protocol: ProtoOpenAIChat, BaseURL: "https://api.inference.net/v1",
		APIKeyEnv: []string{"INFERENCE_NET_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "inference.net docs (OpenAI-compatible base_url)",
	},
	{
		Name: "anyscale", Protocol: ProtoOpenAIChat, BaseURL: "https://api.endpoints.anyscale.com/v1",
		APIKeyEnv: []string{"ANYSCALE_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "docs.anyscale.com (OpenAI-compatible endpoints)",
	},
	{
		Name: "upstage", Protocol: ProtoOpenAIChat, BaseURL: "https://api.upstage.ai/v1",
		APIKeyEnv: []string{"UPSTAGE_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "developers.upstage.ai (OpenAI-compatible base_url)",
	},
	{
		Name: "reka", Protocol: ProtoOpenAIChat, BaseURL: "https://api.reka.ai/v1",
		APIKeyEnv: []string{"REKA_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "docs.reka.ai (OpenAI-compatible base_url)",
	},
	{
		Name: "writer", Protocol: ProtoOpenAIChat, BaseURL: "https://api.writer.com/v1",
		APIKeyEnv: []string{"WRITER_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "dev.writer.com (OpenAI-compatible chat completions)",
	},
	{
		Name: "nousresearch", Protocol: ProtoOpenAIChat, BaseURL: "https://inference-api.nousresearch.com/v1",
		APIKeyEnv: []string{"NOUS_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "portal.nousresearch.com/docs (OpenAI-compatible base_url)",
	},
	{
		Name: "requesty", Protocol: ProtoOpenAIChat, BaseURL: "https://router.requesty.ai/v1",
		APIKeyEnv: []string{"REQUESTY_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "docs.requesty.ai (OpenAI-compatible router base_url)",
	},
	{
		Name: "unify", Protocol: ProtoOpenAIChat, BaseURL: "https://api.unify.ai/v0",
		APIKeyEnv: []string{"UNIFY_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "docs.unify.ai (OpenAI-compatible base_url)",
	},
	{
		Name: "portkey", Protocol: ProtoOpenAIChat, BaseURL: "https://api.portkey.ai/v1",
		APIKeyEnv: []string{"PORTKEY_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, StaticHeaders: []Header{{Name: "x-portkey-api-key", Value: ""}},
		Quirks:         QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "portkey.ai/docs (OpenAI-compatible gateway; x-portkey-api-key header)",
	},
	{
		Name: "gradient_ai", Protocol: ProtoOpenAIChat, BaseURL: "https://inference.do-ai.run/v1",
		APIKeyEnv: []string{"GRADIENT_AI_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "docs.digitalocean.com/products/gradient-ai-platform (OpenAI-compatible serverless inference)",
	},
	{
		Name: "ollama_cloud", Protocol: ProtoOpenAIChat, BaseURL: "https://ollama.com/v1",
		APIKeyEnv: []string{"OLLAMA_API_KEY"}, ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "ollama.com/blog/cloud-models (OpenAI-compatible api at ollama.com/v1)",
	},

	// ---- Self-hosted inference servers (base URL must be configured) ----
	{
		Name: "vllm", Protocol: ProtoOpenAIChat, BaseURL: "", ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthNone}, Quirks: QuirkDeveloperToSystem | QuirkStreamFalseExplicit,
		Classification: "config_only", Verification: "registered",
		Source: "docs.vllm.ai/en/latest/serving/openai_compatible_server.html (base_url must be configured)",
	},
	{
		Name: "sglang", Protocol: ProtoOpenAIChat, BaseURL: "", ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthNone}, Quirks: QuirkDeveloperToSystem | QuirkStreamFalseExplicit,
		Classification: "config_only", Verification: "registered",
		Source: "docs.sglang.ai/backend/openai_api_completions.html (base_url must be configured)",
	},
	{
		Name: "llamacpp", Protocol: ProtoOpenAIChat, BaseURL: "", ChatPath: "/chat/completions",
		Auth: AuthSpec{Kind: AuthNone}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "github.com/ggml-org/llama.cpp/tree/master/tools/server (OpenAI-compatible server)",
	},
	{
		Name: "tgi", Protocol: ProtoOpenAIChat, BaseURL: "", ChatPath: "/v1/chat/completions",
		Auth: AuthSpec{Kind: AuthNone}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "huggingface.co/docs/text-generation-inference (Messages API /v1/chat/completions)",
	},
	{
		Name: "mlx_lm", Protocol: ProtoOpenAIChat, BaseURL: "", ChatPath: "/v1/chat/completions",
		Auth: AuthSpec{Kind: AuthNone}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "github.com/ml-explore/mlx-lm (mlx_lm.server OpenAI-compatible API)",
	},
	{
		Name: "lmdeploy", Protocol: ProtoOpenAIChat, BaseURL: "", ChatPath: "/v1/chat/completions",
		Auth: AuthSpec{Kind: AuthNone}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "lmdeploy.readthedocs.io (api_server OpenAI-compatible endpoints)",
	},
	{
		Name: "openvino_model_server", Protocol: ProtoOpenAIChat, BaseURL: "", ChatPath: "/v3/chat/completions",
		Auth: AuthSpec{Kind: AuthNone}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "docs.openvino.ai (OVMS OpenAI-compatible chat completions)",
	},
	{
		Name: "triton_openai", Protocol: ProtoOpenAIChat, BaseURL: "", ChatPath: "/v1/chat/completions",
		Auth: AuthSpec{Kind: AuthNone}, Quirks: QuirkDeveloperToSystem,
		Classification: "config_only", Verification: "registered",
		Source: "docs.nvidia.com/deeplearning/triton-inference-server (OpenAI-compatible frontend)",
	},

	{
		Name: "openai_responses", Protocol: ProtoOpenAIResponses, BaseURL: "https://api.openai.com/v1",
		APIKeyEnv: []string{"OPENAI_API_KEY"}, ChatPath: "/responses",
		Auth: AuthSpec{Kind: AuthBearer}, Quirks: 0,
		Classification: "protocol_engine", Verification: "registered",
		Source: "platform.openai.com/docs/api-reference/responses (stateless outbound adapter, experimental)",
	},
	// ---- Providers whose auth/token is supplied by Baton's credential seam ----
	{
		Name: "vertex_ai", Protocol: ProtoGeminiGenerateContent,
		BaseURL:  "https://{region}-aiplatform.googleapis.com/v1/projects/{project}/locations/{region}/publishers/google",
		ChatPath: "/models/{model}:generateContent", StreamPath: "/models/{model}:streamGenerateContent",
		StreamQuery: "alt=sse",
		Auth:        AuthSpec{Kind: AuthBearer}, Quirks: 0,
		Classification: "protocol_engine", Verification: "registered",
		Source: "cloud.google.com/vertex-ai/generative-ai/docs (Bearer access token; PROJECT and REGION required)",
	},
	{
		Name: "vertex_ai_beta", Protocol: ProtoGeminiGenerateContent,
		BaseURL:  "https://{region}-aiplatform.googleapis.com/v1beta1/projects/{project}/locations/{region}/publishers/google",
		ChatPath: "/models/{model}:generateContent", StreamPath: "/models/{model}:streamGenerateContent",
		StreamQuery:    "alt=sse",
		Auth:           AuthSpec{Kind: AuthBearer},
		Classification: "protocol_engine", Verification: "registered",
		Source: "cloud.google.com/vertex-ai/generative-ai/docs (v1beta1; alias deployment of vertex_ai)",
	},
	{
		Name: "watsonx", Protocol: ProtoOpenAIChat, BaseURL: "",
		ChatPath: "/ml/v1/text/chat", StreamPath: "/ml/v1/text/chat_stream",
		StreamQuery:    "version=2024-03-13",
		Auth:           AuthSpec{Kind: AuthBearer},
		DropParams:     []string{"max_completion_tokens", "parallel_tool_calls", "stream_options", "user"},
		RenameParams:   []Rename{{From: "tool_choice", To: "tool_choice_option"}},
		Classification: "param_transform", Verification: "registered",
		Source: "ibm.com/docs/watsonx (chat/chat_stream, version query, Bearer IAM token; base URL required)",
	},
}
