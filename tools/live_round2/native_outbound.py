import json,os,sys,time
sys.path.insert(0,os.path.dirname(__file__))
from client2 import direct_anthropic,direct_gemini,baton,B
EV="/mnt/c/Users/yashs/baton-qual3/reports/live-qualification-round2/evidence"
tool=[{"type":"function","function":{"name":"get_weather","description":"Get weather","parameters":{"type":"object","properties":{"city":{"type":"string"},"units":{"type":"string","enum":["c","f"]}},"required":["city"],"additionalProperties":False}}}]
tools2=tool+[{"type":"function","function":{"name":"get_time","description":"Get time","parameters":{"type":"object","properties":{"city":{"type":"string"}},"required":["city"],"additionalProperties":False}}}]
out=[]
def rec(name,r):
 r["name"]=name; out.append(r); print(name,r.get("status"),len(r.get("tool_calls") or []),r.get("finish"),r.get("events"),str(r.get("error_body"))[:120])
# Anthropic direct vs Baton outbound
rec("anthropic_text_direct",direct_anthropic("anthropic/claude-haiku-5.5",[{"role":"system","content":"Reply with READY"},{"role":"user","content":"status"}],max_tokens=24))
time.sleep(1.1)
rec("anthropic_text_baton",baton("out/anthropic",[{"role":"system","content":"Reply with READY"},{"role":"user","content":"status"}],max_tokens=24))
time.sleep(1.1)
rec("anthropic_tool_direct",direct_anthropic("anthropic/claude-haiku-5.5",[{"role":"user","content":"Call get_weather for Paris in celsius."}],tools=tool,max_tokens=96))
time.sleep(1.1)
rec("anthropic_tool_baton",baton("out/anthropic",[{"role":"user","content":"Call get_weather for Paris in celsius."}],tools=tool,max_tokens=96))
time.sleep(1.1)
rec("anthropic_stream_direct",direct_anthropic("anthropic/claude-haiku-5.5",[{"role":"user","content":"Reply with OK."}],max_tokens=24,stream=True))
time.sleep(1.1)
rec("anthropic_stream_baton",baton("out/anthropic",[{"role":"user","content":"Reply with OK."}],max_tokens=24,stream=True))
time.sleep(1.1)
rec("anthropic_stream_tool_direct",direct_anthropic("anthropic/claude-haiku-5.5",[{"role":"user","content":"Call get_weather for Paris."}],tools=tool,max_tokens=96,stream=True))
time.sleep(1.1)
rec("anthropic_stream_tool_baton",baton("out/anthropic",[{"role":"user","content":"Call get_weather for Paris."}],tools=tool,max_tokens=96,stream=True))
time.sleep(1.1)
# Gemini direct vs Baton outbound
rec("gemini_text_direct",direct_gemini("google/gemini-2.5-flash-lite",[{"role":"system","content":"Reply with READY"},{"role":"user","content":"status"}],max_tokens=24))
time.sleep(1.1)
rec("gemini_text_baton",baton("out/gemini",[{"role":"system","content":"Reply with READY"},{"role":"user","content":"status"}],max_tokens=24))
time.sleep(1.1)
rec("gemini_tool_direct",direct_gemini("google/gemini-2.5-flash-lite",[{"role":"user","content":"Call get_weather for Paris in celsius."}],tools=tool,max_tokens=96))
time.sleep(1.1)
rec("gemini_tool_baton",baton("out/gemini",[{"role":"user","content":"Call get_weather for Paris in celsius."}],tools=tool,max_tokens=96))
time.sleep(1.1)
rec("gemini_parallel_direct",direct_gemini("google/gemini-2.5-flash-lite",[{"role":"user","content":"Call get_weather for Paris and get_time for Paris."}],tools=tools2,max_tokens=128))
time.sleep(1.1)
rec("gemini_parallel_baton",baton("out/gemini",[{"role":"user","content":"Call get_weather for Paris and get_time for Paris."}],tools=tools2,max_tokens=128))
time.sleep(1.1)
rec("gemini_stream_direct",direct_gemini("google/gemini-2.5-flash-lite",[{"role":"user","content":"Reply with OK."}],max_tokens=24,stream=True))
time.sleep(1.1)
rec("gemini_stream_baton",baton("out/gemini",[{"role":"user","content":"Reply with OK."}],max_tokens=24,stream=True))
time.sleep(1.1)
rec("gemini_stream_tool_direct",direct_gemini("google/gemini-2.5-flash-lite",[{"role":"user","content":"Call get_weather for Paris."}],tools=tool,max_tokens=96,stream=True))
time.sleep(1.1)
rec("gemini_stream_tool_baton",baton("out/gemini",[{"role":"user","content":"Call get_weather for Paris."}],tools=tool,max_tokens=96,stream=True))
json.dump(out,open(EV+"/native_outbound_results.json","w"),indent=1)
print(json.dumps(B.summary(),indent=1))
