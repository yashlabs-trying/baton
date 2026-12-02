import json, os, time, sys, requests
sys.path.insert(0, os.path.dirname(__file__))
from budget import Budget

ROOT=os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
EV=os.path.join(ROOT,"reports","live-qualification-round1","evidence")
CAT=json.load(open(os.path.join(EV,"model_catalog_raw.json"),encoding="utf-8"))["raw"]["data"]
BYID={m["id"]:m for m in CAT}
BUDGET=Budget(os.path.join(EV,"spending_ledger.jsonl"),60.0,10.0)
ENDPOINTS={
 "direct": ("https://api.aicredits.in/v1/chat/completions", os.environ.get("AICREDITS_API_KEY",""), None),
 "baton": ("http://127.0.0.1:8120/v1/chat/completions", "sk-live-baton-local", None),
 "litellm": ("http://127.0.0.1:4001/v1/chat/completions", "sk-live-litellm-local", None),
}
CLIENT_MODEL={"direct": {"mistral":"mistralai/mistral-small-24b-instruct-2501","gemini":"google/gemini-2.5-flash-lite","deepseek":"deepseek/deepseek-v3.2","haiku":"anthropic/claude-haiku-5.5","luna":"openai/gpt-6-luna","sonnet":"anthropic/claude-sonnet-5.5"},
 "baton": {"mistral":"aic/mistral-small","gemini":"aic/gemini-flash-lite","deepseek":"aic/deepseek-v3.2","haiku":"aic/claude-haiku","luna":"aic/gpt-luna","sonnet":"aic/claude-sonnet"},
 "litellm": {"mistral":"aic/mistral-small","gemini":"aic/gemini-flash-lite","deepseek":"aic/deepseek-v3.2","haiku":"aic/claude-haiku","luna":"aic/gpt-luna","sonnet":"aic/claude-sonnet"}}

def upstream(family):
 return {"mistral":"mistralai/mistral-small-24b-instruct-2501","gemini":"google/gemini-2.5-flash-lite","deepseek":"deepseek/deepseek-v3.2","haiku":"anthropic/claude-haiku-5.5","luna":"openai/gpt-6-luna","sonnet":"anthropic/claude-sonnet-5.5"}[family]

def est_tokens(body):
 return len(json.dumps(body))//3+80

def call(arm, family, messages, max_tokens=64, tools=None, tool_choice=None, stream=False, tag="", extra=None):
 url,key,_=ENDPOINTS[arm]
 up=upstream(family)
 price=BYID[up]
 body={"model":CLIENT_MODEL[arm][family],"messages":messages,"max_tokens":max_tokens,"temperature":0}
 if tools is not None: body["tools"]=tools
 if tool_choice is not None: body["tool_choice"]=tool_choice
 if stream: body["stream"]=True; body["stream_options"]={"include_usage":True}
 if extra: body.update(extra)
 rec=BUDGET.reserve(up,est_tokens(body),max_tokens,price["input_cost_per_token_inr"],price["output_cost_per_token_inr"],tag=f"{tag}:{arm}")
 t0=time.time()
 try:
  r=requests.post(url,headers={"Authorization":"Bearer "+key,"Content-Type":"application/json"},json=body,timeout=120,stream=stream)
  elapsed=time.time()-t0
  if stream and r.status_code>=300:
   return {"status":r.status_code,"error_body":r.text[:1000],"arm":arm,"family":family,"tag":tag}
  if stream:
   content=[]; tool_calls={}; usage=None; events=0; raw_lines=[]
   for line in r.iter_lines(decode_unicode=True):
    if not line: continue
    raw_lines.append(line)
    if line.startswith("data: "):
     data=line[6:]
     if data.strip()=="[DONE]": break
     try: ch=json.loads(data)
     except Exception: continue
     events+=1
     if ch.get("usage"): usage=ch["usage"]
     for c in ch.get("choices") or []:
      d=c.get("delta") or {}
      if d.get("content"): content.append(d["content"])
      for tc in d.get("tool_calls") or []:
       idx=tc.get("index",0); slot=tool_calls.setdefault(idx,{"id":tc.get("id"),"name":"","arguments":""})
       if tc.get("id"): slot["id"]=tc["id"]
       fn=tc.get("function") or {}
       if fn.get("name"): slot["name"]=fn["name"]
       if fn.get("arguments"): slot["arguments"]+=fn["arguments"]
   result={"status":r.status_code,"content":"".join(content),"tool_calls":list(tool_calls.values()),"usage":usage,"events":events}
  else:
   d=r.json(); usage=d.get("usage") or {}
   choice=(d.get("choices") or [{}])[0]; msg=choice.get("message") or {}
   result={"status":r.status_code,"content":msg.get("content"),"tool_calls":msg.get("tool_calls") or [],"finish":choice.get("finish_reason"),"usage":usage,"model_returned":d.get("model"),"error_body":None if r.status_code<300 else d}
  cost=None
  if isinstance(result.get("usage"),dict):
   cost=result["usage"].get("cost")
  if cost is not None: BUDGET.reconcile(rec,result["usage"].get("prompt_tokens",0),result["usage"].get("completion_tokens",0),actual_inr=cost)
  else: BUDGET.reconcile(rec,result["usage"].get("prompt_tokens",0),result["usage"].get("completion_tokens",0))
  result["arm"]=arm; result["family"]=family; result["tag"]=tag; result["elapsed_s"]=elapsed; result["http_elapsed_s"]=elapsed
  rec2={"id":rec["id"],"arm":arm,"family":family,"tag":tag,"ts":t0,"status":r.status_code,"elapsed_s":elapsed,"usage":result.get("usage"),"client_model":body["model"],"upstream_model":up}
  with open(os.path.join(EV,"request_attempts.jsonl"),"a",encoding="utf-8") as f: f.write(json.dumps(rec2)+"\n")
  return result
 except Exception as e:
  BUDGET.release(rec,"exception")
  return {"arm":arm,"family":family,"tag":tag,"error":type(e).__name__+": "+str(e)[:300]}

