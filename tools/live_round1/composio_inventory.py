import json,os,time,urllib.request,urllib.parse
key=os.environ["COMPOSIO_API_KEY"]; base="https://backend.composio.dev/api/v3.1"
def req(path, method="GET", body=None):
 h={"x-api-key":key,"Content-Type":"application/json"}
 data=json.dumps(body).encode() if body is not None else None
 last=None
 for attempt in range(4):
  try:
   r=urllib.request.Request(base+path,data=data,headers=h,method=method)
   with urllib.request.urlopen(r,timeout=60) as x: return x.status,json.loads(x.read())
  except Exception as e:
   last=e; time.sleep(1+attempt)
 raise last
out={"api_version":"3.1","toolkits":[],"tools":[],"counts":{}}
# toolkits
cursor=None; pages=0
while pages<20:
 q="/toolkits?limit=100"+(("&cursor="+urllib.parse.quote(cursor)) if cursor else "")
 st,d=req(q); out["toolkits"].extend(d.get("items",[])); pages+=1
 cursor=d.get("next_cursor")
 if not cursor: break
out["counts"]["toolkits"]=len(out["toolkits"])
out["counts"]["toolkits_total_items"]=d.get("total_items")
# tools
cursor=None; pages=0
while pages<30:
 q="/tools?limit=100&toolkit_versions=latest"+(("&cursor="+urllib.parse.quote(cursor)) if cursor else "")
 st,d=req(q); items=d.get("items",[]); out["tools"].extend(items); pages+=1
 cursor=d.get("next_cursor")
 if not cursor: break
out["counts"]["tools"]=len(out["tools"]); out["counts"]["tools_total_items"]=d.get("total_items"); out["counts"]["tool_pages"]=pages
# session
try:
 st,s=req("/tool_router/session","POST",{"user_id":"baton-qual-r1"})
 out["session"]={"status":st,"id":s.get("session_id"),"keys":list(s.keys()),"mcp":s.get("mcp")}
 sid=s.get("session_id")
 if sid:
  st,t=req("/tool_router/session/"+sid+"/tools?limit=5")
  out["session_tools"]={"status":st,"count":len(t.get("items",[])),"sample":[x.get("slug") for x in t.get("items",[])[:5]]}
except Exception as e: out["session_error"]=type(e).__name__+": "+str(e)[:300]
# connections
for path in ["/connected_accounts?limit=10","/auth_configs?limit=10"]:
 try:
  st,d=req(path); out[path]={"status":st,"count":len(d.get("items",[])),"total":d.get("total_items")}
 except Exception as e: out[path]={"error":type(e).__name__+": "+str(e)[:200]}
os.makedirs("reports/live-qualification-round1/evidence",exist_ok=True)
json.dump(out,open("reports/live-qualification-round1/evidence/tool_inventory.json","w"),indent=1)
with open("reports/live-qualification-round1/evidence/tool_schema_corpus.jsonl","w",encoding="utf-8") as f:
 for t in out["tools"]: f.write(json.dumps(t)+"\n")
print(json.dumps({k:v for k,v in out.items() if k not in ("toolkits","tools")},indent=1)[:4000])

