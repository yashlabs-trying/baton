#!/usr/bin/env python3
import json, time, uuid
from pathlib import Path
from openai import OpenAI
OUT=Path(__file__).resolve().parents[2]/"reports/phase13.6-real-validation/evidence/cache_observations.jsonl"
TOOL={"type":"function","function":{"name":"write_file","description":"Write a file.","parameters":{"type":"object","properties":{"path":{"type":"string"},"content":{"type":"string"}},"required":["path","content"],"additionalProperties":False}}}
arms=[("direct","http://127.0.0.1:18000/v1","qwen2.5-7b-instruct-awq"),("litellm","http://127.0.0.1:18001/v1","qwen-local"),("baton","http://127.0.0.1:18002/v1","qwen2.5-7b-instruct-awq")]
rows=[]
for name,url,model in arms:
    nonce="CACHE-%s-%s" % (name, uuid.uuid4().hex)
    filler=("The quick brown fox jumps over the lazy dog. This is stable prefix content for cache measurement. ") * 140
    prompt=nonce+"\n"+filler+"\nReply with exactly OK."
    c=OpenAI(base_url=url,api_key="local",max_retries=0,timeout=120)
    for i in range(2):
        t=time.time()
        try:
            r=c.chat.completions.create(model=model,messages=[{"role":"user","content":prompt}],temperature=0,max_tokens=8,seed=136)
            u=r.usage
            det=getattr(u,"prompt_tokens_details",None)
            rows.append({"arm":name,"request":i+1,"prompt_tokens":u.prompt_tokens,"cached_tokens":(getattr(det,"cached_tokens",0) or 0) if det else 0,"completion_tokens":u.completion_tokens,"latency_ms":round((time.time()-t)*1000,2),"text":r.choices[0].message.content,"prefix_sha256":__import__("hashlib").sha256(prompt.encode()).hexdigest()})
        except Exception as e:
            rows.append({"arm":name,"request":i+1,"error":type(e).__name__+": "+str(e)[:300]})
OUT.parent.mkdir(parents=True,exist_ok=True)
OUT.write_text("\n".join(json.dumps(r,sort_keys=True) for r in rows)+"\n")
print(json.dumps(rows,indent=1))
