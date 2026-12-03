import json,os,sys,time,requests
sys.path.insert(0,"/mnt/c/Users/yashs/baton-qual3/tools/live_round1")
from budget import Budget
ROOT="/mnt/c/Users/yashs/baton-qual4"; EV=ROOT+"/reports/phase9/evidence"
cat=json.load(open("/mnt/c/Users/yashs/baton-qual3/reports/live-qualification-round1/evidence/model_catalog_raw.json",encoding="utf-8"))["raw"]["data"]; by={m["id"]:m for m in cat}
B=Budget(EV+"/spending_ledger.jsonl",8.0,2.0); KEY=os.environ["AICREDITS_API_KEY"]
MODEL="google/gemini-2.5-flash-lite"
def reserve(body,maxout): p=by[MODEL]; return B.reserve(MODEL,len(json.dumps(body))//3+80,maxout,p["input_cost_per_token_inr"],p["output_cost_per_token_inr"],tag="p9")
def direct_responses(messages,tools=None,max_tokens=64,stream=False):
 inp=[]
 for m in messages:
  if m["role"] in ("system","developer"): inp.append({"role":"system","content":m["content"]})
  elif m["role"]=="user": inp.append({"role":"user","content":m["content"]})
  else: inp.append({"role":"assistant","content":m.get("content") or ""})
 body={"model":MODEL,"input":inp,"max_output_tokens":max_tokens,"temperature":0}
 if tools: body["tools"]=[{"type":"function","name":t["function"]["name"],"description":t["function"].get("description",""),"parameters":t["function"].get("parameters",{})} for t in tools]
 if stream: body["stream"]=True
 rec=reserve(body,max_tokens); r=requests.post("https://api.aicredits.in/v1/responses",headers={"Authorization":"Bearer "+KEY,"Content-Type":"application/json"},json=body,timeout=120)
 d=r.json() if r.status_code<300 else {}; u=d.get("usage") or {}; B.reconcile(rec,u.get("input_tokens",0),u.get("output_tokens",0),actual_inr=u.get("cost"))
 return {"status":r.status_code,"id":d.get("id"),"model":d.get("model"),"status_text":d.get("status"),"output":d.get("output"),"usage":u,"error":None if r.status_code<300 else d}
def baton(route,messages,tools=None,max_tokens=64,stream=False,extra=None):
 body={"model":route,"messages":messages,"max_tokens":max_tokens,"temperature":0}
 if tools: body["tools"]=tools; body["tool_choice"]="auto"
 if stream: body["stream"]=True; body["stream_options"]={"include_usage":True}
 if extra: body.update(extra)
 rec=reserve(body,max_tokens); r=requests.post("http://127.0.0.1:8123/v1/chat/completions",headers={"Authorization":"Bearer sk-p9-baton","Content-Type":"application/json"},json=body,timeout=120,stream=stream)
 if stream:
  text=[]; tcs={}; usage=None; events=0
  for line in r.iter_lines(decode_unicode=True):
   if not line or not line.startswith("data: "): continue
   data=line[6:]
   if data.strip()=="[DONE]": break
   try: d=json.loads(data)
   except Exception: continue
   events+=1; usage=d.get("usage") or usage
   for c in d.get("choices") or []:
    de=c.get("delta") or {}
    if de.get("content"): text.append(de["content"])
    for tc in de.get("tool_calls") or []:
     idx=tc.get("index",0); s=tcs.setdefault(idx,{"id":tc.get("id"),"name":"","arguments":""})
     if tc.get("id"): s["id"]=tc["id"]
     fn=tc.get("function") or {}
     if fn.get("name"): s["name"]=fn["name"]
     if fn.get("arguments"): s["arguments"]+=fn["arguments"]
  B.reconcile(rec,0,0)
  return {"status":r.status_code,"content":"".join(text),"tool_calls":list(tcs.values()),"usage":usage,"events":events}
 d=r.json() if r.status_code<300 else {}; u=d.get("usage") or {}; B.reconcile(rec,u.get("prompt_tokens",0),u.get("completion_tokens",0)); ch=(d.get("choices") or [{}])[0]; msg=ch.get("message") or {}
 return {"status":r.status_code,"content":msg.get("content"),"tool_calls":msg.get("tool_calls") or [],"finish":ch.get("finish_reason"),"usage":u,"error":None if r.status_code<300 else d}
tool=[{"type":"function","function":{"name":"get_weather","description":"weather","parameters":{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}}}]
out=[]
def rec(name,r): r["name"]=name; out.append(r); print(name,r.get("status"),len(r.get("tool_calls") or []),r.get("finish"),r.get("events"),str(r.get("error"))[:160])
rec("responses_text_direct",direct_responses([{"role":"system","content":"Reply with OK."},{"role":"user","content":"hi"}],max_tokens=32))
time.sleep(1.1)
rec("responses_text_baton",baton("p9/responses",[{"role":"system","content":"Reply with OK."},{"role":"user","content":"hi"}],max_tokens=32))
time.sleep(1.1)
rec("responses_tool_direct",direct_responses([{"role":"user","content":"Call get_weather for Paris."}],tools=tool,max_tokens=128))
time.sleep(1.1)
rec("responses_tool_baton",baton("p9/responses",[{"role":"user","content":"Call get_weather for Paris."}],tools=tool,max_tokens=128))
time.sleep(1.1)
rec("responses_stream_baton",baton("p9/responses",[{"role":"user","content":"Reply with OK."}],max_tokens=32,stream=True))
time.sleep(1.1)
# extension policy
rec("extension_allowed",baton("p9/openai",[{"role":"user","content":"Reply OK"}],max_tokens=16,extra={"foo":"bar"}))
time.sleep(1.1)
rec("extension_denied",baton("p9/openai",[{"role":"user","content":"Reply OK"}],max_tokens=16,extra={"bar":"baz"}))
# Gemini union strict, must reject before upstream
union=[{"type":"function","function":{"name":"ABLY_PUBLISH_PUSH_NOTIFICATION","parameters":{"type":"object","properties":{"push":{"type":"object","additionalProperties":{"anyOf":[{"type":"string"},{"type":"integer"}]}}},"required":["push"]}}}]
rec("gemini_union_reject",baton("p9/gemini",[{"role":"user","content":"Use the tool."}],tools=union,max_tokens=64))
# Gemini simple supported
rec("gemini_simple",baton("p9/gemini",[{"role":"user","content":"Call get_weather for Paris."}],tools=tool,max_tokens=128))
json.dump(out,open(EV+"/phase85_live_results.json","w"),indent=1)
print(B.summary())
