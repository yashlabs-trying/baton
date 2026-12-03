import json,os,sys,time
sys.path.insert(0,os.path.dirname(__file__))
from live_client import call, BUDGET
EV="reports/live-qualification-round1/evidence"
tool=[{"type":"function","function":{"name":"get_weather","description":"Get weather","parameters":{"type":"object","properties":{"city":{"type":"string"},"units":{"type":"string","enum":["c","f"]}},"required":["city"],"additionalProperties":False}}}]
tools2=[{"type":"function","function":{"name":"get_weather","description":"Get weather","parameters":{"type":"object","properties":{"city":{"type":"string"}},"required":["city"],"additionalProperties":False}}},{"type":"function","function":{"name":"get_time","description":"Get time","parameters":{"type":"object","properties":{"city":{"type":"string"}},"required":["city"],"additionalProperties":False}}}]
cases={
 "text":[{"role":"system","content":"Reply with exactly: READY"},{"role":"user","content":"status"}],
 "tool":[{"role":"user","content":"Use get_weather for Paris in celsius."}],
 "multiturn":[{"role":"user","content":"Use get_weather for Paris."},{"role":"assistant","content":None,"tool_calls":[{"id":"call_1","type":"function","function":{"name":"get_weather","arguments":"{\"city\":\"Paris\",\"units\":\"c\"}"}}]},{"role":"tool","tool_call_id":"call_1","content":"{\"temp\":21}"},{"role":"user","content":"Summarize the temperature in one short sentence."}],
 "structured":[{"role":"user","content":"Return JSON with ok true. Only JSON."}],
 "parallel":[{"role":"user","content":"Call get_weather for Paris and get_time for Paris."}],
}
out=[]
def once(arm,fam,case,stream=False):
 kw={"max_tokens":80,"tag":"matrix_"+case}
 if stream: kw["stream"]=True; kw["max_tokens"]=80
 if case in ("tool","multiturn"): kw["tools"]=tool; kw["tool_choice"]="auto"
 if case=="parallel": kw["tools"]=tools2; kw["tool_choice"]="auto"
 if case=="structured": kw["extra"]={"response_format":{"type":"json_object"}}
 r=call(arm,fam,cases[case],**kw)
 r["case"]=case; r["stream_case"]=stream
 return r
def run(arm,fam,case,stream=False):
 for attempt in range(2):
  r=once(arm,fam,case,stream)
  if r.get("status") is not None or r.get("error") is None: return r
  time.sleep(2)
 return r
for fam in ["gemini","luna","haiku","deepseek"]:
 for case in ["text","tool","multiturn","structured"]:
  for arm in ["direct","baton","litellm"]:
   r=run(arm,fam,case); out.append(r); print(arm,fam,case,r.get("status"),len(r.get("tool_calls") or []),r.get("finish"),r.get("error"))
for fam in ["gemini","luna","haiku"]:
 for case in ["tool","parallel"]:
  for arm in ["direct","baton","litellm"]:
   r=run(arm,fam,case); out.append(r); print(arm,fam,case,r.get("status"),len(r.get("tool_calls") or []),r.get("finish"),r.get("error"))
for fam in ["gemini","haiku"]:
 for case in ["text","tool"]:
  for arm in ["direct","baton","litellm"]:
   r=run(arm,fam,case,True); out.append(r); print("stream",arm,fam,case,r.get("status"),len(r.get("tool_calls") or []),r.get("events"),r.get("error"))
for fam in ["sonnet"]:
 for case in ["text","tool","multiturn","structured"]:
  for arm in ["direct","baton","litellm"]:
   r=run(arm,fam,case); out.append(r); print("premium",arm,fam,case,r.get("status"),len(r.get("tool_calls") or []),r.get("finish"),r.get("error"))
json.dump(out,open(os.path.join(EV,"protocol_matrix_results.json"),"w"),indent=1)
with open(os.path.join(EV,"live_api_results.jsonl"),"a",encoding="utf-8") as f:
 for r in out: f.write(json.dumps(r)+"\n")
print(json.dumps(BUDGET.summary(),indent=1))
