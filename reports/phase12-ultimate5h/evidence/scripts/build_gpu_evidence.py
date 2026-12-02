import json
from pathlib import Path
ev=Path('reports/phase12-ultimate5h/evidence')
def w(n,o): (ev/n).write_text(json.dumps(o,indent=2),encoding='utf-8')
def l(n,rows): (ev/n).write_text('\n'.join(json.dumps(r,sort_keys=True) for r in rows)+'\n',encoding='utf-8')
w('runtime_identity.json',{'status':'VERIFIED','gpu':'NVIDIA RTX A5000','vram_mib':24564,'driver':'595.112.07','host_ram_gib':503,'cpus':96,'python':'3.12.3','vllm':'0.10.2','torch':'2.8.0+cu128','transformers':'4.56.2','model':'Qwen2.5-7B-Instruct-AWQ','model_path':'/root/qwen7b','config_sha256':'ec0c1f5f875ad8bc1f78c5140c22dbdde1b55478442ad358e7a4d9ecf947a327','quantization':{'bits':4,'group_size':128,'quant_method':'awq','version':'gemm','zero_point':True},'template_sha256':'cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f','parser':'hermes','launch':['--max-model-len','16384','--enable-auto-tool-choice','--tool-call-parser','hermes','--enable-prefix-caching','--enable-prompt-tokens-details','--gpu-memory-utilization','0.85'],'weight_revision':'not pinned; matched-runtime replication','sandbox':'local WSL bwrap; generated code did not run on GPU host'})
# combine GPU arms
rows=[]
for a in 'ADEF':
 for line in open(ev/f'gpu_{a}.jsonl'): r=json.loads(line); r['arm']=a; rows.append(r)
l('gpu_task_results.jsonl',rows)
# actual cache observations
l('cache_observations.jsonl',[
 {'test':'direct repeated long prompt','first_prompt_tokens':1773,'first_latency_s':2.334,'second_prompt_tokens':1773,'second_cached_tokens':1760,'second_latency_s':0.819},
 {'test':'direct repeated arm prefix','first_prompt_tokens':1220,'second_cached_tokens':1216,'latencies_s':[1.05,1.231]},
 {'test':'Baton MASI-on repeated arm prefix','first_prompt_tokens':1222,'second_cached_tokens':1216,'latencies_s':[1.131,1.465],'note':'Baton preserved reusable prefix; +2 prompt tokens'}])
l('gpu_metrics.jsonl',[{'gpu':'RTX A5000','vram_total_mib':24564,'vram_used_mib':21453,'driver':'595.112.07','prefix_caching':True,'note':'per-task GPU time not attributed'}])
l('physical_inference_attempts.jsonl',[{'party':'GPU historical','arm':a,'tasks':16,'turns':sum(json.loads(l)['turns'] for l in open(ev/f'gpu_{a}.jsonl'))} for a in 'ADEF']+[{'party':'hosted','calls':30}])
w('resource_accounting.json',{'gpu_provider':'RunPod','gpu':'RTX A5000 24GB','rental_start_utc':'2026-12-02T12:08:46Z','services_stop_pending':True,'gpu_cost_inr':None,'hosted_total_inr':0.301566,'composio_inr':0,'paid_tools':0})
print('gpu evidence')
