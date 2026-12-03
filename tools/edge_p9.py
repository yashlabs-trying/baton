import json,requests
union=[{"type":"function","function":{"name":"ABLY_PUBLISH_PUSH_NOTIFICATION","parameters":{"type":"object","properties":{"push":{"type":"object","additionalProperties":{"anyOf":[{"type":"string"},{"type":"integer"}]}}},"required":["push"]}}}]
body={"model":"p9/gemini","messages":[{"role":"user","content":"Use the tool."}],"tools":union,"tool_choice":"auto","max_tokens":64}
for name,extra in [("union",{}),("extension_allowed",{"foo":"bar"}),("extension_denied",{"bar":"baz"})]:
 b=dict(body); b.update(extra)
 if name!="union": b["model"]="p9/openai"; b["tools"]=[]
 r=requests.post("http://127.0.0.1:8123/v1/chat/completions",headers={"Authorization":"Bearer sk-p9-baton","Content-Type":"application/json"},json=b,timeout=60)
 print(name,r.status_code,r.text[:600])
