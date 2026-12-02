import os,json,time,urllib.request,urllib.parse
key=os.environ["COMPOSIO_API_KEY"]; base="https://backend.composio.dev/api/v3.1"; sid=json.load(open("reports/live-qualification-round1/evidence/tool_inventory.json"))["session"]["id"]
def req(path, method="GET", body=None):
 h={"x-api-key":key,"Content-Type":"application/json"}; data=json.dumps(body).encode() if body is not None else None
 for i in range(4):
  try:
   r=urllib.request.Request(base+path,data=data,headers=h,method=method)
   with urllib.request.urlopen(r,timeout=60) as x: return x.status,json.loads(x.read())
  except Exception as e:
   last=e; time.sleep(1+i)
 raise last
out={}
st,t=req(f"/tool_router/session/{sid}/tools?limit=50"); out["session_tools"]={"status":st,"items":t.get("items",[])}
try:
 st,s=req(f"/tool_router/session/{sid}/search","POST",{"query":"github get repository information","limit":10}); out["search"]={"status":st,"keys":list(s.keys()),"data":s}
except Exception as e: out["search_error"]=type(e).__name__+": "+str(e)[:300]
json.dump(out,open("reports/live-qualification-round1/evidence/composio_session_probe.json","w"),indent=1)
print(json.dumps({"session_tools":[{"slug":x.get("slug"),"name":x.get("name"),"keys":list(x.keys())} for x in out["session_tools"]["items"]],"search":out.get("search",{}).get("keys"),"search_error":out.get("search_error")},indent=1)[:3000])
