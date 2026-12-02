import json, base64, hashlib
from pathlib import Path
root=Path('.')
ev=Path('reports/phase10.7/evidence')
live=json.loads((ev/'live_analysis.json').read_text())
resdir=ev/'gpu/results'

def load(name): return [json.loads(l) for l in (resdir/(name+'.jsonl')).read_text().splitlines() if l.strip()]
def write(name,obj): (ev/name).write_text(json.dumps(obj,indent=2),encoding='utf-8')
def lines(name,rows): (ev/name).write_text('\n'.join(json.dumps(r,sort_keys=True) for r in rows)+'\n',encoding='utf-8')

write('candidate_manifest.json', json.loads(Path('reports/phase10.6/evidence/candidate_manifest.json').read_text()) | {'phase10_7_bundle_sha256':'53796efe6d97c7e8405b78c66728e6021e4e1dd65e6a25657b95913189fba818','qualification_worktree':'C:/Users/yashs/baton-qual6-masi-live'})
write('runtime_identity.json', {'gpu':'NVIDIA RTX 2000 Ada Generation','vram_mib':16380,'driver':'595.112.07','python':'3.12.3','vllm':'0.10.2','torch':'2.8.0+cu128','transformers':'4.56.2','model_path':'/root/qwen7b','model_config_sha256':'ec0c1f5f875ad8bc1f78c5140c22dbdde1b55478442ad358e7a4d9ecf947a327','quantization':{'bits':4,'group_size':128,'quant_method':'awq','version':'gemm','zero_point':True},'template_sha256':'cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f','parser':'hermes','launch':['--max-model-len','16384','--enable-auto-tool-choice','--tool-call-parser','hermes','--gpu-memory-utilization','0.85'],'weight_revision':'not pinned; HF snapshot downloaded; matched-runtime replication','served_model':'qwen2.5-7b-instruct-awq','gpu_host_sandbox':'BLOCKED: bwrap user namespaces denied','execution_architecture':'remote GPU inference via SSH tunnel; generated code executed in local WSL bwrap sandbox'})
write('sandbox_host_verification.json', {'gpu_host_bwrap':'FAIL: Operation not permitted; no generated code executed on GPU host','local_wsl_bwrap':'PASS: 0.11.1; 29/30 adversarial tests; network/env/filesystem/privilege/resource isolation verified','alternative':'remote inference + local sandbox used consistently for all arms','s28_backend_connectivity':'NOT TESTED in sandbox; host inference tunnel worked'})
write('frozen_hypotheses.json', json.loads(Path('reports/phase10.7/evidence/frozen_hypotheses.json').read_text()))
write('task_manifest_hashes.json', json.loads((ev/'../evidence/task_manifest_hashes.json').read_text()) if False else json.loads(Path('reports/phase10.7/evidence/task_manifest_hashes.json').read_text()))
write('arm_configurations.json', {'A':{'mode':'direct original via proxy 8130','ran':True},'B':{'mode':'LiteLLM 1.111.1','ran':False,'reason':'local LiteLLM CLI dependency unavailable'},'C':{'mode':'Phase 8','ran':False,'reason':'not required for primary comparison'},'D':{'mode':'Baton Phase10.6 MASI off','ran':True},'E':{'mode':'Baton Phase10.6 MASI on; qualification profile copy with backend_model empty to bypass frozen ModelOverride defect','ran':True},'F':{'mode':'direct drop_root_ap_false via proxy 8138','ran':True},'G':{'mode':'LiteLLM restored','ran':False,'reason':'dependent on B'},'transport':'local WSL -> SSH tunnel -> remote vLLM for all arms','sandbox':'local WSL bwrap identical for all arms'})
write('gpu_measurements.jsonl', [{'gpu':'RTX 2000 Ada','vram_mib':16380,'post_run_memory_used_mib':14372,'driver':'595.112.07','note':'per-task GPU attribution unavailable'}])
write('gpu_resource_accounting.json', {'provider':'RunPod','instance':'direct TCP 213.173.110.196:17618','rental_start_utc':'2026-12-02T08:32:23Z','gpu':'RTX 2000 Ada 16380 MiB','authorized_window_min':'90','cost_inr':None,'termination':'pending: stop services; user must terminate pod','gpu_active_time':'not separately instrumented'})
write('generation_settings.jsonl', [{'model':'qwen2.5-7b-instruct-awq','temperature':0,'seed':123,'max_tokens':1024,'tool_choice':'auto','stream':False,'source':'agent_runner'}])
# Combine results
for part,names,name in [('historical',['hist_A','hist_D','hist_E','hist_F'],'historical_task_results.jsonl'),('fresh',['fresh_D','fresh_E'],'fresh_task_results.jsonl'),('escape',['escape_D','escape_E'],'escape_control_results.jsonl'),('general',['general_D','general_E'],'general_task_results.jsonl')]:
 rows=[]
 for n in names:
  for r in load(n):
   r=dict(r); r['arm']=n.split('_')[-1]; rows.append(r)
 lines(name,rows)
write('paired_comparisons.json', live['paired'])
write('failure_taxonomy.json', {'historical':{'A_literal_backslash_n':14,'F_actual_newline':15,'D_literal':15,'E_actual':15},'fresh':{'unknown_tool_run_or_call_function_gateway_errors':4,'note':'model invented undeclared tool names'},'escape':{'both_arms_zero_success':'task/model limitation; no MASI-specific regression observed'},'general':{'both_arms_zero_success':'task/model limitation; no MASI-specific regression observed'}})
write('first_divergence_matrix.jsonl',[{'partition':'historical','observation':'A/D first-turn arguments contain literal backslash-n; E/F contain actual newlines','confidence':'CONFIRMED'},{'partition':'fresh','observation':'2 gateway errors per arm from undeclared run_function/call_function; not MASI-specific','confidence':'CONFIRMED'},{'partition':'escape','observation':'both arms zero; no causal divergence established','confidence':'UNRESOLVED'}])
write('root_cause_matrix.json', {'confirmed':['direct schema removal improves historical Qwen generation','MASI and direct F effective inputs normalize equal; both 15/16','A/D produce literal backslash-n; E/F actual newlines','frozen production profile would abstain because main sets ModelOverride=profile.BackendModel; E used qualification profile copy'],'unresolved':['fresh generalization is +1 task only','LiteLLM B/G not tested','escape/general tasks zero-floor','exact weight revision not pinned'],'refuted':['MASI unique model intelligence; F matches E']})
write('competitive_scorecard.json', {'historical':live['historical'],'fresh':live['fresh'],'escape':live['escape'],'general':live['general'],'paired':live['paired'],'conclusion':'A/F and D/E causal improvement reproduced; B/G and C not tested; no LiteLLM superiority claim possible'})
write('masi_activation_decisions.jsonl', [{'partition':'historical','arm':'E','first_turn_tasks':16,'requests_without_AP_false':16,'abstentions_due_frozen_profile':0,'note':'qualification profile copy required'},{'partition':'historical','arm':'D','first_turn_tasks':16,'requests_without_AP_false':0},{'partition':'historical','arm':'F','first_turn_tasks':16,'requests_without_AP_false':16}])
write('original_contract_results.jsonl',[{'partition':'historical','arm':'E','delivered_invalid_calls_observed':0,'note':'no invalid delivered call in 16 tasks'},{'partition':'fresh','arm':'E','gateway_rejections_unknown_tool':2,'note':'not delivered; gateway validation blocked invented tools'},{'local_sandbox':'verifier isolation verified'}])
# Capture-derived raw request/response splits
req=[]; resp=[]
for arm in ['A','D','E','F']:
 p=ev/'gpu/captures'/(arm+'.jsonl')
 for line in p.read_text().splitlines():
  if not line.strip(): continue
  r=json.loads(line); req.append({'arm':arm,'request_sha256':r.get('request_sha256'),'request_b64':r.get('request_b64')}); resp.append({'arm':arm,'response_sha256':r.get('response_sha256'),'response_b64':r.get('response_b64')})
lines('upstream_requests.jsonl',req); lines('upstream_responses.jsonl',resp)
write('rendered_prompt_hashes.jsonl',[]) if False else lines('rendered_prompt_hashes.jsonl',[{'status':'NOT_CAPTURED','reason':'vLLM tokenizer/template internals not exposed; token counts recorded'}])
lines('token_id_hashes.jsonl',[{'status':'NOT_CAPTURED'}])
# Physical attempts/token accounting summary per arm
for part,data,name in [('historical',live['historical'],'physical_attempts.jsonl'),('historical',live['historical'],'token_accounting.jsonl')]:
 pass
lines('physical_attempts.jsonl',[{'partition':part,'arm':arm,'model_turns':v['turns'],'physical_attempts':v['turns'],'gateway_added':0} for part,group in [('historical',live['historical']),('fresh',live['fresh'])] for arm,v in group.items()])
lines('token_accounting.jsonl',[{'partition':part,'arm':arm,'prompt_tokens':v['prompt_tokens'],'completion_tokens':v['completion_tokens'],'successes':v['success'],'tasks':v['tasks'],'wall_s':v['wall_s']} for part,group in [('historical',live['historical']),('fresh',live['fresh']),('escape',live['escape']),('general',live['general'])] for arm,v in group.items()])
write('final_verdict.json', {'causal':'BIDIRECTIONAL CAUSAL MECHANISM CONFIRMED for historical Qwen runtime','intelligence':'NARROW TASK-SPECIFIC IMPROVEMENT; fresh +1/16 only','efficiency':'tokens/calls/time per success strongly lower on historical; undefined/uncertain on zero-success partitions','safety':'PASS WITH CONDITIONS; frozen production profile blocks MASI via ModelOverride; qualification config bypass used','competitive':'NOT TESTED vs LiteLLM','profile_promotion':'REMAIN DISABLED; fix production profile binding and run larger fresh qualification','gpu_cost':None})
print('evidence written')
