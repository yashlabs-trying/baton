"""Compare the exact upstream request bodies sent by:
  direct OpenAI SDK, LiteLLM openai/, LiteLLM hosted_vllm/
for the same non-streaming agent request with tool history.

Loopback only; no external network and no API key.
"""
import json
import os
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

os.environ.setdefault("LITELLM_LOCAL_MODEL_COST_MAP", "True")
os.environ.setdefault("LITELLM_TELEMETRY", "False")

CAPTURED = []

RESPONSE = {
    "id": "c1", "object": "chat.completion", "created": 1, "model": "qwen-test",
    "choices": [{"index": 0, "message": {"role": "assistant", "content": "done", "tool_calls": []}, "finish_reason": "stop"}],
    "usage": {"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2},
}

TOOLS = [{
    "type": "function",
    "function": {
        "name": "write_file",
        "description": "write a file",
        "parameters": {"type": "object", "properties": {"path": {"type": "string"}, "content": {"type": "string"}}, "required": ["path", "content"]},
    },
}]
MESSAGES = [
    {"role": "system", "content": "You are a coding agent."},
    {"role": "user", "content": "write it"},
    {"role": "assistant", "content": None, "tool_calls": [{"id": "call_1", "type": "function", "function": {"name": "write_file", "arguments": '{"path":"a.py","content":"def f():\\\\n    return 1"}'}}]},
    {"role": "tool", "tool_call_id": "call_1", "content": "OK"},
]


class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        n = int(self.headers.get("Content-Length", "0"))
        body = json.loads(self.rfile.read(n))
        CAPTURED.append(body)
        wire = json.dumps(RESPONSE).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(wire)))
        self.end_headers()
        self.wfile.write(wire)

    def log_message(self, *args):
        pass


def norm(body):
    b = json.loads(json.dumps(body))
    b.pop("model", None)
    return b


def summarize(name, body):
    b = norm(body)
    msgs = b.get("messages") or []
    hist = None
    for m in msgs:
        if m.get("role") == "assistant" and m.get("tool_calls"):
            hist = m["tool_calls"][0]["function"]["arguments"]
    print(name, json.dumps({
        "keys": sorted(b.keys()),
        "temperature": b.get("temperature"),
        "top_p": b.get("top_p"),
        "max_tokens": b.get("max_tokens"),
        "max_completion_tokens": b.get("max_completion_tokens"),
        "seed": b.get("seed"),
        "tool_choice": b.get("tool_choice"),
        "parallel_tool_calls": b.get("parallel_tool_calls"),
        "stream": b.get("stream"),
        "history_arguments": hist,
        "tools": b.get("tools"),
        "messages": msgs,
    }, indent=1))


def main():
    srv = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    base = "http://127.0.0.1:%d/v1" % srv.server_address[1]

    from openai import OpenAI
    client = OpenAI(base_url=base, api_key="test")
    client.chat.completions.create(model="qwen-test", messages=MESSAGES, tools=TOOLS, tool_choice="auto", temperature=0, max_tokens=1024, seed=123)
    summarize("direct_openai_sdk", CAPTURED[-1])

    import litellm
    litellm.completion(model="openai/qwen-test", api_base=base, api_key="test", messages=MESSAGES, tools=TOOLS, tool_choice="auto", temperature=0, max_tokens=1024, seed=123, max_retries=0)
    summarize("litellm_openai", CAPTURED[-1])
    litellm.completion(model="hosted_vllm/qwen-test", api_base=base, api_key="test", messages=MESSAGES, tools=TOOLS, tool_choice="auto", temperature=0, max_tokens=1024, seed=123, max_retries=0)
    summarize("litellm_hosted_vllm", CAPTURED[-1])

    out = {"captured": CAPTURED}
    path = os.path.join(os.path.dirname(__file__), "litellm_1_111_1_request_equivalence.json")
    with open(path, "w", encoding="utf-8") as f:
        json.dump(out, f, indent=1)
    print("wrote", path)
    srv.shutdown()


if __name__ == "__main__":
    main()
