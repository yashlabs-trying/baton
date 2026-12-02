import json,collections
EV="reports/live-qualification-round1/evidence"
rs=json.load(open(EV+"/protocol_matrix_results.json"))
def ok(r):
 st=r.get("status"); case=r.get("case"); content=r.get("content") or ""; tcs=r.get("tool_calls") or []
 if st!=200: return False
 if case=="tool": return len(tcs)>=1 and all(bool((t.get("function") or {}).get("name")) for t in tcs)
 if case=="parallel": return len(tcs)>=2
 if case=="structured":
  try: return json.loads(content).get("ok") is True
  except Exception: return False
 if r.get("stream_case"): return bool(r.get("events")) and (bool(content) or bool(tcs))
 if case=="multiturn": return bool(content) or bool(tcs)
 return bool(content)
mat=collections.Counter(); detail=collections.defaultdict(lambda:{"pass":0,"fail":0})
for r in rs:
 key=(r["arm"],r["family"],r["case"],bool(r.get("stream_case")))
 mat[key]+=1
 k=(r["arm"],r["family"]); detail[k]["pass" if ok(r) else "fail"]+=1
print("pass/fail by arm/family")
for k,v in sorted(detail.items()): print(k,v)
agents=[json.loads(l) for l in open(EV+"/agent_task_results_clean.jsonl",encoding="utf-8")]
print("agent clean")
for arm in ["direct","baton","litellm"]:
 xs=[r for r in agents if r["arm"]==arm]; okn=sum(1 for r in xs if r["success"])
 print(arm,okn,len(xs),"tokens",sum(r["tokens"] for r in xs),"calls",sum(r["turns"] for r in xs),"toolcalls",sum(r["tool_calls"] for r in xs),"tok/succ",round(sum(r["tokens"] for r in xs)/okn,1) if okn else None,"calls/succ",round(sum(r["turns"] for r in xs)/okn,2) if okn else None)
json.dump({"protocol":{"by_arm_family":{str(k):v for k,v in detail.items()}},"agent_clean":agents},open(EV+"/live_summary.json","w"),indent=1)
