#!/usr/bin/env python3
"""Write the gateway configs for final qualification. All point at vLLM 127.0.0.1:8000."""
import json, os
D = "/workspace/fq/conf"; os.makedirs(D, exist_ok=True)
BASE = """server:
  addr: "127.0.0.1:{port}"
  max_body_bytes: 16777216
  read_header_timeout: 10s
  read_timeout: 30s
  request_timeout: 300s
  max_header_bytes: 32768
  profiles_dir: "/workspace/fq/bin/profiles/models"
auth:
  required: true
  tokens:
    - token: "local"
      id: q
      tenant: q
    - token: "tenant2"
      id: q2
      tenant: t2
model:
  id: "qwen2.5-7b-instruct-awq"
  execution: native
backend:
  name: vllm
  type: openai
  base_url: "http://127.0.0.1:8000"
  model: "qwen2.5-7b-instruct-awq"
  timeout: 600s
  connection_replay: {{mode: off}}
  capabilities:
    native_tool_parsing: true
    structured_output: true
    raw_completion: true
    usage: true
    cancellation: true
reliability:
  mode: strict
  max_buffer_bytes: 16777216
  max_tool_calls: 64
  max_json_depth: 64
  max_tools: 1024
  regeneration: {{enabled: false, max_attempts: 0, suppress_ineffective: false}}
  tool_argument_repair: {repair}
  repair: {{escape_control_chars: true, remove_trailing_comma: true, close_containers: true, max_closers: 8}}
  schema_cache_entries: 256
  schema_cache_bytes: 8388608
security:
  max_concurrent: 256
  max_concurrent_per_tenant: 256
  rate_limit_rps: 0
  rate_limit_burst: 0
  allowed_backend_hosts: ["127.0.0.1", "localhost"]
  max_tool_schema_bytes: 8388608
sessions: {{enabled: false}}
telemetry: {{log_level: "info", metrics: true, transport_trace: true}}
schema_intelligence: {{mode: off}}
{catalog}"""
OFF = "{enabled: false}"
ON = "{enabled: true, tools: [write_file], fields: [content]}"
def cat(k): return f"tool_catalog: {{mode: experimental, min_tools: 20, k: {k}, core: [__core_none__]}}\n"
for name, port, repair, catalog in [
    ("baton_transparent", 18002, OFF, ""),
    ("baton_repair", 18003, ON, ""),
    ("baton_k8", 18004, OFF, cat(8)),
    ("baton_k16", 18005, OFF, cat(16)),
]:
    open(f"{D}/{name}.yaml", "w").write(BASE.format(port=port, repair=repair, catalog=catalog))
open(f"{D}/litellm.yaml", "w").write("""model_list:
  - model_name: qwen2.5-7b-instruct-awq
    litellm_params:
      model: openai/qwen2.5-7b-instruct-awq
      api_base: http://127.0.0.1:8000/v1
      api_key: none
      timeout: 600
general_settings:
  master_key: local
litellm_settings:
  drop_params: true
""")
os.makedirs("/workspace/fq/bifrost_app", exist_ok=True)
b = json.load(open("/workspace/fq/bin/bifrost_config.json"))
b["providers"]["openai"]["network_config"]["base_url"] = "http://127.0.0.1:8000"
b["providers"]["openai"]["network_config"]["default_request_timeout_in_seconds"] = 600
json.dump(b, open("/workspace/fq/bifrost_app/config.json", "w"), indent=1)
print("ok")
