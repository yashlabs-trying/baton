import argparse,json,os,time,hashlib,requests
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
ap=argparse.ArgumentParser(); ap.add_argument("--port",type=int,required=True); ap.add_argument("--label",required=True); ap.add_argument("--upstream",required=True); ap.add_argument("--out",required=True); a=ap.parse_args()
class H(BaseHTTPRequestHandler):
 protocol_version="HTTP/1.0"
 def do_POST(self):
  n=int(self.headers.get("Content-Length","0")); body=self.rfile.read(n) if n else b""
  h={k:v for k,v in self.headers.items() if k.lower() not in ("host","content-length","connection")}
  try:
   r=requests.post(a.upstream+self.path,headers=h,data=body,timeout=300)
   rec={"ts":time.time(),"label":a.label,"method":"POST","path":self.path,"request_bytes":len(body),"request_sha256":hashlib.sha256(body).hexdigest(),"request_text":body.decode(errors="replace")[:2000000],"status":r.status_code,"response_sha256":hashlib.sha256(r.content).hexdigest(),"response_text":r.content.decode(errors="replace")[:2000000]}
   with open(a.out,"a",encoding="utf-8") as f: f.write(json.dumps(rec)+"\n")
   self.send_response(r.status_code)
   for k,v in r.headers.items():
    if k.lower() not in ("content-length","transfer-encoding","connection"): self.send_header(k,v)
   self.send_header("Content-Length",str(len(r.content))); self.end_headers(); self.wfile.write(r.content)
  except Exception as e:
   with open(a.out,"a",encoding="utf-8") as f: f.write(json.dumps({"label":a.label,"error":str(e)[:500],"path":self.path})+"\n")
   self.send_response(502); self.end_headers()
 def log_message(self,*x): pass
ThreadingHTTPServer(("127.0.0.1",a.port),H).serve_forever()
