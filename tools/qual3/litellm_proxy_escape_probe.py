"""Reproduce the Q2 LiteLLM proxy path against a loopback mock.

Starts a mock OpenAI upstream, a LiteLLM 1.111.1 proxy using the same
hosted_vllm config shape as Q2, and compares the tool-call arguments returned
through the proxy with the raw upstream arguments. No external network.
"""
import json
import os
import subprocess
import sys
import tempfile
import threading
import time
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

os.environ.setdefault("LITELLM_LOCAL_MODEL_COST_MAP", "True")
os.environ.setdefault("LITELLM_TELEMETRY", "False")
os.environ.setdefault("LITELLM_MASTER_KEY", "sk-q3-probe")

ARGS_IN = '{"path":"a.py","content":"def f():\\\\n    return 1"}'  # two backslashes + n
WIRE_RESPONSE = {
    "id": "c1", "object": "chat.completion", "created": 1, "model": "qwen-test",
    "choices": [{
        "index": 0,
        "message": {
            "role": "assistant", "content": None,
            "tool_calls": [{"id": "call_1", "type": "function",
                            "function": {"name": "write_file", "arguments": ARGS_IN}}],
        },
        "finish_reason": "tool_calls",
    }],
    "usage": {"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2},
}


class Mock(BaseHTTPRequestHandler):
    def do_POST(self):
        n = int(self.headers.get("Content-Length", "0"))
        self.rfile.read(n)
        wire = json.dumps(WIRE_RESPONSE).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(wire)))
        self.end_headers()
        self.wfile.write(wire)

    def log_message(self, *args):
        pass


def wait_proxy(url, timeout=60):
    end = time.time() + timeout
    while time.time() < end:
        try:
            with urllib.request.urlopen(url, timeout=2):
                return True
        except Exception:
            time.sleep(0.5)
    return False


def main():
    mock = ThreadingHTTPServer(("127.0.0.1", 0), Mock)
    threading.Thread(target=mock.serve_forever, daemon=True).start()
    up = "http://127.0.0.1:%d/v1" % mock.server_address[1]
    cfg = tempfile.NamedTemporaryFile("w", suffix=".yaml", delete=False)
    cfg.write("model_list:\n")
    cfg.write("  - model_name: qwen-test\n")
    cfg.write("    litellm_params:\n")
    cfg.write("      model: hosted_vllm/qwen-test\n")
    cfg.write("      api_base: %s\n" % up)
    cfg.write("      api_key: test\n")
    cfg.close()
    port = 4011
    proc = subprocess.Popen(
        [sys.executable, "-m", "litellm.proxy.proxy_cli", "--config", cfg.name,
         "--host", "127.0.0.1", "--port", str(port)],
        env=os.environ.copy(), stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
    )
    try:
        base = "http://127.0.0.1:%d" % port
        if not wait_proxy(base + "/health/readiness"):
            print("proxy did not become ready")
            return 2
        from openai import OpenAI
        client = OpenAI(base_url=base, api_key="sk-q3-probe")
        r = client.chat.completions.create(
            model="qwen-test",
            messages=[{"role": "user", "content": "x"}],
            max_tokens=32, temperature=0,
        )
        args = r.choices[0].message.tool_calls[0].function.arguments
        print("upstream_arguments =", repr(ARGS_IN))
        print("proxy_arguments    =", repr(args))
        print("proxy_changed      =", args != ARGS_IN)
        out = {
            "litellm_version": __import__("importlib.metadata", fromlist=["version"]).version("litellm"),
            "config_shape": "hosted_vllm + LiteLLM proxy, Q2 shape",
            "upstream_arguments": ARGS_IN,
            "proxy_arguments": args,
            "proxy_changed": args != ARGS_IN,
        }
        path = os.path.join(os.path.dirname(__file__), "litellm_1_111_1_proxy_escape.json")
        with open(path, "w", encoding="utf-8") as f:
            json.dump(out, f, indent=1)
        print("wrote", path)
        return 0
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=10)
        except subprocess.TimeoutExpired:
            proc.kill()
        mock.shutdown()
        os.unlink(cfg.name)


if __name__ == "__main__":
    sys.exit(main())

