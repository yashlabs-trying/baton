#!/usr/bin/env python3
import os,time
from openai import OpenAI
TOOLS=[{"type":"function","function":{"name":"lookup_record","description":"Lookup","parameters":{"type":"object","properties":{"key":{"type":"string"}},"required":["key"],"additionalProperties":False}}}]
key=open(os.path.expanduser("~/.aicredits136")).read().strip()
for model in ["google/gemini-3.1-flash-lite","mistralai/ministral-3b-2512","qwen/qwen3.5-9b"]:
  for name,url,token in [("direct","https://api.aicredits.in/v1",key),("litellm","http://127.0.0.1:18005/v1","local"),("baton","http://127.0.0.1:18004/v1","local")]:
    c=OpenAI(base_url=url,api_key=token,max_retries=0,timeout=120)
    t=time.time()
    try:
      r=c.chat.completions.create(model=model,messages=[{"role":"user","content":"Call lookup_record with key K00. Then stop."}],tools=TOOLS,tool_choice="auto",temperature=0,max_tokens=80)
      m=r.choices[0].message
      print(model,name,"OK",round((time.time()-t)*1000),m.tool_calls[0].function.model_dump() if m.tool_calls else (m.content or "")[:80])
    except Exception as e:
      print(model,name,"ERR",type(e).__name__,str(e)[:250])
