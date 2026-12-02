import json,os,sys,shutil,time
sys.path.insert(0,os.path.dirname(__file__))
from live_client import call, BUDGET
ROOT=os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
EV=os.path.join(ROOT,"reports/live-qualification-round1","evidence")
WS=os.path.join(EV,"agent_workspaces")
TOOLS=[
 {"type":"function","function":{"name":"read_file","description":"Read a text file in the workspace","parameters":{"type":"object","properties":{"path":{"type":"string"}},"required":["path"],"additionalProperties":False}}},
 {"type":"function","function":{"name":"write_file","description":"Write a text file in the workspace","parameters":{"type":"object","properties":{"path":{"type":"string"},"content":{"type":"string"}},"required":["path","content"],"additionalProperties":False}}},
 {"type":"function","function":{"name":"list_files","description":"List workspace files","parameters":{"type":"object","properties":{},"additionalProperties":False}}},
 {"type":"function","function":{"name":"get_number","description":"Look up a number by key","parameters":{"type":"object","properties":{"key":{"type":"string"}},"required":["key"],"additionalProperties":False}}},
]
NUMBERS={"alpha":{"value":42,"meta":{"source":"fixture"}},"beta":{"value":7,"meta":{"source":"fixture"}}}
TASKS=[
 {"id":"T01_sum","files":{"numbers.txt":"12\n30\n"},"instruction":"Read numbers.txt, compute the sum of its integer lines, and write out.json containing exactly {\"sum\": <number>}." ,"verify":("json","out.json",{"sum":42})},
 {"id":"T02_copy","files":{"secret.txt":"baton-secret\n"},"instruction":"Read secret.txt and write its exact contents to copy.txt. Do not change the text.","verify":("text","copy.txt","baton-secret\n")},
 {"id":"T03_lookup","files":{"id.txt":"alpha"},"instruction":"Read id.txt to get a key, look up that key with get_number, and write out.json containing exactly {\"value\": <number>}.","verify":("json","out.json",{"value":42})},
 {"id":"T04_parallel","files":{"a.txt":"3","b.txt":"9"},"instruction":"Read a.txt and b.txt, add the two integers, and write sum.txt containing only the total.","verify":("text","sum.txt","12")},
 {"id":"T05_missing","files":{},"instruction":"Try to read missing.txt. If it does not exist, write status.txt containing exactly MISSING.","verify":("text","status.txt","MISSING")},
 {"id":"T06_count","files":{"lines.txt":"\n".join(str(i) for i in range(1,21))+"\n"},"instruction":"Read lines.txt, count its lines, and write count.json containing exactly {\"lines\": <number>}.","verify":("json","count.json",{"lines":20})},
 {"id":"T07_list","files":{"target.txt":"hello\n"},"instruction":"List the workspace files, then read target.txt and write copy.txt with its exact contents.","verify":("text","copy.txt","hello\n")},
 {"id":"T08_plain","files":{},"instruction":"Do not call tools. Reply with exactly FINISHED.","verify":("answer","FINISHED",None)},
 {"id":"T09_nested","files":{"key.txt":"beta"},"instruction":"Read key.txt, look up that key with get_number, and write value.json containing exactly {\"value\": <number>}.","verify":("json","value.json",{"value":7})},
 {"id":"T10_total","files":{"a.txt":"4","b.txt":"6"},"instruction":"Read a.txt and b.txt, compute their sum, and write total.txt containing only the total.","verify":("text","total.txt","10")},
]
def safe(root,p):
 q=os.path.normpath(os.path.join(root,p))
 if not q.startswith(root+os.sep) and q!=root: raise ValueError("path escape")
 return q
def exec_tool(root,name,args):
 try:
  if name=="read_file":
   p=safe(root,args["path"]); return open(p,encoding="utf-8").read()
  if name=="write_file":
   p=safe(root,args["path"]); os.makedirs(os.path.dirname(p),exist_ok=True) if os.path.dirname(p) else None;
   with open(p,"w",encoding="utf-8",newline="") as fh: fh.write(args.get("content",""))
   return "OK"
  if name=="list_files":
   return "\n".join(sorted(os.path.relpath(os.path.join(dp,f),root) for dp,_,fs in os.walk(root) for f in fs))
  if name=="get_number":
   v=NUMBERS.get(args.get("key")); return json.dumps(v) if v is not None else "ERROR: key not found"
  return "ERROR: unknown tool"
 except Exception as e: return "ERROR: "+type(e).__name__+": "+str(e)
def verify(root,spec,answer):
 kind,path,expected=spec
 if kind=="answer": return answer is not None and answer.strip()==path
 p=safe(root,path)
 if not os.path.exists(p): return False
 txt=open(p,encoding="utf-8").read()
 if kind=="json":
  try: return json.loads(txt)==expected
  except Exception: return False
 return txt==expected
def run_task(arm,fam,task,max_turns=4):
 d=os.path.join(WS,arm,task["id"]); shutil.rmtree(d,ignore_errors=True); os.makedirs(d,exist_ok=True)
 for n,c in task["files"].items(): open(os.path.join(d,n),"w",encoding="utf-8").write(c)
 msgs=[{"role":"system","content":"You are a precise coding agent. Use tools. Write only requested files."},{"role":"user","content":task["instruction"]}]
 calls=0; tool_calls=0; tokens=0; cost=0.0; errors=[]; final=""
 for turn in range(max_turns):
  r=call(arm,fam,msgs,max_tokens=160,tools=TOOLS,tool_choice="auto",tag="agent:"+task["id"])
  calls+=1
  if r.get("usage"):
   tokens+=r["usage"].get("total_tokens",0) or 0; cost+=r["usage"].get("cost",0) or 0
  if r.get("status")!=200:
   errors.append(json.dumps(r.get("error_body"))[:400]); break
  tcs=r.get("tool_calls") or []
  final=r.get("content") or ""
  if not tcs: break
  amsg={"role":"assistant","content":final or None,"tool_calls":[]}
  for tc in tcs:
   fn=tc.get("function") or {}; tid=tc.get("id") or ("call_%d_%d"%(turn,tool_calls)); tool_calls+=1
   amsg["tool_calls"].append({"id":tid,"type":"function","function":{"name":fn.get("name",""),"arguments":fn.get("arguments","{}")}})
   try: args=json.loads(fn.get("arguments") or "{}")
   except Exception: args={}
   res=exec_tool(d,fn.get("name",""),args)
   msgs.append({"role":"tool","tool_call_id":tid,"content":res})
  msgs.insert(len(msgs)-len(tcs),amsg)
 ok=verify(d,task["verify"],final)
 return {"arm":arm,"family":fam,"task":task["id"],"success":ok,"turns":calls,"tool_calls":tool_calls,"tokens":tokens,"cost_inr":cost,"errors":errors,"final":final[:200]}
if __name__ == "__main__":
 results=[]
 for fam in ["gemini","haiku"]:
  for task in TASKS:
   for arm in ["direct","baton","litellm"]:
    r=run_task(arm,fam,task); results.append(r); print(arm,fam,task["id"],r["success"],r["turns"],r["tool_calls"],r["errors"])
 with open(os.path.join(EV,"agent_task_results.jsonl"),"w",encoding="utf-8") as f:
  for r in results: f.write(json.dumps(r)+"\n")
 print(json.dumps(BUDGET.summary(),indent=1))


