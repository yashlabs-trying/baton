"""Condition adapters: direct backend, Baton proxy, optional LiteLLM."""

from __future__ import annotations

import json
import os
import shutil
import socket
import subprocess
import sys
import tempfile
import time
from dataclasses import dataclass, field
from pathlib import Path

from . import httpclient

REPO_ROOT = Path(__file__).resolve().parents[2]


def free_port():
    s = socket.socket()
    s.bind(("127.0.0.1", 0))
    port = s.getsockname()[1]
    s.close()
    return port


def wait_ready(url, timeout=20.0):
    deadline = time.time() + timeout
    while time.time() < deadline:
        res = httpclient.get(url, timeout=1.0)
        if res.status and 200 <= res.status < 300:
            return True
        time.sleep(0.1)
    return False


@dataclass
class Condition:
    name: str
    kind: str  # direct|baton|litellm
    base_url: str = ""
    api_key: str = ""
    model: str = "batonbench-mock"
    protocol: str = "openai"
    enabled: bool = True
    reason: str = ""
    process: subprocess.Popen | None = None
    log_path: Path | None = None
    config_path: Path | None = None
    extra: dict = field(default_factory=dict)

    def headers(self):
        if self.api_key:
            return {"Authorization": "Bearer " + self.api_key}
        return {}

    def chat_url(self):
        if self.protocol == "anthropic":
            return self.base_url.rstrip("/") + "/v1/messages"
        return self.base_url.rstrip("/") + "/v1/chat/completions"

    def close(self):
        if self.process and self.process.poll() is None:
            self.process.terminate()
            try:
                self.process.wait(timeout=5)
            except subprocess.TimeoutExpired:
                self.process.kill()
                self.process.wait(timeout=5)


def baton_binary(build=True):
    env_bin = os.environ.get("BATON_BIN")
    if env_bin:
        return Path(env_bin)
    exe = "baton.exe" if sys.platform.startswith("win") else "baton"
    path = REPO_ROOT / "bin" / exe
    if path.exists():
        return path
    if not build:
        raise RuntimeError("baton binary not found at %s; run `go build -o bin/%s ./cmd/gateway`" % (path, exe))
    go = os.environ.get("GO", "go")
    path.parent.mkdir(parents=True, exist_ok=True)
    subprocess.run([go, "build", "-o", str(path), "./cmd/gateway"], cwd=REPO_ROOT, check=True)
    return path


def baton_config(mock_url, profile, recovery_enabled, retries, max_body, addr):
    regen = "max_attempts: 1" if recovery_enabled else "max_attempts: 0"
    return """server:
  addr: "{addr}"
  max_body_bytes: {max_body}
  read_header_timeout: 5s
  read_timeout: 30s
  idle_timeout: 60s
  shutdown_timeout: 5s
  request_timeout: 20s
  max_header_bytes: 32768
  profiles_dir: "{profiles}"
auth:
  required: true
  tokens:
    - token: "batonbench-token"
      id: bench
      tenant: bench
model:
  id: "{profile}"
  execution: native
backend:
  name: mock
  type: openai
  base_url: "{mock}"
  model: "batonbench-mock"
  timeout: 15s
  max_response_bytes: 8388608
  max_retries: {retries}
  retry_backoff: 5ms
  capabilities:
    native_tool_parsing: true
    structured_output: true
    raw_completion: false
    usage: true
    cancellation: true
reliability:
  mode: strict
  max_buffer_bytes: 2097152
  max_tool_calls: 16
  max_json_depth: 64
  max_tools: 16
  regeneration:
    enabled: {regen_enabled}
    {regen}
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
  allowed_backend_hosts:
    - 127.0.0.1
  tool_allowlist: []
  max_tool_schema_bytes: 262144
  allow_prompt_persistence: false
sessions:
  enabled: false
telemetry:
  log_level: "error"
  metrics: true
  otlp_endpoint: ""
  service_name: "batonbench"
""".format(addr=addr, max_body=max_body, profiles=(REPO_ROOT / "profiles" / "models").as_posix(),
           profile=profile, mock=mock_url, retries=retries,
           regen_enabled="true" if recovery_enabled else "false", regen=regen)


def start_baton(mock_url, profile, name, recovery_enabled, retries=0, max_body=1 << 20, workdir=None):
    binary = baton_binary()
    port = free_port()
    addr = "127.0.0.1:%d" % port
    tmp = Path(workdir or tempfile.mkdtemp(prefix="batonbench-"))
    cfg = tmp / ("%s.yaml" % name)
    cfg.write_text(baton_config(mock_url, profile, recovery_enabled, retries, max_body, addr), encoding="utf-8")
    log = tmp / ("%s.log" % name)
    fh = open(log, "w", encoding="utf-8")
    proc = subprocess.Popen([str(binary), "-config", str(cfg)], cwd=str(REPO_ROOT),
                            stdout=fh, stderr=subprocess.STDOUT)
    cond = Condition(name=name, kind="baton", base_url="http://" + addr, api_key="batonbench-token",
                     model=profile, process=proc, log_path=log, config_path=cfg)
    if not wait_ready(cond.base_url + "/healthz", timeout=20):
        proc.terminate()
        raise RuntimeError("baton %s did not become ready; log: %s\n%s" % (name, log, log.read_text(errors="replace")[-2000:]))
    cond.extra["port"] = port
    return cond


def direct_condition(mock_url):
    return Condition(name="direct", kind="direct", base_url=mock_url, model="batonbench-mock")


def litellm_condition():
    url = os.environ.get("LITELLM_BASE_URL") or os.environ.get("BATONBENCH_LITELLM_URL")
    if not url:
        return Condition(name="litellm", kind="litellm", enabled=False,
                         reason="LITELLM_BASE_URL is not set; LiteLLM was not tested")
    return Condition(name="litellm", kind="litellm", base_url=url,
                     api_key=os.environ.get("LITELLM_API_KEY", ""),
                     model=os.environ.get("LITELLM_MODEL", "batonbench-mock"))


def cleanup_workdirs(conditions):
    for c in conditions:
        if c.config_path and c.config_path.exists():
            shutil.rmtree(c.config_path.parent, ignore_errors=True)
