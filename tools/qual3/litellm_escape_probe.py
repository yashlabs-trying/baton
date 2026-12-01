"""Controlled local probe: does LiteLLM 1.111.1 normalize double-escaped tool
arguments that a direct OpenAI-compatible client passes through?

No external network, no API key. A loopback server returns fixed wire bytes.
Run with LiteLLM 1.111.1 importable (PYTHONPATH to its install target).
"""
import json
import os
import threading
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

os.environ.setdefault("LITELLM_LOCAL_MODEL_COST_MAP", "True")
os.environ.setdefault("LITELLM_TELEMETRY", "False")

CURRENT = {"arguments": ""}

# Cases are argument strings (the model's tool-call arguments as received).
CASES = {
    # Two backslashes + n: decoded JSON yields a literal backslash-n.
    "double_escaped_newline": '{"path":"a.py","content":"def f():\\\\n    return 1"}',
    # One backslash + n: valid JSON escape, decoded yields a real newline.
    "single_escaped_newline": '{"path":"a.py","content":"def f():\\n    return 1"}',
    # Ambiguous literal escapes that must not be rewritten.
    "regex_and_path": '{"path":"a.py","content":"pattern \\\\d+ at C:\\\\\\\\tmp"}',
    "plain": '{"path":"a.py","content":"no escapes here"}',
}


class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        n = int(self.headers.get("Content-Length", "0"))
        self.rfile.read(n)
        body = {
            "id": "c1",
            "object": "chat.completion",
            "created": 1,
            "model": "qwen-test",
            "choices": [{
                "index": 0,
                "message": {
                    "role": "assistant",
                    "content": None,
                    "tool_calls": [{
                        "id": "call_1",
                        "type": "function",
                        "function": {"name": "write_file", "arguments": CURRENT["arguments"]},
                    }],
                },
                "finish_reason": "tool_calls",
            }],
            "usage": {"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2},
        }
        wire = json.dumps(body).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(wire)))
        self.end_headers()
        self.wfile.write(wire)

    def log_message(self, *args):
        pass


def direct(base):
    req = urllib.request.Request(
        base + "/chat/completions",
        data=json.dumps({"model": "qwen-test", "messages": [{"role": "user", "content": "x"}]}).encode(),
        headers={"Content-Type": "application/json", "Authorization": "Bearer test"},
    )
    with urllib.request.urlopen(req) as r:
        body = json.loads(r.read())
    return body["choices"][0]["message"]["tool_calls"][0]["function"]["arguments"]


def via_litellm(base, provider="hosted_vllm"):
    import litellm
    r = litellm.completion(
        model=provider + "/qwen-test",
        api_base=base,
        api_key="test",
        messages=[{"role": "user", "content": "x"}],
        max_retries=0,
    )
    return r.choices[0].message.tool_calls[0].function.arguments


def main():
    srv = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    base = "http://127.0.0.1:%d" % srv.server_address[1]
    results = {}
    for name, args in CASES.items():
        CURRENT["arguments"] = args
        d = direct(base)
        for provider in ("hosted_vllm", "openai"):
            l = via_litellm(base, provider)
            results[name + "|" + provider] = {
                "input_arguments": args,
                "direct_arguments": d,
                "litellm_arguments": l,
                "litellm_changed": d != l,
                "input_double_backslash_n": "\\\\n" in args,
                "direct_double_backslash_n": "\\\\n" in d,
                "litellm_double_backslash_n": "\\\\n" in l,
            }
            print(name, provider, json.dumps(results[name + "|" + provider], indent=1))
    import importlib.metadata as md
    out = {"litellm_version": md.version("litellm"), "cases": results}
    print(json.dumps({"litellm_version": out["litellm_version"]}, indent=1))
    path = os.path.join(os.path.dirname(__file__), "litellm_1_111_1_escape_probe.json")
    with open(path, "w", encoding="utf-8") as f:
        json.dump(out, f, indent=1)
    print("wrote", path)
    srv.shutdown()


if __name__ == "__main__":
    main()

