import json, base64, re
from pathlib import Path
base=Path("reports/phase10.7/evidence/gpu/results")
caps=Path("reports/phase10.7/evidence/gpu/captures")

def load(name):
 return [json.loads(l) for l in (base/(name+".jsonl")).read_text().splitlines() if l.strip()]
def summary(rows): return {"tasks":len(rows),"success":sum(bool(r["success"]) for r in rows),"turns":sum(r["turns"] for r in rows),"tool_calls":sum(r["tool_calls"] for r in rows),"prompt_tokens":sum(r["usage"]["prompt_tokens"] for r in rows),"completion_tokens":sum(r["usage"]["completion_tokens"] for r in rows),"gateway_errors":sum(len([e for e in r["errors"] if e["type"]=="gateway_error"]) for r in rows),"wall_s":round(sum(r["wall_ms"] for r in rows)/1000,2)}
def pair(a,b):
 A={r["task_id"]:bool(r["success"]) for r in a}; B={r["task_id"]:bool(r["success"]) for r in b}; ids=sorted(A.keys()&B.keys()); w=sum(1 for i in ids if B[i] and not A[i]); l=sum(1 for i in ids if A[i] and not B[i]); bs=sum(1 for i in ids if A[i] and B[i]); bf=sum(1 for i in ids if not A[i] and not B[i]); return {"paired":len(ids),"b_wins":w,"b_losses":l,"both_success":bs,"both_failure":bf,"delta_pp":round(100*(sum(B[i] for i in ids)-sum(A[i] for i in ids))/len(ids),2) if ids else None}

def normalize(o):
 if isinstance(o,dict): return {k:normalize(v) for k,v in o.items() if k not in ("id","tool_call_id")}
 if isinstance(o,list): return [normalize(x) for x in o]
 return o

def ap_count(req):
 return sum(1 for t in req.get("tools",[]) if "additionalProperties" in t.get("function",{}).get("parameters",{}))
def first_caps(name,task_ids,want_ap):
 best={}
 for line in (caps/(name+".jsonl")).read_text().splitlines():
  if not line.strip(): continue
  r=json.loads(line); t=base64.b64decode(r["request_b64"]).decode("utf-8","replace")
  try: req=json.loads(t)
  except: continue
  if not any(tid in t for tid in task_ids): continue
  if ap_count(req)!=want_ap: continue
  # first-turn only: no assistant/tool role
  if any(m.get("role") in ("assistant","tool") for m in req.get("messages",[])): continue
  for tid in task_ids:
   if tid in t and tid not in best:
    best[tid]={"request":req,"record":r}; break
 return best
def classify_caps(name,task_ids,want_ap):
 out={}
 for tid,item in first_caps(name,task_ids,want_ap).items():
  try:
   resp=json.loads(base64.b64decode(item["record"]["response_b64"]).decode("utf-8","replace")); args=resp["choices"][0]["message"]["tool_calls"][0]["function"]["arguments"]; inner=json.loads(args); content=inner.get("content","")
   out[tid]={"newline":("\\n" not in content and "\n" in content),"literal_bs_n":("\\n" in content),"content_prefix":content[:30]}
  except Exception as e: out[tid]={"error":str(e)}
 return out

def main():
 hist={a:load("hist_"+a) for a in "ADEF"}; fresh={a:load("fresh_"+a) for a in "DE"}; esc={a:load("escape_"+a) for a in "DE"}; gen={a:load("general_"+a) for a in "DE"}
 ids=[r["task_id"] for r in hist["A"]]
 out={"historical":{a:summary(r) for a,r in hist.items()},"fresh":{a:summary(r) for a,r in fresh.items()},"escape":{a:summary(r) for a,r in esc.items()},"general":{a:summary(r) for a,r in gen.items()},"paired":{"A_vs_F":pair(hist["A"],hist["F"]),"D_vs_E":pair(hist["D"],hist["E"]),"E_vs_F":pair(hist["E"],hist["F"]),"A_vs_D":pair(hist["A"],hist["D"]),"fresh_D_vs_E":pair(fresh["D"],fresh["E"]),"escape_D_vs_E":pair(esc["D"],esc["E"]),"general_D_vs_E":pair(gen["D"],gen["E"])}}
 out["captures"]={a:{"first_turn_tasks":len(first_caps(a,ids,3 if a in "AD" else 0))} for a in "ADEF"}
 out["newline"]={a:classify_caps(a,ids,3 if a in "AD" else 0) for a in "ADEF"}
 # normalized E/F equality for each task
 ef={}
 for tid in ids:
  e=first_caps("E",[tid],0).get(tid); f=first_caps("F",[tid],0).get(tid)
  if e and f: ef[tid]=normalize(e["request"])==normalize(f["request"])
 out["E_F_normalized_equal"]={"tasks":len(ef),"equal":sum(ef.values()),"unequal":[k for k,v in ef.items() if not v]}
 Path("reports/phase10.7/evidence/live_analysis.json").write_text(json.dumps(out,indent=2))
 print(json.dumps(out,indent=2)[:5000])
if __name__=="__main__": main()
