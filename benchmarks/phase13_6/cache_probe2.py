import json,time,re,uuid,urllib.request
from openai import OpenAI
def metrics():
    t=urllib.request.urlopen("http://127.0.0.1:18000/metrics",timeout=10).read().decode()
    q=int(re.search(r'vllm:prefix_cache_queries_total\{[^}]*\}\s+(\d+)',t).group(1))
    h=int(re.search(r'vllm:prefix_cache_hits_total\{[^}]*\}\s+(\d+)',t).group(1))
    return q,h
rows=[]
for name,url,model in [("direct","http://127.0.0.1:18000/v1","qwen2.5-7b-instruct-awq"),("litellm","http://127.0.0.1:18001/v1","qwen-local"),("baton","http://127.0.0.1:18002/v1","qwen2.5-7b-instruct-awq")]:
    filler=("Stable prefix sentinel for cache qualification. " * 160)
    prompt="CACHE2-%s-%s\n%s\nReply OK."%(name,uuid.uuid4().hex,filler)
    c=OpenAI(base_url=url,api_key="local",max_retries=0,timeout=120)
    q0,h0=metrics(); t=time.time()
    r1=c.chat.completions.create(model=model,messages=[{"role":"user","content":prompt}],temperature=0,max_tokens=4,seed=136)
    l1=round((time.time()-t)*1000,2); q1,h1=metrics(); t=time.time()
    r2=c.chat.completions.create(model=model,messages=[{"role":"user","content":prompt}],temperature=0,max_tokens=4,seed=136)
    l2=round((time.time()-t)*1000,2); q2,h2=metrics()
    rows.append({"arm":name,"prefix_tokens":r1.usage.prompt_tokens,"cold_ms":l1,"warm_ms":l2,"queries_delta_cold":q1-q0,"hits_delta_cold":h1-h0,"queries_delta_warm":q2-q1,"hits_delta_warm":h2-h1,"usage_cached_cold":getattr(getattr(r1.usage,"prompt_tokens_details",None),"cached_tokens",0) or 0,"usage_cached_warm":getattr(getattr(r2.usage,"prompt_tokens_details",None),"cached_tokens",0) or 0})
open("/mnt/c/Users/yashs/baton-qual8-real-agent-validation/reports/phase13.6-real-validation/evidence/cache_metrics_delta.json","w").write(json.dumps(rows,indent=1))
print(json.dumps(rows,indent=1))
