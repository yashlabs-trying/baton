import json,os,sys,time
sys.path.insert(0,os.path.dirname(__file__))
from client2 import direct_anthropic,direct_gemini,baton,B
EV="/mnt/c/Users/yashs/baton-qual3/reports/live-qualification-round2/evidence"
tool=[{"type":"function","function":{"name":"get_weather","description":"Get weather","parameters":{"type":"object","properties":{"city":{"type":"string"},"units":{"type":"string","enum":["c","f"]}},"required":["city"],"additionalProperties":False}}}]
out=[]
def rec(n,r): r["name"]=n; out.append(r); print(n,r.get("status"),len(r.get("tool_calls") or []),r.get("finish"),r.get("events"),str(r.get("error_body"))[:150])
rec("anthropic_tool_direct2",direct_anthropic("anthropic/claude-haiku-5.5",[{"role":"user","content":"Call get_weather for Paris in celsius."}],tools=tool,max_tokens=128,tool_choice="auto"))
time.sleep(1.1)
rec("gemini_tool_direct2",direct_gemini("google/gemini-2.5-flash-lite",[{"role":"user","content":"Call get_weather for Paris in celsius."}],tools=tool,max_tokens=256,tool_choice="required"))
time.sleep(1.1)
rec("gemini_tool_baton2",baton("out/gemini",[{"role":"user","content":"Call get_weather for Paris in celsius."}],tools=tool,max_tokens=256,tool_choice="required"))
time.sleep(1.1)
rec("gemini_stream_tool_direct2",direct_gemini("google/gemini-2.5-flash-lite",[{"role":"user","content":"Call get_weather for Paris."}],tools=tool,max_tokens=256,stream=True,tool_choice="required"))
time.sleep(1.1)
rec("gemini_stream_tool_baton2",baton("out/gemini",[{"role":"user","content":"Call get_weather for Paris."}],tools=tool,max_tokens=256,stream=True,tool_choice="required"))
json.dump(out,open(EV+"/native_outbound_correction.json","w"),indent=1)
print(json.dumps(B.summary(),indent=1))
