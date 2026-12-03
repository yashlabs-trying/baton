import json,requests,time,os,sys
sys.path.insert(0,"/mnt/c/Users/yashs/baton-qual3/tools/live_round1")
from budget import Budget
EV="/mnt/c/Users/yashs/baton-qual4/reports/phase9/evidence"; B=Budget(EV+"/spending_ledger.jsonl",8.0,2.0)
cat=json.load(open("/mnt/c/Users/yashs/baton-qual3/reports/live-qualification-round1/evidence/model_catalog_raw.json",encoding="utf-8"))["raw"]["data"]; by={m["id"]:m for m in cat}; p=by["google/gemini-2.5-flash-lite"]
out={}
for name,extra in [("allowed",{"foo":"bar"}),("denied",{"bar":"baz"})]:
 body={"model":"p9/openai","messages":[{"role":"user","content":"Reply OK"}],"max_tokens":16,"temperature":0}; body.update(extra)
 rec=B.reserve("google/gemini-2.5-flash-lite",len(json.dumps(body))//3+50,16,p["input_cost_per_token_inr"],p["output_cost_per_token_inr"],tag="ext_"+name)
 r=requests.post("http://127.0.0.1:8123/v1/chat/completions",headers={"Authorization":"Bearer sk-p9-baton","Content-Type":"application/json"},json=body,timeout=60)
 try: d=r.json()
 except Exception: d={}
 u=d.get("usage") or {}; B.reconcile(rec,u.get("prompt_tokens",0),u.get("completion_tokens",0)); out[name]={"status":r.status_code,"body":d}
 out["union"]={"status":0}
json.dump(out,open(EV+"/extension_results.json","w"),indent=1)
print(json.dumps(out,indent=1)[:1500]); print(B.summary())
