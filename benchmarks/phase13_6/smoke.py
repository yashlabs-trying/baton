#!/usr/bin/env python3
import json, time
from openai import OpenAI
TOOLS=[{"type":"function","function":{"name":"lookup_record","description":"Lookup","parameters":{"type":"object","properties":{"key":{"type":"string"}},"required":["key"],"additionalProperties":False}}}]
for name,url,model in [("direct","http://127.0.0.1:18000/v1","qwen2.5-7b-instruct-awq"),("litellm","http://127.0.0.1:18001/v1","qwen-local"),("baton","http://127.0.0.1:18002/v1","qwen2.5-7b-instruct-awq"),("baton_off","http://127.0.0.1:18003/v1","qwen2.5-7b-instruct-awq")]:
    c=OpenAI(base_url=url,api_key="local",max_retries=0,timeout=120)
    t=time.time()
    try:
        r=c.chat.completions.create(model=model,messages=[{"role":"user","content":"Call lookup_record with key K00. Then stop."}],tools=TOOLS,tool_choice="auto",temperature=0,max_tokens=128,seed=136)
        msg=r.choices[0].message
        print(name,"OK",round((time.time()-t)*1000),"ms",r.usage.model_dump() if r.usage else None,msg.tool_calls[0].function.model_dump() if msg.tool_calls else msg.content)
    except Exception as e:
        print(name,"ERR",type(e).__name__,str(e)[:400])
