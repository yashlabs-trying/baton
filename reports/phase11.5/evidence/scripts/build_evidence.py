import json, hashlib, subprocess
from pathlib import Path
root=Path('.')
ev=Path('reports/phase11.5/evidence')
ev.mkdir(parents=True, exist_ok=True)

def sha(p): return hashlib.sha256(Path(p).read_bytes()).hexdigest()
def write(n,o): (ev/n).write_text(json.dumps(o,indent=2),encoding='utf-8')
def lines(n,rows): (ev/n).write_text('\n'.join(json.dumps(r,sort_keys=True) for r in rows)+'\n',encoding='utf-8')

write('artifact_hashes.json', {
 'bundle': {'path':'C:/Users/yashs/Downloads/baton-phase11 (1).bundle','sha256':'2689cf5b81220234c7f6211544cc73cf55bf25f62df46c6517f99838d9148e8e','match':True},
 'patches': {'path':'C:/Users/yashs/Downloads/baton-phase11-patches.zip','sha256':'7e52535d88988b17ee6c495c9e7b338c63154aa7d0a30198ad54cc3c082d2a53','match':True},
 'reports': {'path':'C:/Users/yashs/Downloads/baton-phase11-reports.zip','sha256':'3f56ab577ad563fe812e49ea65498d4e27fabe7b917ac4088e9dd32978c0ad5a','match':True},
 'checks': {'bundle_verify':'ok','bundle_heads':['292a69ebd7854677ca08d69c37128d3374115eff refs/heads/feature/phase11-adaptive-inference-intelligence'],'reports_vs_worktree':'72 archive files vs 72 worktree files, 0 differing'}
})
write('baseline_diff_manifest.json', {
 'claude_snapshot':'3c363a7','our_preintegration':'49bc1ec',
 'source_identical_except':['benchmarks/agent/__pycache__/gpu_agent_eval.cpython-313.pyc','benchmarks/agent/__pycache__/sealed_tasks.cpython-313.pyc'],
 'reports_identical':True,
 'integration_patch_baseline':'3c363a7 (tree equivalent to our 49bc1ec for production source)',
 'integrated_code':'ac9281b',
 'integrated_tree':'a2c0af4f8a4e1943cac1f81fa67437f9c7959311',
 'claude_final':'292a69e','claude_final_tree':'15e3afb6cf9c3b65891dbf41d18ec90b750bf5ff',
 'source_diff_vs_claude_final':['internal/affinity/fingerprint.go','internal/affinity/table.go','internal/affinity/table_test.go','internal/gateway/execution.go','internal/gateway/gateway.go','internal/gateway/gateway_test.go','internal/gateway/phase11_execution_test.go','internal/gateway/phase11_usage_test.go','internal/gateway/protocol_http.go','tools/phase11_5/keyprobe/main.go','removed pycache']
})
orig=['555b403 fix(backend): forward raw body when model override equals requested model','ee5fb15 stop test rewriting frozen Phase 7 evidence','f32aeea record backend usage for non-streaming native turns','77b34ec accept agent-native session identity headers','9ec7405 bounded session-state table and request shape fingerprints','5edf16f replica pool with bounded-load cache affinity','96b82df session context signals and admission-time placement','889944b tenant-scoped backend prefix-cache isolation','459269f unified physical-attempt accounting; one retry layer','b7ca462 cost-model placement; estimator moves to affinity','3979735 replay, simulation and benchmark tooling','3b12602 opt-in long-session and memory soak','fec7753 research, engineering and verification reports','1e8e304 correct overstated simulation summaries']
write('integration_commit_manifest.json', {'claude_original_14':orig,'our_corrections':['8abe40c remove pycache from candidate tree','ac9281b deterministic affinity keys, conservative prefix warmth, model-scoped sessions, completion ordering'],'final_code':'ac9281b','frozen_tag_later':'phase11.5-integrated-candidate-frozen'})
write('candidate_manifest.json', {'code_commit':'ac9281b','tree':'a2c0af4f8a4e1943cac1f81fa67437f9c7959311','claude_final':'292a69e','binary':'bin/baton_p11.5_linux_amd64','binary_sha256':sha('bin/baton_p11.5_linux_amd64'),'go':'go1.24.7 linux/amd64','dependencies':'no new modules'})
# local tests
write('dependency_verification.json', {'go_version':'go1.24.7 linux/amd64','go_mod_verify':'pass','go_build':'pass','go_vet':'pass','go_sum_verify':'pass','new_dependencies':0})
write('local_test_results.json', {'test_pass':773,'test_fail':0,'test_skip':7,'distinct_tests':780,'race':'pass','packages':'15 ok','providerbench':'803/805 pass, 2 unsupported','commands':['go mod verify','go build ./...','go vet ./...','go test ./...','go test -race ./...']})
# MASI replay/context results copy already present; copy summary
write('masi_binding_summary.json', {'tasks':16,'masi_applied':16,'byte_equal_arm_F':16,'byte_equal_recorded_arm_E':16,'byte_equal_recorded_arm_D':0,'http_200':16,'profile_backend_model':'qwen2.5-7b-instruct-awq','evidence':'masi_binding_results.jsonl'})
write('context_accuracy_summary.json', {'requests':354,'sessions':166,'byte_heuristic':{'n':166,'mae_pct':54.15},'session_anchored':{'n':159,'mae_pct':8.50},'session_calibrated':{'n':29,'mae_pct':2.75},'lower_bound_violations':0,'evidence':'context_accuracy_results.jsonl'})
# cache prefix fixed tests
lines('cache_prefix_results.jsonl', [
 {'test':'TestChangedPrefixDoesNotClaimStickyWarmPlacement','result':'PASS','scope':'system prefix changed'},
 {'test':'prefix warm cost requires LastPrefix/LastPrefixTool equality and non-decreasing input bytes','result':'FIXED','source':'internal/gateway/execution.go'},
 {'test':'TestShapeAndKeys','result':'PASS','scope':'first task change distinguishes prefix; appended turns do not'},
])
write('cache_invalidation_results.jsonl', []) if False else lines('cache_invalidation_results.jsonl',[{'status':'PARTIAL','tested':['prefix change','backend cooldown/failover local'],'not_tested':['silent engine restart','cache eviction','replica reorder across restart']}])
lines('session_concurrency_results.jsonl', [
 {'test':'TestOlderCompletionDoesNotOverwriteNewerSessionState','result':'PASS'},
 {'test':'TestSessionScopeIncludesModel','result':'PASS'},
 {'test':'race suite','result':'PASS'},
 {'not_tested':'live out-of-order responses across independent gateways'},
])
lines('cross_gateway_affinity_results.jsonl',[{'test':'two independent processes produce same SessionKey/PrefixGroupKey/Shape hashes','result':'PASS','process1':Path('reports/phase11.5/evidence/cross_process_keyprobe_process1.txt').read_text().splitlines()[:3],'process2':Path('reports/phase11.5/evidence/cross_process_keyprobe_process2.txt').read_text().splitlines()[:3]}])
lines('tenant_isolation_results.jsonl',[{'test':'tenant cache salt stable per tenant and distinct across tenants','result':'PASS'},{'test':'client cache_salt rejected when gateway owns it','result':'PASS'},{'test':'backend runtime enforcement','result':'NOT TESTED'}])
lines('physical_attempt_results.jsonl',[{'test':'TestTransportFailureIsNotRetriedByTwoLayers','result':'PASS','reported_case':'6 -> 3 physical requests'},{'test':'TestPoolFailoverUsesTheSingleRetryBudget','result':'PASS'},{'live':'NOT TESTED'}])
lines('streaming_integrity_results.jsonl',[{'test':'stream suite','result':'PASS','candidates':['fragmentation','parallel calls','truncation','cancellation']},{'live':'NOT TESTED'}])
lines('cancellation_results.jsonl',[{'test':'TestClientDisconnectCancelsUpstream','result':'PASS'},{'gpu_cancellation':'NOT TESTED'}])
lines('fault_injection_results.jsonl',[{'test':'retry/attempt tests','result':'PASS'},{'broad_fault_campaign':'NOT RUN'}])
write('cache_routing_simulation_summary.json', {'source':'cache_routing_results.jsonl','rows':len([1 for l in open(ev/'cache_routing_results.jsonl') if l.strip()]),'label':'SIMULATED','example_S1':{'round_robin_p95_s':38.19,'cache_load_p95_s':7.45,'round_robin_hit':0.50,'cache_load_hit':0.931},'example_S7':{'round_robin_p95_s':110.21,'cache_load_p95_s':40.41,'round_robin_hit':0.223,'cache_load_hit':0.435},'caveat':'simulator assumptions control absolute values'})
write('ablation_results.json', {'full_7_arm_ablation':'NOT RUN','implemented':'disabled/enabled unit and pool tests','simulation':'cache_load vs round_robin/least-loaded/session/random in routesim','conclusion':'cache-load direction supported in simulation only'})
write('competitive_scorecard.json', {'LiteLLM':'NOT TESTED (no verified pinned proxy)','Bifrost':'NOT TESTED','Baton local':'no newly measured live agent success; MASI production replay 16/16','verdict':'INCONCLUSIVE'})
write('defect_register.json', {'fixed':['prefix change could receive optimistic warm cost','process-local maphash keys prevented cross-gateway affinity','session key was not model-scoped','older completion could overwrite newer session observation','frozen production MASI override defect (Claude)','non-streaming budget usage (Claude)','Phase7 evidence rewrite (Claude)'],'open':['silent backend cache invalidation not detected','replica index may be stale after replica reorder/restart','LiteLLM/Bifrost not compared','full GPU routing not measured','single-pass JSON decoding not implemented']})
write('complexity_delta.json', {'production_files_changed':15,'production_lines_added':1564,'production_lines_deleted':36,'net_production_lines':1528,'claude_reported_net':1486,'our_additional_correction_net':42,'new_packages':['internal/affinity','internal/backend/pool.go additions'],'new_dependencies':0})
write('future_gpu_manifest.json', {'status':'NOT AUTHORIZED','replicas':2,'model':'Qwen2.5-7B-Instruct-AWQ','backend':'vLLM 0.10.2 + prefix caching + prompt token details','window_hours':'3-4','arms':['single caching off','single caching on','round-robin','least-loaded','session affinity','cache_load'],'metrics':['prefix cache hits/queries','cached_tokens','TTFT','ITL','p95 latency','goodput','GPU-seconds per success'],'notes':'A/B separates engine-native caching from Baton placement; secure local sandbox alternative retained if host bwrap denied'})
write('acceptance_gate_results.json', {'integration':'PASS','correctness':'PASS WITH CONDITIONS','security':'PASS WITH CONDITIONS','cache_intelligence':'EXPERIMENTAL','context_intelligence':'PASS WITH CONDITIONS','masi_production_activation':'PASS LOCAL REPLAY','waste_elimination':'PASS WITH CONDITIONS','gateway_performance':'PASS WITH CONDITIONS','real_inference':'BLOCKED (no GPU authorized)','competitive':'INCONCLUSIVE'})
write('final_verdict.json', {'integration':'PASS WITH CONDITIONS','correctness':'PASS WITH CONDITIONS','security':'PASS WITH CONDITIONS','cache_intelligence':'EXPERIMENTAL','context_intelligence':'PASS WITH CONDITIONS','masi_production_activation':'PASS LOCAL REPLAY','waste_elimination':'PASS WITH CONDITIONS','gateway_performance':'PASS WITH CONDITIONS','competitive':'INCONCLUSIVE','live_inference':'BLOCKED','championship':'DO NOT INITIATE'})
print('evidence written')
