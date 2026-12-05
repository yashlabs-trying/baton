import json,time,requests,statistics,os
from concurrent.futures import ThreadPoolExecutor
arms=[("direct","http://127.0.0.1:19000/v1/chat/completions","mock"),("baton","http://127.0.0.1:18007/v1/chat/completions","qwen2.5-7b-instruct-awq"),("litellm","http://127.0.0.1:18008/v1/chat/completions","mock")]
sizes=[("1KiB",1024),("100KiB",100*1024),("1MiB",1024*1024)]
rows=[]
for name,url,model in arms:
  for label,size in sizes:
    body={"model":model,"messages":[{"role":"user","content":"x"*size}],"temperature":0,"max_tokens":8}
    sess=requests.Session(); lat=[]
    for _ in range(50):
      t=time.time(); r=sess.post(url,json=body,headers={"Authorization":"Bearer local"},timeout=30); r.raise_for_status(); lat.append((time.time()-t)*1000)
    def one():
      t=time.time(); r=requests.post(url,json=body,headers={"Authorization":"Bearer local"},timeout=30); r.raise_for_status(); return (time.time()-t)*1000
    t0=time.time()
    with ThreadPoolExecutor(max_workers=64) as ex: clat=list(ex.map(lambda _:one(),range(400)))
    wall=time.time()-t0
    rows.append({"arm":name,"size":label,"seq_p50_ms":round(statistics.median(lat),2),"seq_p95_ms":round(sorted(lat)[int(.95*len(lat))-1],2),"concurrency":64,"requests":400,"rps":round(400/wall,1),"conc_p50_ms":round(statistics.median(clat),2),"conc_p95_ms":round(sorted(clat)[int(.95*len(clat))-1],2)})
open("/mnt/c/Users/yashs/baton-qual8-real-agent-validation/reports/phase13.6-real-validation/evidence/performance_samples.jsonl","w").write("\n".join(json.dumps(r) for r in rows)+"\n")
print(json.dumps(rows,indent=1))
