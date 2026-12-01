import json,os,sys,time,requests
sys.path.insert(0,os.path.dirname(__file__)+"/../live_round1")
from budget import Budget
ROOT="/mnt/c/Users/yashs/baton-qual3"; EV=ROOT+"/reports/live-qualification-round2/evidence"
cat=json.load(open(ROOT+"/reports/live-qualification-round1/evidence/model_catalog_raw.json",encoding="utf-8"))["raw"]["data"]; by={m["id"]:m for m in cat}
B=Budget(EV+"/spending_ledger.jsonl",12.0,3.0)
KEY=os.environ["AICREDITS_API_KEY"]; AIC="https://api.aicredits.in"
def reserve(model,maxout,body):
 p=by[model]; return B.reserve(model,len(json.dumps(body))//3+80,maxout,p["input_cost_per_token_inr"],p["output_cost_per_token_inr"],tag="r2")
def reconcile(rec,u):
 if not u: B.reconcile(rec,0,0); return
 cost=u.get("cost")
 if cost is not None: B.reconcile(rec,u.get("prompt_tokens",u.get("input_tokens",0)),u.get("completion_tokens",u.get("output_tokens",0)),actual_inr=cost)
 else: B.reconcile(rec,u.get("prompt_tokens",u.get("input_tokens",0)),u.get("completion_tokens",u.get("output_tokens",0)))
def direct_anthropic(model,messages,tools=None,max_tokens=96,stream=False,tool_choice="auto"):
 body={"model":model,"messages":messages,"max_tokens":max_tokens,"temperature":0}
 if tools:
  body["tools"]=[{"name":t["function"]["name"],"description":t["function"].get("description",""),"input_schema":t["function"].get("parameters",{})} for t in tools]
  body["tool_choice"]={"type":tool_choice}
 if stream: body["stream"]=True
 rec=reserve(model,max_tokens,body); t=time.time()
 r=requests.post(AIC+"/v1/messages",headers={"Authorization":"Bearer "+KEY,"anthropic-version":"2023-06-01","Content-Type":"application/json"},json=body,timeout=120,stream=stream)
 if stream:
  text=[]; tools_out={}; usage=None; events=0
  for line in r.iter_lines(decode_unicode=True):
   if not line or not line.startswith("data: "): continue
   try: d=json.loads(line[6:])
   except Exception: continue
   events+=1
   if d.get("type")=="content_block_delta":
    de=d.get("delta") or {}
    if de.get("text"): text.append(de["text"])
    if de.get("partial_json"):
     idx=d.get("index",0); s=tools_out.setdefault(idx,{"id":None,"name":None,"arguments":""}); s["arguments"]+=de["partial_json"]
   if d.get("type")=="content_block_start":
    b=d.get("content_block") or {}
    if b.get("type")=="tool_use":
     idx=d.get("index",0); tools_out[idx]={"id":b.get("id"),"name":b.get("name"),"arguments":""}
   if d.get("type")=="message_delta":
    usage=d.get("usage") or usage
   if d.get("type")=="message_start": usage=(d.get("message") or {}).get("usage") or usage
  out={"status":r.status_code,"content":"".join(text),"tool_calls":list(tools_out.values()),"usage":usage,"events":events}
 else:
  d=r.json() if r.status_code<300 else {}; usage=d.get("usage") or {}
  content=""; tcs=[]
  for b in d.get("content") or []:
   if b.get("type")=="text": content+=b.get("text","")
   if b.get("type")=="tool_use": tcs.append({"id":b.get("id"),"name":b.get("name"),"arguments":json.dumps(b.get("input") or {})})
  out={"status":r.status_code,"content":content,"tool_calls":tcs,"usage":usage,"finish":d.get("stop_reason"),"error_body":None if r.status_code<300 else d}
 reconcile(rec,out.get("usage") or {}); out["elapsed_s"]=time.time()-t; out["arm"]="direct_anthropic"; return out
def direct_gemini(model,messages,tools=None,max_tokens=96,stream=False,tool_choice="auto"):
 # convert OpenAI-ish messages to Gemini
 contents=[]
 for m in messages:
  role="model" if m["role"]=="assistant" else "user"
  text=m.get("content") or ""
  contents.append({"role":role,"parts":[{"text":text}]})
 body={"contents":contents,"generationConfig":{"maxOutputTokens":max_tokens,"temperature":0}}
 if tools:
  body["tools"]=[{"function_declarations":[{"name":t["function"]["name"],"description":t["function"].get("description",""),"parameters":t["function"].get("parameters",{})} for t in tools]}]
  body["toolConfig"]={"functionCallingConfig":{"mode":"ANY" if tool_choice=="required" else "AUTO"}}
 rec=reserve(model,max_tokens,body); t=time.time()
 path=f"/v1beta/models/{model}:streamGenerateContent" if stream else f"/v1beta/models/{model}:generateContent"
 q="?alt=sse" if stream else ""
 r=requests.post(AIC+path+q,headers={"Authorization":"Bearer "+KEY,"Content-Type":"application/json"},json=body,timeout=120,stream=stream)
 if stream:
  text=[]; tcs=[]; usage=None; events=0
  for line in r.iter_lines(decode_unicode=True):
   if not line or not line.startswith("data: "): continue
   try: d=json.loads(line[6:])
   except Exception: continue
   events+=1
   usage=d.get("usageMetadata") or usage
   for c in d.get("candidates") or []:
    for p in (c.get("content") or {}).get("parts") or []:
     if p.get("text"): text.append(p["text"])
     if p.get("functionCall"): tcs.append({"name":p["functionCall"].get("name"),"arguments":json.dumps(p["functionCall"].get("args") or {})})
  out={"status":r.status_code,"content":"".join(text),"tool_calls":tcs,"usage":usage,"events":events}
 else:
  d=r.json() if r.status_code<300 else {}; usage=d.get("usageMetadata") or {}; text=""; tcs=[]; finish=None
  for c in d.get("candidates") or []:
   finish=c.get("finishReason")
   for p in (c.get("content") or {}).get("parts") or []:
    if p.get("text"): text+=p["text"]
    if p.get("functionCall"): tcs.append({"name":p["functionCall"].get("name"),"arguments":json.dumps(p["functionCall"].get("args") or {})})
  out={"status":r.status_code,"content":text,"tool_calls":tcs,"usage":usage,"finish":finish,"error_body":None if r.status_code<300 else d}
 reconcile(rec,out.get("usage") or {}); out["elapsed_s"]=time.time()-t; out["arm"]="direct_gemini"; return out
def baton(model_route,messages,max_tokens=96,tools=None,stream=False,tool_choice="auto"):
 body={"model":model_route,"messages":messages,"max_tokens":max_tokens,"temperature":0}
 if tools: body["tools"]=tools; body["tool_choice"]=tool_choice
 if stream: body["stream"]=True; body["stream_options"]={"include_usage":True}
 # price by route
 up="anthropic/claude-haiku-5.5" if "anthropic" in model_route else "google/gemini-2.5-flash-lite"
 rec=reserve(up,max_tokens,body); t=time.time()
 r=requests.post("http://127.0.0.1:8122/v1/chat/completions",headers={"Authorization":"Bearer sk-live-baton-local","Content-Type":"application/json"},json=body,timeout=120,stream=stream)
 if stream:
  text=[]; tcs={}; usage=None; events=0
  for line in r.iter_lines(decode_unicode=True):
   if not line or not line.startswith("data: "): continue
   data=line[6:]
   if data.strip()=="[DONE]": break
   try: d=json.loads(data)
   except Exception: continue
   events+=1; usage=d.get("usage") or usage
   for c in d.get("choices") or []:
    de=c.get("delta") or {}
    if de.get("content"): text.append(de["content"])
    for tc in de.get("tool_calls") or []:
     idx=tc.get("index",0); s=tcs.setdefault(idx,{"id":tc.get("id"),"name":"","arguments":""})
     if tc.get("id"): s["id"]=tc["id"]
     fn=tc.get("function") or {}
     if fn.get("name"): s["name"]=fn["name"]
     if fn.get("arguments"): s["arguments"]+=fn["arguments"]
  out={"status":r.status_code,"content":"".join(text),"tool_calls":list(tcs.values()),"usage":usage,"events":events}
 else:
  d=r.json() if r.status_code<300 else {}; usage=d.get("usage") or {}; ch=(d.get("choices") or [{}])[0]; msg=ch.get("message") or {}
  out={"status":r.status_code,"content":msg.get("content"),"tool_calls":msg.get("tool_calls") or [],"usage":usage,"finish":ch.get("finish_reason"),"error_body":None if r.status_code<300 else d}
 reconcile(rec,out.get("usage") or {}); out["elapsed_s"]=time.time()-t; out["arm"]="baton"; return out

