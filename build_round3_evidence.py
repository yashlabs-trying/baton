#!/usr/bin/env python3
import json, shutil
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parent
OUT = ROOT / "reports/intelligence-lab-live-round3"
EV = OUT / "evidence"
EV.mkdir(parents=True, exist_ok=True)

def load(p):
    return [json.loads(x) for x in Path(p).read_text(encoding="utf-8").splitlines() if x.strip()]
def jload(p):
    return json.loads(Path(p).read_text(encoding="utf-8"))
def write(n,o):
    (EV/n).write_text(json.dumps(o,indent=1,sort_keys=True)+"\n",encoding="utf-8")
def lines(n,rows):
    (EV/n).write_text("\n".join(json.dumps(r,sort_keys=True) for r in rows)+"\n",encoding="utf-8")

runs = {k: load(OUT/k/"experiment_results.jsonl") for k in ["generalization","shortlist","k2-generalization"]}
guided = load(OUT/"guided_generation_replication.jsonl")
recall = load(EV/"required_tool_recall.jsonl") if (EV/"required_tool_recall.jsonl").exists() else []
cache = jload(OUT/"cache_probe.json")
for k,v in runs.items(): lines(f"{k.replace('-','_')}_results.jsonl",v)
lines("guided_generation_results.jsonl",guided)
lines("cross_model_results.jsonl",[{"status":"NOT_TESTED","reason":"No hosted/AICredits spend was authorized in Round 3."}])
lines("real_tool_execution_results.jsonl",[{"status":"BLOCKED","reason":"No authorized Composio accounts/credentials were supplied."}])
lines("dependency_coverage.jsonl",[{"status":"NOT_TESTED","reason":"No trusted dependency metadata was frozen; only required_tool_recall was measured."}])
lines("restoration_results.jsonl",[{"status":"PARTIAL","reason":"Full-catalog restoration was used by the frozen policy; selective restoration was not implemented/executed."}])
lines("cache_observations.jsonl",[{"status":"UNKNOWN","cache_probe":cache,"reason":"Usage cached_tokens=0 and prefix metric deltas were zero; cannot attribute cache."}])
lines("actual_compute_observations.jsonl",[{"status":"UNKNOWN","reason":"No prefill/decode/TTFT instrumentation was captured; only end-to-end wall time and prompt/completion tokens."}])
lines("useful_work_throughput.jsonl",[{"status":"NOT_TESTED","reason":"No concurrent workload or GPU-hour throughput run."}])
lines("combined_policy_results.jsonl",[{"status":"NOT_TESTED","reason":"No Round 3 Baton combined/Baton-transparent arm was executed; Round 2 combined evidence is retained separately."}])
lines("verified_outcomes.jsonl",[r for k in runs for r in runs[k]])
# trajectories/attempts from live runs
tr=[]
for k in runs:
    p=OUT/k/"agent_trajectories.jsonl"
    if p.exists(): tr += [{**r,"experiment":k} for r in load(p)]
lines("agent_trajectories.jsonl",tr)
for name,outname in [("effective_request_differences","effective_requests"),("physical_attempts","physical_inference_attempts"),("tool_execution_results","tool_execution_results"),("token_usage","token_usage")]:
    rows=[]
    for k in runs:
        p=OUT/k/(name+".jsonl")
        if p.exists(): rows += [{**r,"experiment":k} for r in load(p)]
    lines(outname+".jsonl",rows)

# summaries
def summary(rows):
    d=defaultdict(lambda:{"tasks":0,"success":0,"tokens":0,"calls":0,"wall_ms":0})
    for r in rows:
        x=d[r["condition"]]; x["tasks"]+=1; x["success"]+=int(r["success"]); x["tokens"]+=r["tokens"]; x["calls"]+=r["physical_attempts"]; x["wall_ms"]+=r["wall_ms"]
    for x in d.values():
        x["tokens_per_success"]=round(x["tokens"]/x["success"],1) if x["success"] else None
        x["calls_per_success"]=round(x["calls"]/x["success"],2) if x["success"] else None
        x["wall_s"]=round(x["wall_ms"]/1000,1); del x["wall_ms"]
    return dict(d)
summaries={k:summary(v) for k,v in runs.items()}
write("generalization_summary.json",summaries["generalization"])
write("shortlist_summary.json",summaries["shortlist"])
write("k2_generalization_summary.json",summaries["k2-generalization"])
# paired analysis from generalization
write("paired_statistics.json",{"generalization":jload(OUT/"generalization/paired_analysis.json"),"shortlist_pairs":"NO BASELINE IN SHORTLIST RUN; compare confirmation A from Round 2","guided":jload(OUT/"guided_generation_summary.json")})
# recall aggregate
agg={}
for k in [2,4,6,8,12]:
    vals=[r["all_required"] for r in recall if r["k"]==k]; agg[str(k)]={"all_required_rate":round(sum(vals)/len(vals),4), "n":len(vals)}
write("required_tool_recall.json",{"overall_by_k":agg,"note":"Evaluation-only required-tool metadata; k8 selects all required tools in this constructed cohort; k2 does not."})
# oracle gap on Round2 confirmation already; summarize Round3
og={"generalization":{"full":summaries["generalization"]["A_direct"],"lexical_k8":summaries["generalization"]["D+lexical_prune_k8_restore"],"oracle":summaries["generalization"]["D+oracle_subset"],"k2":summaries["k2-generalization"]["D+lexical_prune_k2"]},
    "shortlist_confirmation":{"k2":summaries["shortlist"]["D+lexical_prune_k2"],"k4":summaries["shortlist"]["D+lexical_prune_k4"],"k6":summaries["shortlist"]["D+lexical_prune_k6"],"k12":summaries["shortlist"]["D+lexical_prune_k12"],"frozen_k8_round2":{"success":24,"tasks":24,"tokens":252020,"tokens_per_success":10500.8},"oracle_round2":{"success":24,"tasks":24,"tokens":40705,"tokens_per_success":1696.0}}}
write("oracle_gap_analysis.json",og)
# negative/regression/security
write("negative_results.jsonl" if False else "negative_results.json",[
 {"mechanism":"lexical pruning generalization","result":"NO MEANINGFUL SUCCESS GAIN","detail":"2/60 vs 1/60 direct; 1 win/1 loss; both-failure 57"},
 {"mechanism":"k2 shortlist on diverse tasks","result":"INSUFFICIENT/UNSAFE","detail":"4/60 vs 1/60; required recall 78.3% overall; multistep 60%"},
 {"mechanism":"k4/k6/k12 shortlist","result":"SCREENING ON CONFIRMATION ONLY","detail":"all 24/24 on homogeneous lookup; required recall 96.7/98.3/100%; not tested on diverse success"},
 {"mechanism":"selective restoration","result":"NOT_TESTED","detail":"full restoration only"},
 {"mechanism":"dependency expansion","result":"NOT_TESTED","detail":"no trusted dependency metadata"},
 {"mechanism":"cross-model","result":"NOT_TESTED","detail":"no hosted authorization"},
 {"mechanism":"real enterprise tools","result":"BLOCKED","detail":"no connected accounts"},
 {"mechanism":"cache computation","result":"UNKNOWN","detail":"no cached_tokens and zero prefix metric deltas in probe"},
])
lines("regression_root_causes.jsonl",[
 {"task_id":"G_*","category":"MODEL_ORCHESTRATION_FAILURE","detail":"1/60 full catalog and 11/60 oracle; model often failed to complete constructed multi-step/ambiguous tasks even with privileged tools; not attributable to lexical selector"},
 {"task_id":"G_*","category":"TOOL_SELECTION_FAILURE","detail":"k8 recall was 100% on required_tools but model task success remained 2/60; selection availability is not sufficient"},
 {"task_id":"shortlist","category":"RECALL_RISK","detail":"k2 required-tool recall 78.3%; multistep 60%"},
])
write("security_results.json",{"propertyNames_fix":"preserved from 13.6","transport_duplicate_replay":"lab fix 9846f62 preserved and tested in Round1/2","tool_authorization":"local fixtures only; no external accounts; original validation preserved","normalization":"not re-executed in Round3 live; Round2 boundaries retained","sealed_holdout":"untouched"})
# policy
write("frozen_final_policy_manifest.json",{"policy":"round2_large_catalog_lexical_prune_v1","status":"FROZEN REFERENCE; NO ROUND 3 REPLACEMENT PROMOTED","activation":{"client_authorization":True,"min_tools":20,"shortlist_k":8,"core":["read_file","write_file","list_files","run_python"],"restore_on_requested_pruned_tool":True},"rejected_variants":["k2 universal","k4 universal","k6 universal","JSON reminder","completion continuation","typed JSON tool","field weighted","token budget"],"conditions":["Round2 confirmation 24/24 vs 15/24","Round3 constructed 60-task cohort failed to generalize (2/60 vs 1/60)","guided generation strong but not integrated"],"limitations":["no diverse-workload success gain","no cross-model","no real accounts","no cache/compute attribution","sealed holdout unopened"]})
write("production_integration_manifest.json",{"status":"NO PRODUCTION CODE CHANGED","proposal_only":True,"required_before_integration":["sealed qualification","authorization contract","catalog recall guard","cache tests","cross-model evidence"]})
write("sealed_qualification_plan.json",{"status":"PREPARED, NOT EXECUTED","holdout":"sealed_holdout.json commitment from Stage A","arms":["Direct","LiteLLM","Baton transparent","Baton frozen lexical policy","Direct equivalent policy"],"authorization":"separate; no access in Round3"})
write("resource_accounting.json",{"gpu":"RTX 2000 Ada 16GB","observed_window_utc":["2026-12-03T11:40:00Z","2026-12-03T12:34:25Z"],"observed_minutes":54.4,"gpu_cost_inr":None,"aicredits_inr":0,"composio_inr":0,"termination_confirmed":False})
write("baseline_manifest.json",{"round2_reports_sha256":"74ce2b23f6a6aa6833287f39dc68da6562e0d98be432c34b5698962b473c4bed","round2_evidence_sha256":"4cd7a5a84ffbfccd4e50f393f16daad80d63c809ef2db2bb0bed89a5721a6b4e","round2_bundle_sha256":"0918f4e3ca0492a8041d8f5a1804739dc54310a8fe7a301b90255fa3fa7f7992","worktree":str(ROOT),"branch":"research/intelligence-frontier-round3"})
write("runtime_identity.json",{"gpu":"NVIDIA RTX 2000 Ada Generation","vram_mib":16380,"driver":"595.91.07","cuda":"13.2","vllm":"0.10.2","model":"Qwen2.5-7B-Instruct-AWQ","context_limit":16384,"tool_parser":"hermes","prefix_caching":True,"template_sha256":"cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f","termination_confirmed":False})
write("experiment_registry.json",{"generalization":["A_direct","D+lexical_prune_k8_restore","D+oracle_subset"],"k2_generalization":["D+lexical_prune_k2"],"shortlist_confirmation":["k2","k4","k6","k12"],"guided_generation":["ordinary","guided_json"],"not_tested":["cross-model","real enterprise","selective restoration","dependency expansion","combined Baton"]})
shutil.copy(ROOT/"reports/round3-auth.json",EV/"authorization_manifest.json")
shutil.copy(OUT/"generalization_manifest.json",EV/"frozen_generalization_manifest.json")
shutil.copy(EV/"required_tool_recall.jsonl",EV/"required_tool_recall_evidence.jsonl") if (EV/"required_tool_recall.jsonl").exists() else None
shutil.copy(ROOT/"reports/intelligence-lab/evidence/sealed_holdout_commitment.json",EV/"sealed_holdout_commitment.json")
write("final_verdict.json",{"artifact_identity":"VERIFIED","frozen_policy_generalization":"FAILED TO SHOW GAIN on constructed ambiguous/multistep cohort; Round2 lookup result remains workload-specific","shortlist":"k2/k4/k6 all 24/24 on homogeneous confirmation; k2 required recall 78.3% and 4/60 on diverse cohort; not safe universal policy","guided_generation":"REPLICATED STRUCTURAL SIGNAL: ordinary 0/24 valid/semantic, guided 23/24 valid and 20/24 semantic","final_policy":"ROUND2 LEXICAL k8 REFERENCE RETAINED; NO NEW UNIVERSAL POLICY","cross_model":"NOT_TESTED","real_tools":"BLOCKED","cache":"UNKNOWN","production":"NO INTEGRATION","sealed_holdout":"UNTOUCHED","championship":"DO NOT INITIATE","gpu_termination_confirmed":False})
print("built")
