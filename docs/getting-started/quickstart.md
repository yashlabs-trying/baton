# Quick start

This walkthrough runs Baton in front of a small mock upstream that behaves
like an OpenAI-compatible inference server. It needs no GPU and no model
download — only Python 3 (standard library) and `curl`. Every command and
output below was run against `0.3.0-rc.1`.

Run all commands from the root of an extracted
[release archive](installation.md#release-archives). In a source checkout,
run `make build` first and use `bin/baton` wherever this page says `./baton`.

## 1. Start the mock upstream

```bash
python3 examples/quickstart/mock_upstream.py &
```

It listens on `127.0.0.1:8000` and serves `/v1/chat/completions`,
`/v1/models` and `/health`. When a request declares tools it answers with a
call to the first tool; when the user message contains `bad-args` it sends an
argument with the wrong type, so you can see how Baton handles invalid model
output.

## 2. Start Baton

```bash
export BATON_TOKEN=dev-token
./baton -config examples/quickstart/baton.yaml &
```

Baton logs one JSON line and starts serving on `127.0.0.1:8080`:

```json
{"level":"INFO","msg":"baton listening","addr":"127.0.0.1:8080","model":"qwen2.5-0.5b-instruct","backend":"vllm","execution":"auto","mode":"strict","version":"0.3.0-rc.1 (…)"}
```

The config ([examples/quickstart/baton.yaml](../../examples/quickstart/baton.yaml))
requires a bearer token read from `BATON_TOKEN`, serves the shipped
`qwen2.5-0.5b-instruct` profile, and only allows upstream hosts on loopback.

## 3. A normal request

```bash
curl -s http://127.0.0.1:8080/v1/chat/completions \
  -H "Authorization: Bearer $BATON_TOKEN" -H "Content-Type: application/json" \
  -d '{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"Hello Baton"}]}'
```

```json
{"id":"chatcmpl-mock","object":"chat.completion","model":"qwen2.5-0.5b-instruct",
 "choices":[{"index":0,"message":{"role":"assistant","content":"Hello from the mock upstream. You said: Hello Baton"},"finish_reason":"stop"}],
 "usage":{"prompt_tokens":12,"completion_tokens":8,"total_tokens":20}, …}
```

Response headers include `X-Request-Id`, which also appears in Baton's log
records for that request.

## 4. Streaming

Add `"stream":true`:

```bash
curl -sN http://127.0.0.1:8080/v1/chat/completions \
  -H "Authorization: Bearer $BATON_TOKEN" -H "Content-Type: application/json" \
  -d '{"model":"qwen2.5-0.5b-instruct","stream":true,"messages":[{"role":"user","content":"Hello Baton"}]}'
```

```
data: {"id":"req_…","object":"chat.completion.chunk",…,"choices":[{"index":0,"delta":{"content":"Hello "},"finish_reason":null}]}
…
data: {"id":"req_…",…,"choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}

data: [DONE]
```

Text is forwarded as it arrives. A stream always ends with `[DONE]` or with a
typed error event.

## 5. A tool call

```bash
TOOLS='[{"type":"function","function":{"name":"get_weather","description":"Get weather",
  "parameters":{"type":"object","properties":{"city":{"type":"string"},"days":{"type":"integer"}},
  "required":["city","days"],"additionalProperties":false}}}]'

curl -s http://127.0.0.1:8080/v1/chat/completions \
  -H "Authorization: Bearer $BATON_TOKEN" -H "Content-Type: application/json" \
  -d "{\"model\":\"qwen2.5-0.5b-instruct\",\"messages\":[{\"role\":\"user\",\"content\":\"Weather in Paris?\"}],\"tools\":$TOOLS}"
```

```json
{"choices":[{"index":0,"message":{"role":"assistant","content":null,
  "tool_calls":[{"id":"call_…","type":"function","function":{"name":"get_weather","arguments":"{\"city\": \"example\", \"days\": 7}"}}]},
  "finish_reason":"tool_calls"}], …}
```

Baton parsed the arguments and validated them against the `parameters`
schema before returning them. With `"stream":true`, the call is released only
after validation, as complete deltas.

## 6. An invalid tool call

Put `bad-args` in the message. The mock sends `"days": "7"` (a string where
the schema requires an integer):

```bash
curl -s -D - -o /dev/null http://127.0.0.1:8080/v1/chat/completions \
  -H "Authorization: Bearer $BATON_TOKEN" -H "Content-Type: application/json" \
  -d "{\"model\":\"qwen2.5-0.5b-instruct\",\"messages\":[{\"role\":\"user\",\"content\":\"bad-args weather\"}],\"tools\":$TOOLS}"
```

```
HTTP/1.1 200 OK
X-Baton-Error-Code: schema_invalid
X-Baton-Invalid-Calls: 1
X-Baton-Invalid-Output: delivered
X-Baton-Tool-Call-Executed: false
X-Baton-Tool-Name: get_weather
```

Under the default policy (`reliability.invalid_output: deliver`) the model's
call is returned unchanged, flagged by headers, and Baton logs a content-free
record:

```json
{"level":"WARN","msg":"model_output_invalid","request_id":"req_…","policy":"deliver","action":"delivered","code":"schema_invalid","calls":1,"invalid_calls":1,"tool":"get_weather"}
```

With `invalid_output: reject` the same request returns **HTTP 422** with the
violations (see [error codes](../reference/error-codes.md)):

```json
{"error":{"message":"$.days: schema_type (expected integer, got string)","type":"gateway_error","code":"schema_invalid",
  "details":{"calls":[{"index":0,"name":"get_weather","valid":false,"code":"schema_invalid",
    "violations":[{"path":"$.days","code":"schema_type","detail":"expected integer, got string"}],…}]}}}
```

## 7. Errors

```bash
# no token → 401
curl -s http://127.0.0.1:8080/v1/chat/completions -H "Content-Type: application/json" -d '{}'
# {"error":{"message":"invalid or missing bearer token","type":"gateway_error","code":"invalid_api_key"}}

# unknown model → 400
curl -s http://127.0.0.1:8080/v1/chat/completions \
  -H "Authorization: Bearer $BATON_TOKEN" -H "Content-Type: application/json" \
  -d '{"model":"nope","messages":[{"role":"user","content":"hi"}]}'
# {"error":{"message":"model \"nope\" is not available; served models: qwen2.5-0.5b-instruct","type":"gateway_error","code":"model_not_found"}}
```

Stop the mock (`kill %1`) and send the normal request again: Baton returns
**502** `backend_unreachable` with `X-Baton-Dispatch: not_dispatched` (the
request never reached a model, so it is safe to retry), logs one
`request_failed` record, and `/readyz` turns 503.

## 8. Health, metrics and logs

```bash
curl -s http://127.0.0.1:8080/healthz    # {"status":"ok"}  — process is alive
curl -s http://127.0.0.1:8080/readyz     # {"status":"ready"} — upstream healthy, not draining
curl -s http://127.0.0.1:8080/metrics | grep '^baton_requests_total'
```

Baton logs failures, not every request: one `request_failed` record per 5xx,
one `model_output_invalid` record per invalid model output, and startup and
shutdown records. Request counts and latencies are in `/metrics`. Set
`telemetry.transport_trace: true` to log one record per upstream attempt.

## 9. Stop

```bash
kill %2      # Baton: drains in-flight requests, logs "shutting down", exits
kill %1      # the mock upstream, if you did not stop it in step 7
```

## Next

- Put Baton in front of a real model: [first deployment](first-deployment.md)
- Use it from Python, JavaScript or Go: [clients](../integrations/clients.md)
- Agent tool loop example: [examples/agent-tool-calling](../../examples/agent-tool-calling/)
