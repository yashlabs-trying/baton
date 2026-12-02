import os,json,requests,time
EV="reports/live-qualification-round2/evidence"; url=json.load(open("reports/live-qualification-round1/evidence/tool_inventory.json"))["session"]["mcp"]["url"]; key=os.environ["COMPOSIO_API_KEY"]
h={"Content-Type":"application/json","Accept":"application/json, text/event-stream","x-api-key":key}
def rpc(method,params=None,id=None):
 body={"jsonrpc":"2.0","method":method}
 if id is not None: body["id"]=id
 if params is not None: body["params"]=params
 r=requests.post(url,headers=h,json=body,timeout=60); text=r.text
 # parse last data JSON
 obj=None
 for line in text.splitlines():
  if line.startswith("data: "):
   try: obj=json.loads(line[6:])
   except Exception: pass
 return r.status_code,obj,text[:500]
out={}
st,obj,_=rpc("initialize",{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"baton-qual","version":"1.0"}},1); out["initialize"]={"status":st,"result":obj}
rpc("notifications/initialized",{},None)
st,obj,text=rpc("tools/list",{},2); out["tools_list"]={"status":st,"count":len((obj or {}).get("result",{}).get("tools",[])) if obj else None,"result":obj,"raw":text}
# call search meta tool
st,obj,text=rpc("tools/call",{"name":"COMPOSIO_SEARCH_TOOLS","arguments":{"queries":[{"use_case":"get public GitHub repository metadata"}]}},3); out["tools_call_search"]={"status":st,"result":obj,"raw":text}
json.dump(out,open(EV+"/mcp_trace.json","w"),indent=1)
print(json.dumps({"init":out["initialize"],"list_status":out["tools_list"]["status"],"list_count":out["tools_list"]["count"],"call_status":out["tools_call_search"]["status"],"call_raw":out["tools_call_search"]["raw"][:400]},indent=1)[:3000])
