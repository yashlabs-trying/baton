import json,glob,os
ev="reports/phase13.6-real-validation/evidence"
def load(f): return [json.loads(l) for l in open(os.path.join(ev,f),encoding="utf-8")]
def sumr(rows):
 return {"tasks":len(rows),"success":sum(r["success"] for r in rows),"turns":sum(r["turns"] for r in rows),"calls":sum(r["tool_calls"] for r in rows),"prompt":sum(r["usage"]["prompt_tokens"] for r in rows),"completion":sum(r["usage"]["completion_tokens"] for r in rows),"cached":sum(r["usage"].get("cached_tokens",0) for r in rows),"wall":round(sum(r["wall_ms"] for r in rows)/1000,2),"gateway_errors":sum(len([e for e in r["errors"] if e["type"]=="gateway_error"]) for r in rows)}
def pair(a,b):
 am={r["task_id"]:r for r in a}; bm={r["task_id"]:r for r in b}; aw=bw=both=bf=0
 for k in am:
  x=am[k]["success"]; y=bm[k]["success"]
  if x and y: both+=1
  elif x: aw+=1
  elif y: bw+=1
  else: bf+=1
 return {"a_wins":aw,"b_wins":bw,"both_success":both,"both_failure":bf}
for f in ["agent_direct.jsonl","agent_litellm.jsonl","agent_baton_masi.jsonl","agent_baton_off.jsonl","hist_direct.jsonl","hist_litellm.jsonl","hist_baton_masi.jsonl","hist_baton_off.jsonl"]:
 if os.path.exists(os.path.join(ev,f)): print(f,sumr(load(f)))
for f in sorted(glob.glob(ev+"/hosted_*.jsonl")):
 if not f.endswith(".summary.json"): print(os.path.basename(f),sumr(load(os.path.basename(f))))
for f in ["hist_direct.jsonl","hist_litellm.jsonl","hist_baton_off.jsonl"]:
 print(f,"vs hist_baton_masi",pair(load(f),load("hist_baton_masi.jsonl")))
print("main direct vs baton",pair(load("agent_direct.jsonl"),load("agent_baton_masi.jsonl")))
print("main litellm vs baton",pair(load("agent_litellm.jsonl"),load("agent_baton_masi.jsonl")))
