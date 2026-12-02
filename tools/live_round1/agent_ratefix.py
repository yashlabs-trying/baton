import json,os,sys,time
sys.path.insert(0,os.path.dirname(__file__))
import agent_campaign as ac
from live_client import BUDGET
res=[]
for task in [t for t in ac.TASKS if t["id"] in ("T07_list","T08_plain")]:
 time.sleep(2)
 r=ac.run_task("baton","gemini",task); res.append(r); print(r)
with open("reports/live-qualification-round1/evidence/agent_task_results_ratefix.jsonl","w",encoding="utf-8") as f:
 for r in res: f.write(json.dumps(r)+"\n")
print(BUDGET.summary())
