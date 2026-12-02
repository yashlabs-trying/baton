"""Deterministic OpenAI-compatible mock backend with scripted and fault modes.

The scenario is selected by a ``batonbench://<name>`` token in the last user
message. No randomness is used: the same request produces the same bytes.
"""

from __future__ import annotations

import json
import re
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

SCENARIO_RE = re.compile(r"batonbench://([a-zA-Z0-9_+]+)")

TOOLS = {
    "write_file": {
        "type": "function",
        "function": {
            "name": "write_file",
            "description": "Write a file",
            "parameters": {
                "type": "object",
                "properties": {
                    "path": {"type": "string"},
                    "content": {"type": "string"},
                },
                "required": ["path", "content"],
                "additionalProperties": False,
            },
        },
    },
    "read_file": {
        "type": "function",
        "function": {
            "name": "read_file",
            "description": "Read a file",
            "parameters": {
                "type": "object",
                "properties": {"path": {"type": "string"}},
                "required": ["path"],
                "additionalProperties": False,
            },
        },
    },
}


def _tool(index, name, arguments, call_id=None, arguments_delta=None):
    return {
        "kind": "tool",
        "index": index,
        "id": call_id or "call_%d" % (index + 1),
        "name": name,
        "arguments": arguments if arguments_delta is None else None,
        "arguments_delta": arguments_delta,
    }


def _scenario(name, attempt):
    """Return a script dict: status, invalid_json, events, delay_ms."""
    name = name.split("+")[0]
    odd = attempt % 2 == 1

    if name in ("text_basic", "no_tools_text"):
        return {"events": [{"content": "Hello from BatonBench."}, {"finish": "stop"}]}
    if name == "unicode":
        return {"events": [{"content": "h\u00e9llo \U0001f30d \u4f60\u597d \u2713"}, {"finish": "stop"}]}
    if name == "text_negative":
        return {"events": [{"content": "UNCHANGED: 42"}, {"finish": "stop"}]}
    if name == "tool_single":
        return {
            "events": [
                _tool(0, "write_file", '{"path":"notes.txt","content":"hello"}'),
                {"finish": "tool_calls"},
            ]
        }
    if name == "tool_parallel":
        return {
            "events": [
                _tool(0, "write_file", '{"path":"a.txt","content":"A"}'),
                _tool(1, "read_file", '{"path":"a.txt"}'),
                {"finish": "tool_calls"},
            ]
        }
    if name == "tool_fragmented":
        return {
            "events": [
                {"kind": "tool_start", "index": 0, "id": "call_frag", "name": "write_file"},
                *_fragments(0, '{"path":"frag.txt","content":"split arguments"}'),
                {"finish": "tool_calls"},
            ]
        }
    if name == "tool_malformed_recoverable":
        if odd:
            return {"events": [_tool(0, "write_file", "{'path': 'notes.txt', 'content': 'hello'}"), {"finish": "tool_calls"}]}
        return {"events": [_tool(0, "write_file", '{"path":"notes.txt","content":"hello"}'), {"finish": "tool_calls"}]}
    if name == "tool_schema_unrecoverable":
        return {"events": [_tool(0, "write_file", '{"path":123,"content":"x"}'), {"finish": "tool_calls"}]}
    if name == "tool_unknown":
        return {"events": [_tool(0, "delete_everything", "{}"), {"finish": "tool_calls"}]}
    if name == "tool_truncated_recoverable":
        if odd:
            return {"events": [_tool(0, "write_file", '{"path":"notes.txt", "content": "hel'), {"finish": "length"}]}
        return {"events": [_tool(0, "write_file", '{"path":"notes.txt","content":"hello"}'), {"finish": "tool_calls"}]}
    if name == "tool_truncated_unrecoverable":
        return {"events": [_tool(0, "write_file", '{"path":"notes.txt", "content": "hel'), {"finish": "length"}]}
    if name == "structured_json":
        return {"events": [{"content": '{"answer":42}'}, {"finish": "stop"}]}
    if name == "agent_tool":
        if odd:
            return {"events": [_tool(0, "write_file", '{"path":"agent.txt","content":"step1"}'), {"finish": "tool_calls"}]}
        return {"events": [{"content": "AGENT TOOL DONE"}, {"finish": "stop"}]}
    if name == "agent_parallel":
        if odd:
            return {"events": [
                _tool(0, "write_file", '{"path":"p1.txt","content":"1"}'),
                _tool(1, "read_file", '{"path":"p1.txt"}'),
                {"finish": "tool_calls"},
            ]}
        return {"events": [{"content": "AGENT PARALLEL DONE"}, {"finish": "stop"}]}
    if name == "agent_text":
        return {"events": [{"content": "turn-%d" % attempt}, {"finish": "stop"}]}
    if name == "fault_500":
        return {"status": 500, "error": "mock upstream failure"}
    if name == "fault_503":
        return {"status": 503, "error": "mock upstream overloaded"}
    if name == "fault_429":
        return {"status": 429, "error": "mock upstream rate limited"}
    if name == "fault_invalid_json":
        return {"invalid_json": True}
    if name == "fault_bad_sse":
        return {"events": [{"bad_sse": True}]}
    if name == "fault_disconnect":
        return {"events": [{"content": "partial text"}, {"raw_close": True}]}
    if name == "fault_slow":
        return {"delay_ms": 25, "events": [{"content": "s"}, {"content": "l"}, {"content": "o"}, {"content": "w"}, {"finish": "stop"}]}
    if name == "fault_secret_error":
        return {"status": 500, "error": "upstream failed; Authorization: Bearer sk-supersecret-123456"}
    if name == "fault_timeout":
        return {"delay_ms": 2000, "events": [{"content": "late"}, {"finish": "stop"}]}
    raise KeyError("unknown scenario %r" % name)


def _fragments(index, text, n=6):
    size = max(1, len(text) // n)
    out = []
    first = True
    for i in range(0, len(text), size):
        chunk = text[i : i + size]
        if first:
            out.append({"kind": "tool_start", "index": index, "id": "call_frag", "name": "write_file"})
            out.append({"kind": "tool_args", "index": index, "arguments_delta": chunk})
            first = False
        else:
            out.append({"kind": "tool_args", "index": index, "arguments_delta": chunk})
    return out


def scenario_from_body(body):
    messages = body.get("messages") or []
    for msg in reversed(messages):
        if msg.get("role") != "user":
            continue
        content = msg.get("content")
        texts = []
        if isinstance(content, str):
            texts = [content]
        elif isinstance(content, list):
            texts = [c.get("text", "") for c in content if isinstance(c, dict) and c.get("type") == "text"]
        for text in texts:
            m = SCENARIO_RE.search(text or "")
            if m:
                return m.group(1)
    return "text_basic"


def _usage(prompt=8, completion=4):
    return {
        "prompt_tokens": prompt,
        "completion_tokens": completion,
        "total_tokens": prompt + completion,
        "prompt_tokens_details": {"cached_tokens": 0},
    }


def _chunk(content=None, tool=None, finish=None, usage=None, reasoning=None):
    delta = {}
    if content is not None:
        delta["content"] = content
    if reasoning is not None:
        delta["reasoning_content"] = reasoning
    if tool is not None:
        delta["tool_calls"] = [tool]
    choice = {"index": 0, "delta": delta, "finish_reason": finish}
    out = {"id": "chatcmpl-batonbench", "object": "chat.completion.chunk", "created": 1700000000,
           "model": "batonbench-mock", "choices": [choice]}
    if usage is not None:
        out["choices"] = []
        out["usage"] = usage
    return out


def _tool_delta(event):
    kind = event.get("kind")
    if kind == "tool":
        return {"index": event["index"], "id": event["id"], "type": "function",
                "function": {"name": event["name"], "arguments": event["arguments"] or ""}}
    if kind == "tool_start":
        return {"index": event["index"], "id": event.get("id", ""), "type": "function",
                "function": {"name": event.get("name", ""), "arguments": ""}}
    return {"index": event["index"], "function": {"arguments": event.get("arguments_delta", "")}}


def _nonstream_from_script(script):
    contents = []
    calls = {}
    order = []
    finish = "stop"
    for ev in script.get("events", []):
        if "content" in ev:
            contents.append(ev["content"])
        if ev.get("kind") in ("tool", "tool_start"):
            idx = ev["index"]
            if idx not in calls:
                calls[idx] = {"id": ev.get("id") or "call_%d" % (idx + 1), "type": "function",
                              "function": {"name": ev.get("name", ""), "arguments": ""}}
                order.append(idx)
            if ev.get("name"):
                calls[idx]["function"]["name"] = ev["name"]
            if ev.get("arguments") is not None:
                calls[idx]["function"]["arguments"] = ev["arguments"]
        if ev.get("kind") == "tool_args":
            idx = ev["index"]
            calls[idx]["function"]["arguments"] += ev.get("arguments_delta", "")
        if ev.get("finish"):
            finish = ev["finish"]
    message = {"role": "assistant", "content": "".join(contents) if contents else None}
    if order:
        message["tool_calls"] = [calls[i] for i in order]
        if finish == "stop":
            finish = "tool_calls"
    return {
        "id": "chatcmpl-batonbench", "object": "chat.completion", "created": 1700000000,
        "model": "batonbench-mock",
        "choices": [{"index": 0, "message": message, "finish_reason": finish}],
        "usage": _usage(),
    }


class MockState:
    def __init__(self):
        self.lock = threading.Lock()
        self.attempts = {}
        self.requests = []

    def attempt(self, scenario):
        with self.lock:
            self.attempts[scenario] = self.attempts.get(scenario, 0) + 1
            return self.attempts[scenario]

    def record(self, entry):
        with self.lock:
            self.requests.append(entry)

    def snapshot(self):
        with self.lock:
            return {"attempts": dict(self.attempts), "requests": list(self.requests)}


class Handler(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"
    state = None  # set by the server factory

    def log_message(self, *args):  # silence
        pass

    def _json(self, status, payload, headers=None):
        raw = json.dumps(payload).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(raw)))
        for k, v in (headers or {}).items():
            self.send_header(k, v)
        self.end_headers()
        self.wfile.write(raw)

    def do_GET(self):
        if self.path in ("/health", "/v1/models", "/healthz"):
            self._json(200, {"status": "ok", "data": []})
            return
        self._json(404, {"error": {"message": "not found"}})

    def do_POST(self):
        length = int(self.headers.get("Content-Length") or 0)
        raw = self.rfile.read(length)
        try:
            body = json.loads(raw or b"{}")
        except json.JSONDecodeError:
            self._json(400, {"error": {"message": "invalid request json"}})
            return
        scenario = scenario_from_body(body)
        attempt = self.state.attempt(scenario)
        self.state.record({
            "path": self.path,
            "scenario": scenario,
            "attempt": attempt,
            "stream": bool(body.get("stream")),
            "model": body.get("model"),
            "tools": len(body.get("tools") or []),
            "tool_choice": body.get("tool_choice"),
            "messages": len(body.get("messages") or []),
            "auth": self.headers.get("Authorization", ""),
        })
        if self.path == "/tokenize":
            self._json(200, {"tokens": [], "count": 0})
            return
        if self.path not in ("/v1/chat/completions", "/v1/completions"):
            self._json(404, {"error": {"message": "unsupported path"}})
            return
        try:
            script = _scenario(scenario, attempt)
        except KeyError as exc:
            self._json(400, {"error": {"message": str(exc)}})
            return
        status = script.get("status")
        if status:
            msg = script.get("error", "mock error")
            self._json(int(status), {"error": {"message": msg, "code": "mock_%d" % status}},
                       {"Retry-After": "0"} if status == 429 else None)
            return
        if script.get("invalid_json"):
            raw_body = b"{this is not json"
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(raw_body)))
            self.end_headers()
            self.wfile.write(raw_body)
            return

        stream = bool(body.get("stream"))
        if not stream:
            self._json(200, _nonstream_from_script(script))
            return

        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream")
        self.send_header("Cache-Control", "no-cache")
        self.send_header("Transfer-Encoding", "chunked")
        self.end_headers()

        def write_chunk(data):
            self.wfile.write(b"%x\r\n" % len(data) + data + b"\r\n")

        delay = script.get("delay_ms", 0) / 1000.0
        for ev in script.get("events", []):
            if ev.get("sleep"):
                time.sleep(ev["sleep"] / 1000.0)
            if ev.get("bad_sse"):
                write_chunk(b"data: {not-json}\n\n")
                self.wfile.flush()
                continue
            if ev.get("raw_close"):
                self.wfile.flush()
                self.close_connection = True
                return
            if ev.get("content") is not None:
                chunk = _chunk(content=ev["content"])
            elif ev.get("reasoning") is not None:
                chunk = _chunk(reasoning=ev["reasoning"])
            elif ev.get("kind") in ("tool", "tool_start", "tool_args"):
                chunk = _chunk(tool=_tool_delta(ev))
            elif ev.get("finish"):
                chunk = _chunk(finish=ev["finish"])
            else:
                continue
            write_chunk(b"data: " + json.dumps(chunk).encode() + b"\n\n")
            self.wfile.flush()
            if delay:
                time.sleep(delay)
        usage = _usage()
        write_chunk(b"data: " + json.dumps(_chunk(usage=usage)).encode() + b"\n\n")
        write_chunk(b"data: [DONE]\n\n")
        self.wfile.write(b"0\r\n\r\n")
        self.wfile.flush()


class QuietServer(ThreadingHTTPServer):
    daemon_threads = True
    # Python's default backlog is 5; a proxy opening connections in parallel
    # would otherwise see loopback refusals that look like gateway failures.
    request_queue_size = 256

    def handle_error(self, request, client_address):
        # Clients that cancel or disconnect mid-stream are expected; their
        # resets are evidence, not harness crashes.
        pass


class MockBackend:
    def __init__(self, host="127.0.0.1", port=0):
        self.state = MockState()
        handler = type("BoundHandler", (Handler,), {"state": self.state})
        self.httpd = QuietServer((host, port), handler)
        self.httpd.daemon_threads = True
        self.thread = None

    @property
    def url(self):
        host, port = self.httpd.server_address
        return "http://%s:%d" % (host, port)

    def start(self):
        self.thread = threading.Thread(target=self.httpd.serve_forever, daemon=True)
        self.thread.start()
        return self

    def stop(self):
        self.httpd.shutdown()
        self.httpd.server_close()
        if self.thread:
            self.thread.join(timeout=2)
