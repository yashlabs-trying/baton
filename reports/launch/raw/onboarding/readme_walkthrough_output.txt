+ VERSION=0.3.0-rc.1
+ OS=linux
+ ARCH=amd64
+ cp srv/baton_0.3.0-rc.1_linux_amd64.tar.gz srv/SHA256SUMS .
+ grep ' baton_0.3.0-rc.1_linux_amd64.tar.gz$' SHA256SUMS
+ sha256sum -c -
baton_0.3.0-rc.1_linux_amd64.tar.gz: OK
+ tar xzf baton_0.3.0-rc.1_linux_amd64.tar.gz
+ cd baton_0.3.0-rc.1_linux_amd64
+ ./baton -version
baton 0.3.0-rc.1 (cd5af0d6bfbc2b99e75041523b040b9e2e740a94, 2026-12-05T09:49:52Z, go1.26.11)
+ sleep 0.5
+ python3 examples/quickstart/mock_upstream.py
mock upstream listening on http://127.0.0.1:8000/v1 (Ctrl-C to stop)
+ export BATON_TOKEN=dev-token
+ BATON_TOKEN=dev-token
+ ./baton -config examples/quickstart/baton.yaml
+ sleep 0.8
+ curl -s http://127.0.0.1:8080/v1/chat/completions -H 'Authorization: Bearer dev-token' -H 'Content-Type: application/json' -d '{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"Hello Baton"}]}'
{"id":"chatcmpl-mock","object":"chat.completion","created":1796464372,"model":"qwen2.5-0.5b-instruct","choices":[{"index":0,"message":{"role":"assistant","content":"Hello from the mock upstream. You said: Hello Baton"},"finish_reason":"stop"}],"usage":{"prompt_tokens":12,"completion_tokens":8,"total_tokens":20}}
+ echo

+ curl -sN http://127.0.0.1:8080/v1/chat/completions -H 'Authorization: Bearer dev-token' -H 'Content-Type: application/json' -d '{"model":"qwen2.5-0.5b-instruct","stream":true,"messages":[{"role":"user","content":"Hello Baton"}]}'
+ tail -3

data: [DONE]

+ T='[{"type":"function","function":{"name":"get_weather","parameters":{"type":"object","properties":{"city":{"type":"string"},"days":{"type":"integer"}},"required":["city","days"]}}}]'
+ curl -s http://127.0.0.1:8080/v1/chat/completions -H 'Authorization: Bearer dev-token' -H 'Content-Type: application/json' -d '{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"Weather?"}],"tools":[{"type":"function","function":{"name":"get_weather","parameters":{"type":"object","properties":{"city":{"type":"string"},"days":{"type":"integer"}},"required":["city","days"]}}}]}'
{"id":"chatcmpl-mock","object":"chat.completion","created":1796464372,"model":"qwen2.5-0.5b-instruct","choices":[{"index":0,"message":{"role":"assistant","content":null,"tool_calls":[{"id":"call_1796464372930","type":"function","function":{"name":"get_weather","arguments":"{\"city\": \"example\", \"days\": 7}"}}]},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":12,"completion_tokens":8,"total_tokens":20}}
+ echo

+ curl -s -D - -o /dev/null http://127.0.0.1:8080/v1/chat/completions -H 'Authorization: Bearer dev-token' -H 'Content-Type: application/json' -d '{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"bad-args"}],"tools":[{"type":"function","function":{"name":"get_weather","parameters":{"type":"object","properties":{"city":{"type":"string"},"days":{"type":"integer"}},"required":["city","days"]}}}]}'
+ grep -i x-baton
X-Baton-Attempts: 1
X-Baton-Error-Category: model_tool_call
X-Baton-Error-Code: schema_invalid
X-Baton-Invalid-Calls: 1
X-Baton-Invalid-Output: delivered
X-Baton-Physical-Attempts: 1
X-Baton-Tool-Call-Executed: false
X-Baton-Tool-Name: get_weather
X-Baton-Usage-Measured: true
X-Baton-Usage-Source: backend
+ curl -s http://127.0.0.1:8080/v1/chat/completions -H 'Content-Type: application/json' -d '{}'
{"error":{"message":"invalid or missing bearer token","type":"gateway_error","code":"invalid_api_key"}}
+ echo

+ cat baton.log
{"time":"2026-12-05T15:22:51.929502376+05:30","level":"INFO","msg":"baton listening","addr":"127.0.0.1:8080","model":"qwen2.5-0.5b-instruct","backend":"vllm","routes":0,"execution":"auto","mode":"strict","version":"0.3.0-rc.1 (cd5af0d6bfbc2b99e75041523b040b9e2e740a94, 2026-12-05T09:49:52Z, go1.26.11)"}
{"time":"2026-12-05T15:22:53.022346089+05:30","level":"WARN","msg":"model_output_invalid","request_id":"req_ee8be4fbd32d7a1af6bb5699","policy":"deliver","action":"delivered","code":"schema_invalid","calls":1,"invalid_calls":1,"tool":"get_weather"}
+ kill %2
+ wait %2
+ echo 'baton exit=0'
baton exit=0
+ tail -1 baton.log
{"time":"2026-12-05T15:22:53.031871493+05:30","level":"INFO","msg":"shutting down"}
+ kill %1
