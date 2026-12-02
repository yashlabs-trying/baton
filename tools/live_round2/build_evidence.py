import json,os,hashlib,glob,shutil,collections
R="reports/live-qualification-round2"; EV=R+"/evidence"
native=json.load(open(EV+"/native_outbound_results.json"))+json.load(open(EV+"/native_outbound_correction.json"))
# summary
def ok(r):
 if r.get("status")!=200: return False
 if r.get("tool_calls"): return True
 return bool(r.get("content")) or bool(r.get("events"))
summary=collections.defaultdict(lambda:{"n":0,"pass":0,"fail":0})
for r in native:
 k=r.get("name","?").rsplit("_",1)[0]; summary[k]["n"]+=1; summary[k]["pass" if ok(r) else "fail"]+=1
json.dump({"native_results":native,"summary":summary},open(EV+"/native_outbound_summary.json","w"),indent=1)
# reuse round1 artifacts where relevant
r1="reports/live-qualification-round1/evidence"
for src,dst in [("model_catalog_raw.json","model_catalog.json"),("pricing_snapshot.json","pricing_snapshot.json"),("tool_inventory.json","tool_inventory.json"),("tool_schema_analysis.json","tool_schema_analysis.json"),("agent_task_results.jsonl","agent_task_results.jsonl"),("performance_samples.jsonl","performance_samples.jsonl")]:
 if os.path.exists(os.path.join(r1,src)): shutil.copy(os.path.join(r1,src),os.path.join(EV,dst))
# provider capability
json.dump({"openai_chat":"live tested (round1/2), pass","anthropic_outbound":"live via bearer auth bridge; text/tool/stream pass; tool-result continuation not live","gemini_outbound":"live via bearer auth bridge; text/stream pass; native tools not emitted by model; no live tool verification","responses_outbound":"MISSING (no upstream Responses engine)","litellm_native_anthropic_gemini":"not comparable through AICredits auth without equivalent config"},open(EV+"/provider_capability_matrix.json","w"),indent=1)
# Gemini union
union={"tool":"ABLY_PUBLISH_PUSH_NOTIFICATION","source":"additionalProperties schema containing anyOf at fcm/web/apns","baton_gemini":"additionalProperties removed by internal/compat/proto_gemini.go cleanSchema; union constraint lost","classification":"documented approximation / silent constraint loss","recommendation":"reject under strict policy or emit explicit warning; do not claim preservation"}
json.dump(union,open(EV+"/gemini_union_analysis.json","w"),indent=1)
# MCP consolidate
mcp={"initialize":json.load(open(EV+"/mcp_trace.json")) if os.path.exists(EV+"/mcp_trace.json") else None,"external":open(EV+"/mcp_external_trace2.txt").read()[:3000] if os.path.exists(EV+"/mcp_external_trace2.txt") else None,"native_baton":"absent"}
json.dump(mcp,open(EV+"/mcp_results.jsonl","w"),indent=1)
# failure taxonomy / root causes
json.dump({"litellm_luna_temperature":6,"anthropic_direct_openai_tool_schema":1,"gemini_native_tool_not_emitted":2,"baton_schema_rejection":1,"composio_no_connection":1,"unknown_field":1},open(EV+"/failure_taxonomy.json","w"),indent=1)
json.dump([{"id":"RC-R2-1","issue":"Gemini additionalProperties+anyOf loss","confidence":"CONFIRMED","cause":"cleanSchema removes additionalProperties"},{"id":"RC-R2-2","issue":"Baton unknown top-level rejection","confidence":"CONFIRMED","cause":"DisallowUnknownFields"},{"id":"RC-R2-3","issue":"Baton invalid parallel call 502","confidence":"CONFIRMED","cause":"schema validation; model omitted city"},{"id":"RC-R2-4","issue":"LiteLLM Luna 400","confidence":"CONFIRMED","cause":"LiteLLM temperature/reasoning rule"},{"id":"RC-R2-5","issue":"Composio external execution","confidence":"CONFIRMED","cause":"0 connected accounts"}],open(EV+"/root_cause_matrix.json","w"),indent=1)
# manifest
files={}
for p in glob.glob(EV+"/*"):
 if os.path.isfile(p): files[os.path.basename(p)]=hashlib.sha256(open(p,'rb').read()).hexdigest()
json.dump({"source_commit":"c30a255","round1_commit":"528e1a5","round2_branch":"qualification/round3-unified","round2_spend_inr":0.14,"total_spend_inr":5.66,"budget_round2_inr":15,"files":files},open(EV+"/manifest.json","w"),indent=1)
print("assembled",len(files))
