import os,json,requests
EV="reports/live-qualification-round2/evidence"; inv=json.load(open("reports/live-qualification-round1/evidence/tool_inventory.json")); url=inv["session"]["mcp"]["url"]; sid=inv["session"]["id"]
key=os.environ["COMPOSIO_API_KEY"]
out={"url_present":bool(url),"session":sid}
for auth in (True,False):
 h={"Content-Type":"application/json","Accept":"application/json, text/event-stream"}
 if auth: h["x-api-key"]=key
 body={"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"baton-qual","version":"1.0"}}}
 try:
  r=requests.post(url,headers=h,json=body,timeout=30)
  out["init_auth" if auth else "init_noauth"]={"status":r.status_code,"headers":{k:v for k,v in r.headers.items() if k.lower() in ("mcp-session-id","content-type")},"text":r.text[:600]}
 except Exception as e: out["init_auth" if auth else "init_noauth"]={"error":type(e).__name__+": "+str(e)[:200]}
json.dump(out,open(EV+"/mcp_trace.json","w"),indent=1)
print(json.dumps(out,indent=1)[:2500])
