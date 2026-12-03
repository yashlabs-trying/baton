import json, os, time, urllib.request, urllib.error, sys
sys.path.insert(0, os.path.dirname(__file__))
from budget import Budget
ROOT=os.path.dirname(os.path.dirname(os.path.dirname(__file__)))
BASE="https://api.aicredits.in"
key=os.environ["AICREDITS_API_KEY"]
cat=json.load(open(os.path.join(ROOT,"reports/live-qualification-round1/evidence/model_catalog_raw.json"),encoding="utf-8"))["raw"]["data"]
byid={m["id"]:m for m in cat}
model=os.environ.get("PROBE_MODEL","openai/gpt-6-luna")
m=byid[model]
budget=Budget(os.path.join(ROOT,"reports/live-qualification-round1/evidence/spending_ledger.jsonl"),60.0,10.0)
body={"model":model,"messages":[{"role":"system","content":"Reply with the single word OK."},{"role":"user","content":"ping"}],"max_tokens":16,"temperature":0}
in_est=len(json.dumps(body))//3+50
rec=budget.reserve(model,in_est,16,m["input_cost_per_token_inr"],m["output_cost_per_token_inr"],tag="direct_probe")
req=urllib.request.Request(BASE+"/v1/chat/completions",data=json.dumps(body).encode(),headers={"Authorization":"Bearer "+key,"Content-Type":"application/json"})
try:
    with urllib.request.urlopen(req,timeout=60) as r:
        status=r.status; raw=r.read(); hdr=dict(r.headers)
    d=json.loads(raw)
    u=d.get("usage") or {}
    budget.reconcile(rec,u.get("prompt_tokens",0),u.get("completion_tokens",0))
    out={"status":status,"model_returned":d.get("model"),"choices":len(d.get("choices",[])),"content":(d.get("choices") or [{}])[0].get("message",{}).get("content"),"usage":u,"headers":{k:v for k,v in hdr.items() if k.lower() in ("x-request-id","x-provider","x-model","x-ratelimit-remaining")},"raw":d}
except urllib.error.HTTPError as e:
    raw=e.read().decode(errors="replace"); budget.release(rec,"http_error"); out={"status":e.code,"error":raw[:1000]}
print(json.dumps({"direct_probe":out,"budget":budget.summary()},indent=1))
with open(os.path.join(ROOT,"reports/live-qualification-round1/evidence/live_api_results.jsonl"),"a",encoding="utf-8") as f:
    f.write(json.dumps({"case":"direct_probe","model":model,"result":out,"ts":time.time()})+"\n")

