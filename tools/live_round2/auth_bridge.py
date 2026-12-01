import json,os,sys,time,hashlib
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import requests
KEY=os.environ["AICREDITS_API_KEY"]
EV="/mnt/c/Users/yashs/baton-qual3/reports/live-qualification-round2/evidence"
def log(rec):
 os.makedirs(EV,exist_ok=True)
 with open(os.path.join(EV,"outbound_requests.jsonl"),"a",encoding="utf-8") as f: f.write(json.dumps(rec)+"\n")
class Bridge(BaseHTTPRequestHandler):
 protocol_version="HTTP/1.0"
 def _handle(self):
  n=int(self.headers.get("Content-Length","0")); body=self.rfile.read(n) if n else b""
  h={k:v for k,v in self.headers.items() if k.lower() not in ("authorization","x-api-key","x-goog-api-key","host","content-length","connection")}
  h["Authorization"]="Bearer "+KEY
  target="https://api.aicredits.in"+self.path
  try:
   r=requests.request(self.command,target,headers=h,data=body,stream=True,timeout=120)
   rec={"ts":time.time(),"port":self.server.server_port,"method":self.command,"path":self.path,"request_bytes":len(body),"request_sha256":hashlib.sha256(body).hexdigest(),"status":r.status_code,"content_type":r.headers.get("content-type"),"model":self._model(body)}
   try: rec["request_json"]=json.loads(body) if body else None
   except Exception: rec["request_text"]=body[:1000].decode(errors="replace")
   log(rec)
   self.send_response(r.status_code)
   for k,v in r.headers.items():
    if k.lower() not in ("content-length","transfer-encoding","connection","content-encoding"): self.send_header(k,v)
   stream="event-stream" in (r.headers.get("content-type") or "")
   if not stream:
    data=r.content; self.send_header("Content-Length",str(len(data))); self.end_headers(); self.wfile.write(data)
   else:
    self.end_headers()
    for chunk in r.iter_content(chunk_size=8192):
     if chunk:
      self.wfile.write(chunk); self.wfile.flush()
  except Exception as e:
   self.send_response(502); self.send_header("Content-Type","application/json"); self.end_headers(); self.wfile.write(json.dumps({"error":{"message":type(e).__name__+": "+str(e)[:200]}}).encode())
 def _model(self,body):
  try:
   d=json.loads(body); return d.get("model")
  except Exception: return None
 def do_POST(self): self._handle()
 def log_message(self,*a): pass
def serve(port):
 ThreadingHTTPServer(("127.0.0.1",port),Bridge).serve_forever()
if __name__=="__main__":
 import threading
 for p in (8141,8142):
  threading.Thread(target=serve,args=(p,),daemon=True).start()
 print("bridge up 8141/8142",flush=True)
 while True: time.sleep(3600)
