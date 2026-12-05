# First deployment: Baton in front of vLLM

This is the setup Baton was live-qualified on: vLLM 0.34.0 serving
Qwen2.5-7B-Instruct-AWQ with the Hermes tool parser, Baton on the same host.
For other servers see [SGLang](../integrations/sglang.md) and
[llama.cpp](../integrations/llamacpp.md); for other models see
[custom models](../configuration/upstreams.md#models-and-profiles).

## 1. Start vLLM

```bash
vllm serve Qwen/Qwen2.5-7B-Instruct-AWQ \
  --served-model-name qwen2.5-7b-instruct-awq \
  --max-model-len 16384 \
  --enable-auto-tool-choice --tool-call-parser hermes \
  --enable-prefix-caching \
  --host 127.0.0.1 --port 8000
```

`--enable-auto-tool-choice` and a `--tool-call-parser` that matches the model
are required for tool calls on the native path. Binding vLLM to `127.0.0.1`
keeps it reachable only through Baton.

## 2. Configure Baton

[examples/vllm/baton.yaml](../../examples/vllm/baton.yaml):

```yaml
server:
  addr: "127.0.0.1:8080"
  profiles_dir: "profiles/models"
auth:
  required: true
  tokens: [{token_env: BATON_TOKEN, id: dev, tenant: dev}]
model:
  id: qwen2.5-7b-instruct-awq      # shipped profile
  execution: native                # vLLM parses tool calls
backend:
  name: vllm                       # self-hosted: pooled connections close after 4 s idle
  type: openai
  base_url: "http://127.0.0.1:8000"
  api_key_env: VLLM_API_KEY        # only if vLLM was started with --api-key
  model: qwen2.5-7b-instruct-awq   # must equal vLLM --served-model-name
  timeout: 600s
security:
  allowed_backend_hosts: ["127.0.0.1"]
```

Validate it, then start Baton from the archive or repository root:

```bash
./batonctl configcheck -config examples/vllm/baton.yaml
export BATON_TOKEN="$(openssl rand -hex 32)"
./baton -config examples/vllm/baton.yaml
```

## 3. Check it

```bash
curl -s http://127.0.0.1:8080/readyz        # {"status":"ready"} once vLLM answers
BATON_MODEL=qwen2.5-7b-instruct-awq bash examples/curl/requests.sh
```

[examples/curl/requests.sh](../../examples/curl/requests.sh) checks health
and the model list, then sends a plain, a streamed and a tool-call request,
and finally an unauthenticated request that must return 401.

## 4. Point your agent at Baton

Set the agent's OpenAI base URL to `http://127.0.0.1:8080/v1` and its API key
to `$BATON_TOKEN`. Clients can use the profile id, vLLM's served name,
`default`, or any name in `model.aliases` as the model.

## 5. Before exposing it

Work through the [production checklist](../deployment/production-checklist.md):
long random tokens, TLS, `allowed_backend_hosts`, limits sized to your GPU,
`/metrics` kept on a private network, and a decision on
`reliability.invalid_output` (`deliver` keeps the behaviour of calling vLLM
directly; `reject` turns invalid tool calls into HTTP 422).

These commands match the qualification run's recorded vLLM invocation
(`reports/final-qualification/REPRODUCIBILITY.md`). They were not re-run on a
GPU for `0.3.0-rc.1`.
