# SGLang

**Status: adapter tested against mocks; not live-tested.** SGLang serves the
same OpenAI-compatible API as vLLM, and Baton's native path uses only that
API, but no SGLang server has been run behind this release.

Config: [configs/sglang.yaml](../../configs/sglang.yaml).

```bash
python -m sglang.launch_server \
  --model-path Qwen/Qwen2.5-7B-Instruct-AWQ \
  --served-model-name qwen2.5-7b-instruct-awq \
  --tool-call-parser qwen25 \
  --host 127.0.0.1 --port 30000

export BATON_TOKEN=dev-token
./baton -config configs/sglang.yaml
```

Check SGLang's documentation for the tool-call parser name that matches your
model and SGLang version; Baton needs the server to return structured
`tool_calls` (`capabilities.native_tool_parsing: true`).

Notes:

- `backend.name: sglang` selects the self-hosted connection defaults (4 s
  idle timeout).
- `backend.model` must equal `--served-model-name`.
- `backend.cache_isolation` uses vLLM's `cache_salt` field and is not
  supported for SGLang.

If you run Baton with SGLang, a [benchmark report](../../.github/ISSUE_TEMPLATE/benchmark_report.yml)
or an issue with what worked helps move this integration to "tested".
