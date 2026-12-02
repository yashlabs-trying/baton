import http.server, json, sys
port, name, log = int(sys.argv[1]), sys.argv[2], sys.argv[3]
class H(http.server.BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def do_GET(self):
        self.send_response(200); self.end_headers(); self.wfile.write(b'{"status":"ok"}')
    def do_POST(self):
        n = int(self.headers.get('Content-Length', 0)); b = self.rfile.read(n)
        j = json.loads(b)
        with open(log, 'a') as f: f.write(json.dumps({"replica": name, "keys": list(j.keys()), "cache_salt": j.get("cache_salt"), "msgs": len(j.get("messages", []))}) + "\n")
        content = sum(len(m.get("content") or "") for m in j.get("messages", []))
        pt = 120 + content // 4
        out = {"id": "x", "object": "chat.completion", "model": j.get("model"), "choices": [{"index": 0, "message": {"role": "assistant", "content": "ok"}, "finish_reason": "stop"}],
               "usage": {"prompt_tokens": pt, "completion_tokens": 2, "total_tokens": pt + 2, "prompt_tokens_details": {"cached_tokens": pt // 2}}}
        body = json.dumps(out).encode()
        self.send_response(200); self.send_header('Content-Type', 'application/json'); self.send_header('Content-Length', str(len(body))); self.end_headers(); self.wfile.write(body)
http.server.ThreadingHTTPServer(('127.0.0.1', port), H).serve_forever()
