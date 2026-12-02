import os,json,requests
EV="reports/live-qualification-round2/evidence"; url=json.load(open("reports/live-qualification-round1/evidence/tool_inventory.json"))["session"]["mcp"]["url"]; key=os.environ["COMPOSIO_API_KEY"]
h={"Content-Type":"application/json","Accept":"application/json, text/event-stream","x-api-key":key}
def rpc(method,params=None,id=None):
 body={"jsonrpc":"2.0","method":method}
 if id is not None: body["id"]=id
 if params is not None: body["params"]=params
 r=requests.post(url,headers=h,json=body,timeout=90); obj=None
 for line in r.text.splitlines():
  if line.startswith("data: "):
   try: obj=json.loads(line[6:])
   except Exception: pass
 return r.status_code,obj,r.text
out={}
out["schemas"]=rpc("tools/call",{"name":"COMPOSIO_GET_TOOL_SCHEMAS","arguments":{"tool_slugs":["GITHUB_GET_A_REPOSITORY"],"include":["input_schema"]}},4)
out["github"]=rpc("tools/call",{"name":"GITHUB_GET_A_REPOSITORY","arguments":{"owner":"composiohq","repo":"composio"}},5)
json.dump(out,open(EV+"/mcp_external_trace.json","w"),indent=1)
for k,v in out.items(): print(k,v[0],v[2][:800])
