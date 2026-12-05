#!/usr/bin/env python3
"""A tiny OpenAI-compatible upstream for trying Baton without a GPU.

Python 3.8+ standard library only. It is not a model: it answers
deterministically so you can see what Baton does.

  python3 mock_upstream.py            # listens on 127.0.0.1:8000

Behaviour of POST /v1/chat/completions (streaming and non-streaming):
  * no tools in the request          -> a short text reply
  * tools, last message from the user -> one call to the first tool, with
                                         arguments that satisfy its schema
  * user text contains "bad-args"     -> the same call, but one integer field
                                         is sent as a string (invalid output)
  * last message is a tool result     -> a text reply quoting the result
GET /v1/models and GET /health are also served.
"""
import argparse
import json
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

MODEL = "qwen2.5-0.5b-instruct"


def fill(schema, broken=False):
    t = schema.get("type")
    if isinstance(t, list):
        t = t[0]
    if "enum" in schema:
        return schema["enum"][0]
    if t == "integer":
        return "7" if broken else 7
    if t == "number":
        return 1.5
    if t == "boolean":
        return True
    if t == "array":
        return [fill(schema.get("items", {"type": "string"}))]
    if t == "object" or "properties" in schema:
        props = schema.get("properties", {})
        names = schema.get("required") or list(props)
        out = {}
        for k in names:
            if k in props:
                out[k] = fill(props[k], broken and props[k].get("type") == "integer")
        return out
    return "example"


def text_of(message):
    c = message.get("content")
    if isinstance(c, list):
        return " ".join(p.get("text", "") for p in c if isinstance(p, dict))
    return c or ""


def answer(req):
    msgs = req.get("messages") or []
    last = msgs[-1] if msgs else {}
    tools = req.get("tools") or []
    if last.get("role") == "tool":
        return {"content": "The tool returned: " + text_of(last)}, None
    if tools and last.get("role") == "user" and req.get("tool_choice") != "none":
        fn = tools[0]["function"]
        args = fill(fn.get("parameters") or {"type": "object"}, broken="bad-args" in text_of(last))
        return None, {"id": "call_%d" % int(time.time() * 1000), "type": "function",
                      "function": {"name": fn["name"], "arguments": json.dumps(args)}}
    return {"content": "Hello from the mock upstream. You said: " + text_of(last)}, None


class Handler(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, fmt, *args):
        pass

    def _json(self, status, obj):
        body = json.dumps(obj).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        if self.path.startswith("/v1/models"):
            self._json(200, {"object": "list", "data": [{"id": MODEL, "object": "model", "owned_by": "mock"}]})
        elif self.path.startswith("/health"):
            self._json(200, {"status": "ok"})
        else:
            self._json(404, {"error": {"message": "not found"}})

    def do_POST(self):
        if not self.path.startswith("/v1/chat/completions"):
            self._json(404, {"error": {"message": "not found"}})
            return
        req = json.loads(self.rfile.read(int(self.headers.get("Content-Length", 0))) or b"{}")
        msg, call = answer(req)
        usage = {"prompt_tokens": 12, "completion_tokens": 8, "total_tokens": 20}
        finish = "tool_calls" if call else "stop"
        if not req.get("stream"):
            message = {"role": "assistant", "content": None if call else msg["content"]}
            if call:
                message["tool_calls"] = [call]
            self._json(200, {"id": "chatcmpl-mock", "object": "chat.completion", "created": int(time.time()),
                             "model": MODEL, "choices": [{"index": 0, "message": message, "finish_reason": finish}],
                             "usage": usage})
            return
        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream")
        self.send_header("Cache-Control", "no-cache")
        self.send_header("Transfer-Encoding", "chunked")
        self.end_headers()
        base = {"id": "chatcmpl-mock", "object": "chat.completion.chunk", "created": int(time.time()), "model": MODEL}

        def send(obj):
            data = b"data: " + (obj if isinstance(obj, bytes) else json.dumps(obj).encode()) + b"\n\n"
            self.wfile.write(b"%x\r\n%s\r\n" % (len(data), data))
            self.wfile.flush()

        send(dict(base, choices=[{"index": 0, "delta": {"role": "assistant", "content": ""}, "finish_reason": None}]))
        if call:
            send(dict(base, choices=[{"index": 0, "delta": {"tool_calls": [{"index": 0, "id": call["id"], "type": "function",
                 "function": {"name": call["function"]["name"], "arguments": ""}}]}, "finish_reason": None}]))
            send(dict(base, choices=[{"index": 0, "delta": {"tool_calls": [{"index": 0, "function": {"arguments": call["function"]["arguments"]}}]}, "finish_reason": None}]))
        else:
            for word in msg["content"].split(" "):
                send(dict(base, choices=[{"index": 0, "delta": {"content": word + " "}, "finish_reason": None}]))
                time.sleep(0.02)
        send(dict(base, choices=[{"index": 0, "delta": {}, "finish_reason": finish}]))
        if (req.get("stream_options") or {}).get("include_usage"):
            send(dict(base, choices=[], usage=usage))
        send(b"[DONE]")
        self.wfile.write(b"0\r\n\r\n")


def main():
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--host", default="127.0.0.1")
    ap.add_argument("--port", type=int, default=8000)
    a = ap.parse_args()
    srv = ThreadingHTTPServer((a.host, a.port), Handler)
    print("mock upstream listening on http://%s:%d/v1 (Ctrl-C to stop)" % (a.host, a.port), flush=True)
    try:
        srv.serve_forever()
    except KeyboardInterrupt:
        pass


if __name__ == "__main__":
    main()
