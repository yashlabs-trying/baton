import json,os,sys
sys.path.insert(0,os.path.dirname(__file__))
import agent_campaign as ac
from live_client import BUDGET
res=[]
for task in [t for t in ac.TASKS if t["id"] in ("T02_copy","T07_list")]:
 for arm in ["direct","baton","litellm"]:
  r=ac.run_task(arm,"gemini",task); res.append(r); print(r)
json.dump(res,open("reports/live-qualification-round1/evidence/agent_task_results_corrected.jsonl","w"),indent=1)
print(BUDGET.summary())
