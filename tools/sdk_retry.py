import os,json,time
open("/tmp/p9_bad_count","w").close()
from openai import OpenAI
c=OpenAI(base_url="http://127.0.0.1:8123/v1",api_key="sk-p9-baton",max_retries=2,timeout=20)
tools=[{"type":"function","function":{"name":"get_weather","parameters":{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}}},{"type":"function","function":{"name":"get_time","parameters":{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}}}]
try:
 r=c.chat.completions.create(model="p9/bad",messages=[{"role":"user","content":"call both"}],tools=tools,tool_choice="auto")
 print("success",r)
except Exception as e:
 print("error",type(e).__name__,str(e)[:400])
print("mock_hits",len(open("/tmp/p9_bad_count").read().splitlines()))
