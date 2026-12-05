#!/usr/bin/env python3
"""Generate a Baton config for one research mock mode.

The mock selects behavior from the URL path. Baton has one configured backend per
process, so the harness starts one Baton instance per mode. This is a harness
constraint, not a production routing design.
"""
import argparse
import os
from pathlib import Path

MODES = {
    "ok": "/m/ok/c32",
    "okslow": "/m/ok/c64/d15/t200",
    "tool": "/m/tool",
    "ptool": "/m/ptool",
    "ptool_noindex": "/m/ptool_noindex",
    "ptool_interleave": "/m/ptool_interleave",
    "badargs": "/m/badargs",
    "notdone": "/m/notdone/c32",
    "midrst": "/m/midrst/c32/d5",
    "e429": "/m/e429",
    "e500": "/m/e500",
    "e503": "/m/e503",
    "rst": "/m/rst",
    "echo": "/m/echo",
    "dead": "/m/e503",
    "dead429": "/m/e429",
    "flaky2": "/m/flaky2",
    "cancel": "/m/ok/c400/d10",
}

TEMPLATE = """server:
  addr: "127.0.0.1:{port}"
  max_body_bytes: 16777216
  read_header_timeout: 10s
  read_timeout: 30s
  write_timeout: 0s
  request_timeout: 60s
  max_header_bytes: 32768
  profiles_dir: "{profiles}"
auth:
  required: true
  tokens:
    - token: "sk-bench-1234"
      id: bench
      tenant: bench
model:
  id: "qwen2.5-0.5b-instruct"
  execution: native
  aliases: ["{mode}"]
backend:
  name: "mock-{mode}"
  type: openai
  base_url: "http://127.0.0.1:9000{mock_path}"
  model: "mock"
  timeout: 60s
  max_response_bytes: 16777216
  max_retries: 0
  retry_backoff: 10ms
  capabilities:
    native_tool_parsing: true
    structured_output: true
    raw_completion: false
    usage: true
    cancellation: true
reliability:
  mode: strict
  max_buffer_bytes: 8388608
  max_tool_calls: 32
  max_json_depth: 64
  max_tools: 32
  regeneration:
    enabled: {regen}
    max_attempts: {max_attempts}
  repair:
    escape_control_chars: true
    remove_trailing_comma: true
    close_containers: true
    max_closers: 8
  budgets:
    enabled: false
security:
  max_concurrent: 512
  max_concurrent_per_tenant: 512
  rate_limit_rps: 0
  rate_limit_burst: 0
  allowed_backend_hosts: ["127.0.0.1"]
  tool_allowlist: []
  max_tool_schema_bytes: 262144
  allow_prompt_persistence: false
sessions:
  enabled: false
telemetry:
  log_level: "error"
  metrics: true
  otlp_endpoint: ""
  service_name: "baton-{mode}"
"""


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--mode", required=True)
    ap.add_argument("--port", type=int, default=8100)
    ap.add_argument("--out", required=True)
    ap.add_argument("--regen", action="store_true")
    ap.add_argument("--max-attempts", type=int, default=1)
    ap.add_argument("--profiles", default="/mnt/c/Users/yashs/baton-phase6-5/profiles/models")
    a = ap.parse_args()
    if a.mode not in MODES:
        raise SystemExit("unknown mode " + a.mode)
    text = TEMPLATE.format(port=a.port, profiles=a.profiles, mode=a.mode,
                           mock_path=MODES[a.mode], regen="true" if a.regen else "false",
                           max_attempts=a.max_attempts if a.regen else 0)
    Path(a.out).parent.mkdir(parents=True, exist_ok=True)
    Path(a.out).write_text(text, encoding="utf-8")
    print(a.out)


if __name__ == "__main__":
    main()
