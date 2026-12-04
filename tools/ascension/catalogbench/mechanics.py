#!/usr/bin/env python3
"""Binary-level mechanics of the frozen tool-catalog policy (production Baton
build, capture upstream): stickiness across turns, restoration when history
calls a hidden tool, mandatory core, tool_choice abstention, small-catalog
abstention. Prints one JSON object of checks."""
import json, sys, threading, urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
LAST = {}
class Cap(BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def do_POST(self):
        req = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        LAST["tools"] = [t["function"]["name"] for t in req.get("tools") or []]
        b = b'{"id":"x","object":"chat.completion","created":1,"model":"m","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}'
        self.send_response(200); self.send_header("Content-Type", "application/json"); self.send_header("Content-Length", str(len(b))); self.end_headers(); self.wfile.write(b)
threading.Thread(target=ThreadingHTTPServer(("127.0.0.1", 18700), Cap).serve_forever, daemon=True).start()
BATON = sys.argv[1]
pool = json.load(open(sys.argv[2]))
names = [n for n in pool if n != "finish"][:199]
tools = [pool[n] for n in names] + [pool["finish"]]
def send(messages, tool_choice="auto", tl=tools):
    LAST.clear()
    body = json.dumps({"model": "qwen2.5-7b-instruct-awq", "messages": messages, "tools": tl, "tool_choice": tool_choice}).encode()
    r = urllib.request.Request(BATON + "/v1/chat/completions", data=body, headers={"Content-Type": "application/json", "Authorization": "Bearer local"})
    with urllib.request.urlopen(r) as resp:
        resp.read(); return list(LAST.get("tools", [])), dict(resp.headers)
q = "Calculate the area of a triangle with base 10 and height 5"
t1, h1 = send([{"role": "user", "content": q}])
kept = [n for n in t1 if n != "finish"][0]
hidden = next(n for n in names if n not in t1)
hist = [{"role": "user", "content": q}, {"role": "assistant", "content": None, "tool_calls": [{"id": "c1", "type": "function", "function": {"name": kept, "arguments": "{}"}}]},
        {"role": "tool", "tool_call_id": "c1", "content": "42"}]
t2, h2 = send(hist)
histh = [{"role": "user", "content": q}, {"role": "assistant", "content": None, "tool_calls": [{"id": "c1", "type": "function", "function": {"name": hidden, "arguments": "{}"}}]},
         {"role": "tool", "tool_call_id": "c1", "content": "42"}]
t3, h3 = send(histh)
t4, h4 = send([{"role": "user", "content": q}], tool_choice={"type": "function", "function": {"name": hidden}})
t5, h5 = send([{"role": "user", "content": q}], tl=tools[:18] + [pool["finish"]])
checks = {
  "turn1_pruned_to": len(t1), "turn1_header_selected": h1.get("X-Baton-Tool-Catalog-Selected"),
  "core_finish_always_present": "finish" in t1,
  "sticky_turn2_identical_subset": t2 == t1,
  "restored_when_history_calls_hidden_tool": len(t3) == len(tools) and h3.get("X-Baton-Tool-Catalog-Restored") == "true",
  "named_tool_choice_abstains_full_catalog": len(t4) == len(tools),
  "below_min_tools_abstains": len(t5) == 19,
}
print(json.dumps(checks, indent=1))
