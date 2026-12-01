import os,json,time,urllib.request,urllib.parse
key=os.environ["COMPOSIO_API_KEY"]; base="https://backend.composio.dev/api/v3.1"; sid=json.load(open("reports/live-qualification-round1/evidence/tool_inventory.json"))["session"]["id"]
def req(path,method="GET",body=None):
 h={"x-api-key":key,"Content-Type":"application/json"}; data=json.dumps(body).encode() if body is not None else None
 for i in range(4):
  try:
   r=urllib.request.Request(base+path,data=data,headers=h,method=method)
   with urllib.request.urlopen(r,timeout=60) as x: return x.status,json.loads(x.read())
  except urllib.error.HTTPError as e:
   return e.code,json.loads(e.read().decode(errors="replace") or "{}")
  except Exception as e:
   last=e; time.sleep(1+i)
 raise last
out={}
try:
 st,s=req(f"/tool_router/session/{sid}/execute_meta","POST",{"slug":"COMPOSIO_SEARCH_TOOLS","arguments":{"queries":[{"use_case":"get public GitHub repository information and metadata"}]}})
 out["search"]={"status":st,"result_type":s.get("result_type"),"keys":list(s.keys()),"data":s}
except Exception as e: out["search_error"]=type(e).__name__+": "+str(e)[:300]
# If search returns tool slugs, request schemas via meta tool
slugs=[]
try:
 d=out.get("search",{}).get("data",{}).get("data",{})
 txt=json.dumps(d)
 import re
 slugs=sorted(set(re.findall(r'[A-Z][A-Z0-9_]{4,}',txt)))[:10]
except Exception: pass
if slugs:
 try:
  st,s=req(f"/tool_router/session/{sid}/execute_meta","POST",{"slug":"COMPOSIO_GET_TOOL_SCHEMAS","arguments":{"tool_slugs":slugs,"include":["input_schema"]}})
  out["get_schemas"]={"status":st,"result_type":s.get("result_type"),"data":s}
 except Exception as e: out["get_schemas_error"]=type(e).__name__+": "+str(e)[:300]
out["candidate_slugs"]=slugs
json.dump(out,open("reports/live-qualification-round1/evidence/mcp_results.jsonl","w"),indent=1)
print(json.dumps({"search":out.get("search",{}).get("status"),"result_type":out.get("search",{}).get("result_type"),"keys":out.get("search",{}).get("keys"),"error":out.get("search_error"),"slugs":slugs,"get_schemas":out.get("get_schemas",{}).get("status")},indent=1))
