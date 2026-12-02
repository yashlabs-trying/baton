import os,json,urllib.request,hashlib
key=os.environ.get("COMPOSIO_API_KEY","")
base="https://backend.composio.dev/api/v3.1"
out={"key_present":bool(key),"fingerprint":hashlib.sha256(key.encode()).hexdigest()[:12] if key else None}
def get(path):
 req=urllib.request.Request(base+path,headers={"x-api-key":key,"Content-Type":"application/json"})
 with urllib.request.urlopen(req,timeout=30) as r: return r.status,json.loads(r.read())
for path in ["/toolkits?limit=5","/tools?limit=5&toolkit_versions=latest","/tools?limit=5"]:
 try:
  st,d=get(path); out[path]={"status":st,"type":type(d).__name__,"keys":list(d)[:10] if isinstance(d,dict) else None,"count":len(d.get("items",[])) if isinstance(d,dict) else len(d)}
  if isinstance(d,dict): out[path]["sample"]=d.get("items",[])[:1]
 except Exception as e: out[path]={"error":type(e).__name__+": "+str(e)[:300]}
print(json.dumps({k:(v if not isinstance(v,dict) or "sample" not in v else {kk:vv for kk,vv in v.items() if kk!="sample"}) for k,v in out.items()},indent=1)[:3000])

