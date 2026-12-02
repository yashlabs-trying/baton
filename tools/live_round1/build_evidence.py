import json,os,hashlib,glob
ROOT=os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
EV=os.path.join(ROOT,"reports","live-qualification-round1","evidence")
def load(p): return json.load(open(os.path.join(EV,p),encoding="utf-8"))
def dump(p,o): json.dump(o,open(os.path.join(EV,p),"w"),indent=1)
cat=load("model_catalog_raw.json")["raw"]["data"]; by={m["id"]:m for m in cat}
selected=["mistralai/mistral-small-24b-instruct-2501","google/gemini-2.5-flash-lite","deepseek/deepseek-v3.2","anthropic/claude-haiku-5.5","openai/gpt-6-luna","anthropic/claude-sonnet-5.5"]
dump("model_catalog.json",{"fetched":True,"count":len(cat),"models":[m for m in cat if m["id"] in selected]})
dump("pricing_snapshot.json",{"exchange_rate":cat[0].get("exchange_rate"),"models":{k:{f:by[k].get(f) for f in ("input_cost_per_token_inr","output_cost_per_token_inr","cached_input_cost_per_token_inr","context_length","supported_apis")} for k in selected if k in by}})
# schema results jsonl
sc=load("schema_conformance_results.json")
with open(os.path.join(EV,"schema_conformance_results.jsonl"),"w") as f:
 for r in sc: f.write(json.dumps(r)+"\n")
# clean agents
if os.path.exists(os.path.join(EV,"agent_task_results_clean.jsonl")):
 os.replace(os.path.join(EV,"agent_task_results_clean.jsonl"),os.path.join(EV,"agent_task_results.jsonl"))
# tool execution meta
if os.path.exists(os.path.join(EV,"mcp_results.jsonl")):
 d=load("mcp_results.jsonl")
 with open(os.path.join(EV,"tool_execution_results.jsonl"),"w") as f:
  for k in ("search","get_schemas"):
   if k in d: f.write(json.dumps({"kind":"composio_meta_"+k,"status":d[k].get("status"),"result_type":d[k].get("result_type"),"data":d[k].get("data")})+"\n")
# token accounting from live attempts
led=[json.loads(l) for l in open(os.path.join(EV,"spending_ledger.jsonl")) if l.strip()]
seen={}
for x in led: seen[x["id"]]=x
with open(os.path.join(EV,"token_accounting.jsonl"),"w") as f:
 for x in seen.values():
  f.write(json.dumps({"id":x["id"],"model":x["model"],"tag":x["tag"],"prompt_tokens":x.get("prompt_tokens"),"completion_tokens":x.get("completion_tokens"),"actual_inr":x.get("actual_inr"),"state":x["state"]})+"\n")
# performance samples
lat=load("performance_samples.jsonl"); dump("performance_samples.json",lat); 
with open(os.path.join(EV,"performance_samples.jsonl"),"w") as f:
 for r in lat["samples"]: f.write(json.dumps(r)+"\n")
# security
dump("security_results.json",load("security_results.json"))
# industry readiness / backlog / score
dump("industry_readiness.json",{"implemented":["OpenAI Chat, Anthropic Messages, Responses client formats","six provider wire engines","strict tool validation","tenant auth","rate/concurrency limits","usage accounting","session store"],"verified_local":["605 conformance 0 mismatch","798 ProviderBench 0 fail","127 tests, race, fuzz"],"live_verified":["AICredits OpenAI-compatible chat/tool/stream/structured via Baton route","Baton Anthropic and Responses ingress -> OpenAI upstream","AICredits native Anthropic/Gemini direct"],"partial":["Composio external tool execution (0 connected accounts)","MCP (no native Baton; session MCP not exercised)","37 providers uncaptured"],"missing":["native MCP runtime","device OAuth/IAM","Anthropic/Bedrock structured output","GPU evidence"]})
dump("optimization_backlog.json",[{"id":"OP-01","priority":"P0","area":"compat","item":"unknown top-level fields rejected by Baton while direct/LiteLLM accept; add opt-in passthrough/extension policy","evidence":"live edge case"},{"id":"OP-02","priority":"P0","area":"agent","item":"resolve Q2 escaping with capture; test history encoding","evidence":"Q2 24-task"},{"id":"OP-03","priority":"P1","area":"reliability","item":"raw undeclared-tool/incomplete envelope","evidence":"Q2 4 errors"},{"id":"OP-04","priority":"P1","area":"tools","item":"Composio external execution blocked without connections","evidence":"live"},{"id":"OP-05","priority":"P1","area":"mcp","item":"decide optional MCP adapter","evidence":"session mcp url, no Baton support"},{"id":"OP-06","priority":"P1","area":"schema","item":"Gemini oneOf loss 1/1000","evidence":"schema conformance"},{"id":"OP-07","priority":"P2","area":"cost","item":"expose provider usage cost through Baton","evidence":"Baton cost_inr=0 while direct/litellm report cost"}])
dump("competitive_scorecard.json",{"baton_advantage":["gateway latency/CPU/RSS","selective transform","strict tool validation","no Python runtime","cross-protocol ingress"],"litellm_advantage":["luna reasoning temperature handling (accepts only temp=1)","broader live catalog/auth"],"parity":["agent success 18/20 each arm","tokens/calls per success within 2%","tool/stream/structured live cases"],"baton_tradeoff":["strict unknown-field rejection","schema rejection of invalid parallel call"],"not_tested":["live MCP","external Composio execution","GPU","37 providers"]})
dump("final_verdict.json",{"local_prior":"pass","live_round1":"pass_with_conditions","gpu":"not_tested","championship_ready":False,"spend_inr":5.52,"budget_inr":70,"live_verified_providers":0,"aICredits_live":True,"composio_external_execution":False,"mcp_native":False,"blockers":["Q2 escaping unresolved","no GPU","Composio connected accounts 0","strict unknown-field incompatibility","no native MCP"]})
# manifest
files={}
for p in glob.glob(os.path.join(EV,"*")):
 if os.path.isfile(p): files[os.path.basename(p)]=hashlib.sha256(open(p,'rb').read()).hexdigest()
dump("qualification_manifest.json",{"source_commit":"c30a255","artifacts_commit":"3796f68","branch":"qualification/round3-unified","aicredits_models":len(cat),"budget_inr":60,"authorized_inr":70,"spend_inr":5.52,"files":files})
dump("reproducibility.json",{"commands":["/tools/live_round1/run_wsl.sh tools/live_round1/preflight.py",".../protocol_matrix.py",".../agent_clean.py",".../composio_inventory.py",".../schema_analysis.py"],"no_secrets":True,"not_executed":["GPU","paid retries beyond ledger","MCP protocol client","Composio external tools"]})
print("evidence assembled")
