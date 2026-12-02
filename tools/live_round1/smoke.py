import json,os,sys
sys.path.insert(0,os.path.dirname(__file__))
from live_client import call, BUDGET
msgs=[{"role":"system","content":"Answer with one word."},{"role":"user","content":"Say OK."}]
tool=[{"type":"function","function":{"name":"get_weather","description":"Weather","parameters":{"type":"object","properties":{"city":{"type":"string"}},"required":["city"],"additionalProperties":False}}}]
out={}
for arm in ["direct","baton","litellm"]:
 out[arm+"_text"]=call(arm,"gemini",msgs,max_tokens=16,tag="smoke_text")
 out[arm+"_tool"]=call(arm,"gemini",[{"role":"user","content":"Call get_weather for Paris."}],max_tokens=80,tools=tool,tool_choice="auto",tag="smoke_tool")
 out[arm+"_stream"]=call(arm,"gemini",msgs,max_tokens=16,stream=True,tag="smoke_stream")
print(json.dumps({k:{"status":v.get("status"),"content":v.get("content"),"tool_calls":len(v.get("tool_calls") or []),"finish":v.get("finish"),"usage":v.get("usage"),"events":v.get("events"),"error":v.get("error")} for k,v in out.items()},indent=1))
json.dump(out,open("reports/live-qualification-round1/evidence/smoke_results.json","w"),indent=1)
print(json.dumps(BUDGET.summary(),indent=1))

