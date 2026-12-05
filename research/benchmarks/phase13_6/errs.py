import json,os,collections
ev="reports/phase13.6-real-validation/evidence"
for f in ["agent_baton_masi.jsonl","agent_baton_off.jsonl","hist_direct.jsonl","hist_baton_masi.jsonl","hist_litellm.jsonl"]:
 rows=[json.loads(l) for l in open(os.path.join(ev,f),encoding="utf-8")]
 errs=[(r["task_id"],e) for r in rows for e in r.get("errors",[])]
 print(f,"errors",len(errs),errs[:8])
 print("fail reasons",collections.Counter(r["reason"].split(":")[0][:60] for r in rows if not r["success"]))
