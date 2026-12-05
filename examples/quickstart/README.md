# Quick start (no GPU)

Run Baton in front of `mock_upstream.py`, a deterministic OpenAI-compatible
server written with the Python standard library. Replace it with vLLM or
SGLang later by changing `backend.base_url` and `backend.model`.

**Needs:** the `baton` binary (release archive or `make build`), Python 3.8+,
curl. Run every command from the repository root or the archive root.

```bash
# 1. upstream (terminal 1)
python3 examples/quickstart/mock_upstream.py
# mock upstream listening on http://127.0.0.1:8000/v1

# 2. Baton (terminal 2)
export BATON_TOKEN=dev-token
./baton -config examples/quickstart/baton.yaml      # or bin/baton when built from source
# {"level":"INFO","msg":"baton listening","addr":"127.0.0.1:8080",...}

# 3. a request (terminal 3)
curl -s http://127.0.0.1:8080/v1/chat/completions \
  -H "Authorization: Bearer dev-token" -H "Content-Type: application/json" \
  -d '{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"Hello Baton"}]}'
```

Expected: HTTP 200 with
`"content":"Hello from the mock upstream. You said: Hello Baton"`.

Try more:

| Request | Expected |
|---|---|
| add `"stream":true` | SSE chunks ending with `data: [DONE]` |
| add a `tools` array | a `tool_calls` response whose arguments match the tool schema |
| put `bad-args` in the user message, with tools | HTTP 200, `X-Baton-Invalid-Output: delivered`, `X-Baton-Error-Code: schema_invalid`, and a `model_output_invalid` line in Baton's log |
| omit the `Authorization` header | HTTP 401 `invalid_api_key` |

Stop with Ctrl-C in each terminal. Baton drains in-flight requests (up to
`server.shutdown_timeout`, default 15 s) and exits 0.

The mock's behaviour is documented at the top of `mock_upstream.py`. It is a
test double, not a model; it exists so you can see what Baton does before you
have a GPU.
