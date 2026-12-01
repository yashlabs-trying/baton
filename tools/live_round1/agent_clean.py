import json,os,sys,time
sys.path.insert(0,os.path.dirname(__file__))
import agent_campaign as ac
from live_client import BUDGET
orig=ac.call
def throttled(*a,**k):
 time.sleep(1.05)
 return orig(*a,**k)
ac.call=throttled
res=[]
for fam in ["gemini","haiku"]:
 for task in ac.TASKS:
  for arm in ["direct","baton","litellm"]:
   r=ac.run_task(arm,fam,task); res.append(r); print(arm,fam,task["id"],r["success"],r["turns"],r["tool_calls"],r["errors"])
with open("reports/live-qualification-round1/evidence/agent_task_results_clean.jsonl","w",encoding="utf-8") as f:
 for r in res: f.write(json.dumps(r)+"\n")
print(json.dumps(BUDGET.summary(),indent=1))
