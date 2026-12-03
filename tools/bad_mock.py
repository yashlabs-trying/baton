import json,os,time
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
COUNT="/tmp/p9_bad_count"
class H(BaseHTTPRequestHandler):
 def do_POST(self):
  n=int(self.headers.get("Content-Length","0")); self.rfile.read(n)
  with open(COUNT,"a") as f: f.write("1\n")
  body={"id":"c","object":"chat.completion","created":1,"model":"mock","choices":[{"index":0,"message":{"role":"assistant","content":None,"tool_calls":[{"id":"call_1","type":"function","function":{"name":"get_weather","arguments":"{\"city\":\"Paris\"}"}},{"id":"call_2","type":"function","function":{"name":"get_time","arguments":"{}"}}]},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}
  b=json.dumps(body).encode(); self.send_response(200); self.send_header("Content-Type","application/json"); self.send_header("Content-Length",str(len(b))); self.end_headers(); self.wfile.write(b)
 def log_message(self,*a): pass
ThreadingHTTPServer(("127.0.0.1",8133),H).serve_forever()
