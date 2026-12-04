#!/usr/bin/env python3
"""OpenAI-compatible upstream that replays recorded model outputs.

For production-path experiments without a GPU: each request is matched to a
recorded championship trajectory by its user instruction, and the assistant
turn with the same index is returned verbatim (content and tool calls). The
gateway, agent loop, tool executor and verifier are the real ones; only the
model is a recording. Limitation: a change the gateway makes to one turn is
not seen by the recorded model in later turns.

It also serves /metrics-style counters at /stats (requests, unmatched).
"""
import argparse, json, threading, time, uuid
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

def load(path):
    rec = {}
    for line in open(path, encoding="utf-8"):
        r = json.loads(line)
        user = next(m["content"] for m in r["transcript"] if m["role"] == "user")
        turns = [m for m in r["transcript"] if m["role"] == "assistant"]
        rec[user] = turns
    return rec

class H(BaseHTTPRequestHandler):
    rec = {}
    stats = {"requests": 0, "unmatched": 0, "beyond_recording": 0}
    lock = threading.Lock()
    def log_message(self, *a): pass
    def do_GET(self):
        body = json.dumps(self.stats if self.path == "/stats" else {"object": "list", "data": [{"id": "replay", "object": "model"}]}).encode()
        self.send_response(200); self.send_header("Content-Type", "application/json"); self.send_header("Content-Length", str(len(body))); self.end_headers(); self.wfile.write(body)
    def do_POST(self):
        n = int(self.headers.get("Content-Length", 0))
        req = json.loads(self.rfile.read(n) or b"{}")
        msgs = req.get("messages", [])
        user = next((m.get("content") for m in msgs if m.get("role") == "user"), None)
        if isinstance(user, list):
            user = "".join(p.get("text", "") for p in user if isinstance(p, dict))
        k = sum(1 for m in msgs if m.get("role") == "assistant")
        with self.lock:
            self.stats["requests"] += 1
        turns = self.rec.get(user)
        if turns is None:
            with self.lock: self.stats["unmatched"] += 1
            msg = {"role": "assistant", "content": "UNMATCHED"}
        elif k >= len(turns):
            with self.lock: self.stats["beyond_recording"] += 1
            msg = {"role": "assistant", "content": "Done."}
        else:
            t = turns[k]
            msg = {"role": "assistant", "content": t.get("content") or None}
            if t.get("tool_calls"):
                msg["tool_calls"] = [{"id": "call_" + uuid.uuid4().hex[:16], "type": "function",
                                      "function": {"name": c["function"]["name"], "arguments": c["function"]["arguments"]}}
                                     for c in t["tool_calls"]]
        out = {"id": "chatcmpl-" + uuid.uuid4().hex[:12], "object": "chat.completion", "created": int(time.time()),
               "model": req.get("model", "replay"),
               "choices": [{"index": 0, "message": msg, "finish_reason": "tool_calls" if msg.get("tool_calls") else "stop"}],
               "usage": {"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2}}
        body = json.dumps(out).encode()
        self.send_response(200); self.send_header("Content-Type", "application/json"); self.send_header("Content-Length", str(len(body))); self.end_headers(); self.wfile.write(body)

if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--recording", required=True)
    ap.add_argument("--port", type=int, default=18500)
    a = ap.parse_args()
    H.rec = load(a.recording)
    ThreadingHTTPServer(("127.0.0.1", a.port), H).serve_forever()
