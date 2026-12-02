import json,os,sys,time,requests
sys.path.insert(0,os.path.dirname(os.path.dirname(os.path.abspath(__file__)))+"/live_round1")
from budget import Budget
ROOT="/mnt/c/Users/yashs/baton-qual3"; EV=ROOT+"/reports/live-qualification-round2/evidence"
B=Budget(EV+"/spending_ledger.jsonl",12.0,3.0)
tools=[{"type":"function","function":{"name":"get_weather","description":"Get weather","parameters":{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}}},{"type":"function","function":{"name":"get_time","description":"Get time","parameters":{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}}}]
msgs=[{"role":"user","content":"Call get_weather for Paris and get_time for Paris."},{"role":"assistant","content":None,"tool_calls":[{"id":"call_1","type":"function","function":{"name":"get_weather","arguments":"{\"city\":\"Paris\"}"}},{"id":"call_2","type":"function","function":{"name":"get_time","arguments":"{}"}}]},{"role":"user","content":"Validation rejected call_2 (get_time): missing required field 'city'. The call was not executed. Reissue only corrected tool calls. Do not invent values."}]
body={"model":"out/anthropic","messages":msgs,"tools":tools,"tool_choice":"auto","max_tokens":128,"temperature":0}
p=json.load(open(ROOT+"/reports/live-qualification-round1/evidence/model_catalog_raw.json",encoding="utf-8"))["raw"]["data"]; price={m["id"]:m for m in p}["anthropic/claude-haiku-5.5"]
rec=B.reserve("anthropic/claude-haiku-5.5",len(json.dumps(body))//3+80,128,price["input_cost_per_token_inr"],price["output_cost_per_token_inr"],tag="recovery_corrective")
t=time.time(); r=requests.post("http://127.0.0.1:8122/v1/chat/completions",headers={"Authorization":"Bearer sk-live-baton-local","Content-Type":"application/json"},json=body,timeout=90); d=r.json(); u=d.get("usage") or {}; B.reconcile(rec,u.get("prompt_tokens",0),u.get("completion_tokens",0),actual_inr=u.get("cost"))
ch=(d.get("choices") or [{}])[0]; msg=ch.get("message") or {}; out={"status":r.status_code,"tool_calls":msg.get("tool_calls") or [],"content":msg.get("content"),"finish":ch.get("finish_reason"),"elapsed_s":time.time()-t,"usage":u,"error_body":None if r.status_code<300 else d}
json.dump(out,open(EV+"/recovery_corrective.json","w"),indent=1)
print(json.dumps(out,indent=1)[:3000]); print(B.summary())


