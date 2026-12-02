import os,json,requests
EV="reports/live-qualification-round2/evidence"; url=json.load(open("reports/live-qualification-round1/evidence/tool_inventory.json"))["session"]["mcp"]["url"]; key=os.environ["COMPOSIO_API_KEY"]
h={"Content-Type":"application/json","Accept":"application/json, text/event-stream","x-api-key":key}
body={"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"COMPOSIO_MULTI_EXECUTE_TOOL","arguments":{"tools":[{"tool_slug":"GITHUB_GET_A_REPOSITORY","arguments":{"owner":"composiohq","repo":"composio"}}],"thought":"public repository metadata read","current_step":"FETCH_REPO"}}}
r=requests.post(url,headers=h,json=body,timeout=90); print(r.status_code); print(r.text[:2500])
open(EV+"/mcp_external_trace2.txt","w").write(r.text)
