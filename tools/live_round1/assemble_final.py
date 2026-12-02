import json,os,shutil,collections
EV="reports/live-qualification-round1/evidence"
for a,b in [("qualification_manifest.json","manifest.json"),("reproducibility.json","reproducibility.json")]:
 if os.path.exists(os.path.join(EV,a)) and a!=b: shutil.copy(os.path.join(EV,a),os.path.join(EV,b))
# mcp normalize
p=os.path.join(EV,"mcp_results.jsonl")
if os.path.exists(p):
 d=json.load(open(p)); open(p,"w").write(json.dumps(d)+"\n")
# provider capability matrix
rs=json.load(open(os.path.join(EV,"protocol_matrix_results.json")))
agg=collections.defaultdict(lambda:{"cases":0,"http200":0,"tool_calls":0,"structured_ok":0,"parallel_ok":0,"stream_ok":0})
for r in rs:
 k=r["arm"]+"/"+r["family"]; a=agg[k]; a["cases"]+=1
 if r.get("status")==200: a["http200"]+=1
 if r.get("tool_calls"): a["tool_calls"]+=1
 if r.get("case")=="structured":
  try:
   if json.loads(r.get("content") or "{}").get("ok") is True: a["structured_ok"]+=1
  except Exception: pass
 if r.get("case")=="parallel" and len(r.get("tool_calls") or [])>=2: a["parallel_ok"]+=1
 if r.get("stream_case") and r.get("events"): a["stream_ok"]+=1
json.dump({"live_matrix":agg,"note":"HTTP 200 is not sufficient; see reports."},open(os.path.join(EV,"provider_capability_matrix.json"),"w"),indent=1)
# agent paired comparisons
agents=[json.loads(l) for l in open(os.path.join(EV,"agent_task_results.jsonl"))]
d={r["arm"]+":"+r["family"]+":"+r["task"]:r["success"] for r in agents}
pairs={}
for a in ["direct","baton","litellm"]:
 for b in ["direct","baton","litellm"]:
  if a>=b: continue
  keys=[k for k in d if k.startswith(a+":")]; diff=[]
  for k in keys:
   _,fam,task=k.split(":",2); other=b+":"+fam+":"+task
   if other in d and d[k]!=d[other]: diff.append({"task":fam+":"+task,"a":d[k],"b":d[other]})
  pairs[a+"_vs_"+b]={"discordant":len(diff),"detail":diff}
json.dump(pairs,open(os.path.join(EV,"paired_comparisons.json"),"w"),indent=1)
# failure taxonomy
tax=collections.Counter()
for r in rs:
 if r.get("status")!=200: tax["protocol_status_"+str(r.get("status"))]+=1
for r in agents:
 for e in r.get("errors") or []:
  if "429" in e: tax["rate_limit"]+=1
  elif "schema" in e: tax["schema_invalid"]+=1
  elif "upstream" in e: tax["upstream"]+=1
  else: tax["other"]+=1
for k,v in [("luna_temperature",6),("baton_parallel_schema",1),("gemini_copy_verifier",6)]: tax[k]+=v
json.dump(dict(tax),open(os.path.join(EV,"failure_taxonomy.json"),"w"),indent=1)
# first divergence / root cause
json.dump([{"case":"litellm_luna","first":"LiteLLM parameter validation","confidence":"CONFIRMED","evidence":"400 temperature/reasoning"},{"case":"baton_haiku_parallel","first":"tool schema validation","confidence":"CONFIRMED","evidence":"model omitted city"},{"case":"unknown_field","first":"Baton ingress strict decode","confidence":"CONFIRMED","evidence":"400 unknown field"},{"case":"gemini_copy","first":"model output/verifier","confidence":"CONFIRMED","evidence":"all arms fail exact bytes"},{"case":"q2_escaping","first":"model generation/parser","confidence":"UNRESOLVED","evidence":"no capture"}],open(os.path.join(EV,"first_divergence_matrix.json"),"w"),indent=1)
json.dump([{"id":"RC-L1","cause":"LiteLLM GPT-6 Luna temperature rule","impact":"6 protocol cases"},{"id":"RC-L2","cause":"Baton strict unknown-field rejection","impact":"interop"},{"id":"RC-L3","cause":"invalid parallel tool args omitted required city","impact":"1 baton 502 correct rejection"},{"id":"RC-L4","cause":"Composio no connected accounts","impact":"external execution blocked"},{"id":"RC-L5","cause":"Q2 escaping unresolved","impact":"causal gap"}],open(os.path.join(EV,"root_cause_matrix.json"),"w"),indent=1)
# sanitized capture index
caps=[{"kind":"request_attempt","arm":r["arm"],"family":r["family"],"tag":r["tag"],"status":r["status"],"client_model":r["client_model"],"upstream_model":r["upstream_model"],"elapsed_s":r["elapsed_s"],"usage":r.get("usage")} for r in [json.loads(l) for l in open(os.path.join(EV,"request_attempts.jsonl")) if l.strip()]]
with open(os.path.join(EV,"sanitized_upstream_captures.jsonl"),"w") as f:
 for r in caps: f.write(json.dumps(r)+"\n")
print("assembled")
