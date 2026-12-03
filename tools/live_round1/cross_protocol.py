import json,os,sys,requests,time
sys.path.insert(0,os.path.dirname(__file__))
from budget import Budget
ROOT=os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
EV=os.path.join(ROOT,"reports/live-qualification-round1","evidence")
cat=json.load(open(os.path.join(EV,"model_catalog_raw.json"),encoding="utf-8"))["raw"]["data"]; by={m["id"]:m for m in cat}
budget=Budget(os.path.join(EV,"spending_ledger.jsonl"),60.0,10.0)
key=os.environ["AICREDITS_API_KEY"]
out={}
def send(name,url,headers,body,model,tag):
 p=by[model]; rec=budget.reserve(model,len(json.dumps(body))//3+80,body.get("max_tokens",32),p["input_cost_per_token_inr"],p["output_cost_per_token_inr"],tag=tag)
 t=time.time()
 try:
  r=requests.post(url,headers=headers,json=body,timeout=90); d=r.json(); usage=d.get("usage") or {}; cost=usage.get("cost")
  if cost is not None: budget.reconcile(rec,usage.get("input_tokens",usage.get("prompt_tokens",0)),usage.get("output_tokens",usage.get("completion_tokens",0)),actual_inr=cost)
  else: budget.reconcile(rec,usage.get("input_tokens",usage.get("prompt_tokens",0)),usage.get("output_tokens",usage.get("completion_tokens",0)))
  out[name]={"status":r.status_code,"elapsed_s":time.time()-t,"body":d}
 except Exception as e:
  budget.release(rec,"exception"); out[name]={"error":type(e).__name__+": "+str(e)[:300]}
# Direct Anthropic native
send("direct_anthropic","https://api.aicredits.in/v1/messages",{"Authorization":"Bearer "+key,"anthropic-version":"2023-06-01","Content-Type":"application/json"},{"model":"anthropic/claude-haiku-5.5","max_tokens":32,"messages":[{"role":"user","content":"Reply with OK."}]},"anthropic/claude-haiku-5.5","direct_anthropic")
# Direct Gemini native
send("direct_gemini","https://api.aicredits.in/v1beta/models/google/gemini-2.5-flash-lite:generateContent",{"Authorization":"Bearer "+key,"Content-Type":"application/json"},{"contents":[{"role":"user","parts":[{"text":"Reply with OK."}]}],"generationConfig":{"maxOutputTokens":32}},"google/gemini-2.5-flash-lite","direct_gemini")
# Baton Anthropic ingress -> OpenAI upstream
send("baton_anthropic_ingress","http://127.0.0.1:8120/v1/messages",{"Authorization":"Bearer sk-live-baton-local","x-api-key":"sk-live-baton-local","anthropic-version":"2023-06-01","Content-Type":"application/json"},{"model":"aic/gemini-flash-lite","max_tokens":32,"messages":[{"role":"user","content":"Reply with OK."}]},"google/gemini-2.5-flash-lite","baton_anthropic_ingress")
# Baton Responses ingress -> OpenAI upstream
send("baton_responses_ingress","http://127.0.0.1:8120/v1/responses",{"Authorization":"Bearer sk-live-baton-local","Content-Type":"application/json"},{"model":"aic/gemini-flash-lite","input":"Reply with OK.","max_output_tokens":32},"google/gemini-2.5-flash-lite","baton_responses_ingress")
json.dump(out,open(os.path.join(EV,"cross_protocol_results.json"),"w"),indent=1)
for k,v in out.items(): print(k, v.get("status"), json.dumps(v.get("body") or v.get("error"))[:500])
print(json.dumps(budget.summary(),indent=1))
