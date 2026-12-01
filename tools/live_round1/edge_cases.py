import json,os,sys,time,requests
sys.path.insert(0,os.path.dirname(__file__))
from live_client import call, BUDGET, ENDPOINTS, CLIENT_MODEL
out={}
# unknown top-level field
for arm in ["direct","litellm","baton"]:
 time.sleep(1.1)
 r=call(arm,"gemini",[{"role":"user","content":"Reply with OK."}],max_tokens=8,tag="unknown_field",extra={"foo":"bar"})
 out["unknown_"+arm]={"status":r.get("status"),"error":r.get("error_body"),"content":r.get("content")}
# Baton auth boundary (no/invalid token)
for name,key in [("noauth",None),("wrongkey","sk-wrong")]:
 url="http://127.0.0.1:8120/v1/chat/completions"; body={"model":"aic/gemini-flash-lite","messages":[{"role":"user","content":"OK"}],"max_tokens":8}
 h={"Content-Type":"application/json"}
 if key: h["Authorization"]="Bearer "+key
 try:
  r=requests.post(url,headers=h,json=body,timeout=20); out["baton_"+name]={"status":r.status_code,"body":r.text[:300]}
 except Exception as e: out["baton_"+name]={"error":str(e)[:200]}
# unimplemented model route
try:
 r=requests.post("http://127.0.0.1:8120/v1/chat/completions",headers={"Authorization":"Bearer sk-live-baton-local","Content-Type":"application/json"},json={"model":"does/not-exist","messages":[{"role":"user","content":"x"}]},timeout=20); out["baton_unknown_model"]={"status":r.status_code,"body":r.text[:300]}
except Exception as e: out["baton_unknown_model"]={"error":str(e)[:200]}
json.dump(out,open("reports/live-qualification-round1/evidence/security_results.json","w"),indent=1)
print(json.dumps(out,indent=1)); print(BUDGET.summary())
