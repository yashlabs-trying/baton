#!/usr/bin/env python3
"""Shared process/config helpers for the Phase 6.5 Baton-vs-LiteLLM harness."""
import json
import os
import signal
import subprocess
import time
import urllib.error
import urllib.request
from pathlib import Path

ROOT = Path(os.environ.get("BATON65_ROOT", "/home/yashs/baton65-research"))
BATON_BIN = ROOT / "harness/bin/baton"
MOCK_BIN = ROOT / "harness/bin/mock"
LOADGEN = ROOT / "harness/bin/loadgen"
GOREF = ROOT / "harness/bin/goref"
VENV = ROOT / "venv-litellm"
PROFILES = "/mnt/c/Users/yashs/baton-phase6-5/profiles/models"
LOGS = ROOT / "logs"
LOGS.mkdir(parents=True, exist_ok=True)
MOCK = "http://127.0.0.1:9000"
BATON_PORT = 8100

MODES = {
    "ok": "/m/ok/c32", "okslow": "/m/ok/c64/d15/t200", "tool": "/m/tool",
    "ptool": "/m/ptool", "ptool_noindex": "/m/ptool_noindex",
    "ptool_interleave": "/m/ptool_interleave", "badargs": "/m/badargs",
    "notdone": "/m/notdone/c32", "midrst": "/m/midrst/c32/d5",
    "e429": "/m/e429", "e500": "/m/e500", "e503": "/m/e503", "rst": "/m/rst",
    "echo": "/m/echo", "dead": "/m/e503", "dead429": "/m/e429",
    "flaky2": "/m/flaky2", "cancel": "/m/ok/c400/d10",
}

CONFIG = """server:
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
  max_retries: {retries}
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


def http_get(url, timeout=2):
    try:
        with urllib.request.urlopen(url, timeout=timeout) as r:
            return r.status, r.read()
    except urllib.error.HTTPError as exc:
        return exc.code, exc.read()
    except Exception as exc:  # noqa: BLE001
        return 0, str(exc).encode()


def wait_http(url, timeout=25):
    end = time.time() + timeout
    while time.time() < end:
        status, _ = http_get(url, timeout=1)
        if 200 <= status < 500:
            return True
        time.sleep(0.15)
    return False


def start(cmd, log_name, pin=None, env=None):
    LOGS.mkdir(parents=True, exist_ok=True)
    log = open(LOGS / log_name, "ab")
    full = (["taskset", "-c", str(pin)] if pin is not None else []) + cmd
    p = subprocess.Popen(full, stdout=log, stderr=subprocess.STDOUT, env=env)
    p._log = log  # type: ignore[attr-defined]
    return p


def stop(p):
    if p is None or p.poll() is not None:
        return
    p.send_signal(signal.SIGTERM)
    try:
        p.wait(timeout=5)
    except subprocess.TimeoutExpired:
        p.kill()
        p.wait(timeout=5)
    try:
        p._log.close()  # type: ignore[attr-defined]
    except Exception:  # noqa: BLE001
        pass


def start_mock():
    p = start([str(MOCK_BIN), "-addr", "127.0.0.1:9000"], "mock.log", pin=1)
    if not wait_http(MOCK + "/stats"):
        stop(p)
        raise RuntimeError("mock did not start")
    return p


def start_goref():
    p = start([str(GOREF), "-addr", "127.0.0.1:4100", "-routes", str(ROOT / "configs/goref_routes.json")],
              "goref.log", pin=0)
    if not wait_http("http://127.0.0.1:4100/v1/models"):
        stop(p)
        raise RuntimeError("goref did not start")
    return p


def baton_config(mode, port=BATON_PORT, regen=False, retries=0, path=None):
    path = path or (ROOT / "configs" / ("baton_%s.yaml" % mode))
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(CONFIG.format(port=port, profiles=PROFILES, mode=mode,
                                  mock_path=MODES[mode], regen="true" if regen else "false",
                                  max_attempts=1 if regen else 0, retries=retries), encoding="utf-8")
    return path


def start_baton(mode, regen=False, retries=0, port=BATON_PORT, tag="baseline"):
    cfg = baton_config(mode, port=port, regen=regen, retries=retries,
                       path=ROOT / "configs" / ("baton_%s_%s.yaml" % (mode, tag)))
    p = start([str(BATON_BIN), "-config", str(cfg)], "baton_%s_%s.log" % (mode, tag), pin=0)
    if not wait_http("http://127.0.0.1:%d/healthz" % port):
        stop(p)
        raise RuntimeError("baton did not start for mode " + mode)
    return p, cfg


def start_litellm(config, port=4000):
    env = {
        "PATH": "/usr/bin:/bin:%s/bin" % VENV,
        "HOME": "/tmp/gwhome", "LANG": "C.UTF-8",
        "LITELLM_LOCAL_MODEL_COST_MAP": "True", "LITELLM_MODE": "PRODUCTION",
        "LITELLM_LOG": "ERROR", "DISABLE_SCHEMA_UPDATE": "True",
        "LITELLM_DONT_SHOW_FEEDBACK_BOX": "True",
    }
    p = start([str(VENV / "bin/litellm"), "--config", str(ROOT / "configs" / config),
               "--host", "127.0.0.1", "--port", str(port), "--num_workers", "1"],
              "litellm_%s.log" % config.replace(".yaml", ""), pin=0, env=env)
    if not wait_http("http://127.0.0.1:%d/v1/models" % port, timeout=40):
        stop(p)
        raise RuntimeError("litellm did not start")
    return p


def reset_mock():
    try:
        urllib.request.urlopen(urllib.request.Request(MOCK + "/reset", method="POST"), timeout=5).read()
    except Exception:  # noqa: BLE001
        pass


def mock_stats():
    try:
        return json.loads(urllib.request.urlopen(MOCK + "/stats", timeout=5).read())
    except Exception:  # noqa: BLE001
        return {"attempts": {}}


def loadgen(url, args, timeout=180):
    cmd = ["taskset", "-c", "1", str(LOADGEN), "-url", url] + args
    p = subprocess.run(cmd, capture_output=True, text=True, timeout=timeout)
    try:
        return json.loads(p.stdout)
    except Exception:  # noqa: BLE001
        return {"error": "loadgen parse", "stdout": p.stdout[-2000:], "stderr": p.stderr[-2000:]}


