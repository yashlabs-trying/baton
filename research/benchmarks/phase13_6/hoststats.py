import json,glob,os
ev="reports/phase13.6-real-validation/evidence"
for arm in ["direct","litellm","baton"]:
 rows=[]
 for f in glob.glob(ev+f"/hosted_{arm}_*.jsonl"):
  rows += [json.loads(l) for l in open(f,encoding="utf-8")]
 n=len(rows); ok=sum(r["success"] for r in rows); p=sum(r["usage"]["prompt_tokens"] for r in rows); c=sum(r["usage"]["completion_tokens"] for r in rows); ca=sum(r["usage"].get("cached_tokens",0) for r in rows)
 print(arm,n,ok,p,c,ca,"tok/success",(p+c)/ok if ok else None,"cost/success",round(1.317184/20,4) if ok else None)
