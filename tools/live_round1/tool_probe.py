import json,os,sys
sys.path.insert(0,os.path.dirname(__file__))
from live_client import call, BUDGET
tool=[{"type":"function","function":{"name":"get_weather","description":"Get weather for a city","parameters":{"type":"object","properties":{"city":{"type":"string"}},"required":["city"],"additionalProperties":False}}}]
fams=["mistral","gemini","deepseek","haiku","luna","sonnet"]
out={}
for fam in fams:
 r=call("direct",fam,[{"role":"user","content":"Call get_weather for Paris."}],max_tokens=64,tools=tool,tool_choice="auto",tag="tool_cap")
 out[fam]={"status":r.get("status"),"calls":len(r.get("tool_calls") or []),"names":[c.get("function",{}).get("name") for c in (r.get("tool_calls") or [])],"error":r.get("error_body"),"content":r.get("content"),"usage":r.get("usage")}
 print(fam, out[fam])
json.dump(out,open("reports/live-qualification-round1/evidence/tool_capability_probe.json","w"),indent=1)
print(json.dumps(BUDGET.summary(),indent=1))
