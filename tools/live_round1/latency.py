import json,os,sys,time,statistics
sys.path.insert(0,os.path.dirname(__file__))
from live_client import call, BUDGET
msgs=[{"role":"user","content":"Reply with OK."}]
res=[]
for i in range(10):
 for arm in ["direct","litellm","baton"]:
  r=call(arm,"gemini",msgs,max_tokens=8,tag=f"lat_{i}")
  res.append({"arm":arm,"i":i,"status":r.get("status"),"elapsed":r.get("elapsed_s"),"usage":r.get("usage"),"error":r.get("error")})
  time.sleep(0.2)
out={}
for arm in ["direct","litellm","baton"]:
 xs=[r["elapsed"] for r in res if r["arm"]==arm and r["status"]==200 and r["elapsed"]]
 out[arm]={"n":len(xs),"p50_ms":statistics.median(xs)*1000 if xs else None,"p95_ms":sorted(xs)[int(len(xs)*0.95)-1]*1000 if xs else None,"min_ms":min(xs)*1000 if xs else None,"max_ms":max(xs)*1000 if xs else None}
json.dump({"samples":res,"summary":out},open("reports/live-qualification-round1/evidence/performance_samples.jsonl","w"),indent=1)
print(json.dumps(out,indent=1)); print(json.dumps(BUDGET.summary(),indent=1))
