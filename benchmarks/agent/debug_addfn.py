import json, os, shutil, sys, urllib.request

TOOLS = json.load(open(sys.argv[1])) if len(sys.argv) > 1 and os.path.exists(sys.argv[1]) else [
    {"type":"function","function":{"name":"read_file","description":"Read a text file","parameters":{"type":"object","properties":{"path":{"type":"string"}},"required":["path"],"additionalProperties":False}}},
    {"type":"function","function":{"name":"write_file","description":"Create or overwrite a text file","parameters":{"type":"object","properties":{"path":{"type":"string"},"content":{"type":"string"}},"required":["path","content"],"additionalProperties":False}}},
]
SYSTEM = "You are a coding agent operating in a sandbox directory. Use read_file to inspect files and write_file to change them. When the task is complete, reply with a short final message and no tool calls."

def post(url, token, messages, model):
    headers={"Content-Type":"application/json"}
    if token: headers["Authorization"]="Bearer "+token
    b={"model":model,"messages":messages,"tools":TOOLS,"tool_choice":"auto","temperature":0.1,"max_tokens":300,"stream":False}
    if "8000" in url:
        b["return_prompt_text"]=True
    req=urllib.request.Request(url+"/chat/completions",data=json.dumps(b).encode(),headers=headers)
    with urllib.request.urlopen(req,timeout=120) as r:
        return json.loads(r.read())

def run(url, token, model, tag):
    d="/workspace/debug_"+tag
    shutil.rmtree(d,ignore_errors=True); os.makedirs(d)
    open(d+"/lib1.py","w").write("def base():\n    return 1\n")
    msgs=[{"role":"system","content":SYSTEM},{"role":"user","content":"Read lib1.py and add a function value1() that returns 16. Keep existing functions."}]
    print("=====",tag,"turn1")
    r=post(url,token,msgs,model)
    m=r["choices"][0]["message"]
    print(json.dumps(m)[:1200])
    print("finish",r["choices"][0]["finish_reason"],"usage",r.get("usage"))
    if m.get("tool_calls"):
        msgs.append({"role":"assistant","content":m.get("content"),"tool_calls":m["tool_calls"]})
        for c in m["tool_calls"]:
            name=c["function"]["name"]; args=json.loads(c["function"]["arguments"])
            content=open(d+"/"+args["path"]).read() if name=="read_file" else "wrote"
            msgs.append({"role":"tool","tool_call_id":c["id"],"content":content})
        print("prompt2 tail:\n", (r.get("prompt_text") or "")[-700:])
        print("=====",tag,"turn2")
        r2=post(url,token,msgs,model)
        m2=r2["choices"][0]["message"]
        print(json.dumps(m2)[:1200])
        print("finish",r2["choices"][0]["finish_reason"],"usage",r2.get("usage"))
        print("prompt2 comparesaved; native prompt len", len(r2.get("prompt_text") or ""))
        open("/workspace/"+tag+"_prompt2.txt","w").write(r2.get("prompt_text") or "")
    else:
        print("NO TOOL CALL; content=", (m.get("content") or "")[:500])

if __name__=="__main__":
    run("http://127.0.0.1:8000/v1","","qwen2.5-7b-instruct-awq","native")
    run("http://127.0.0.1:8091/v1","gputest","qwen2.5-7b-instruct-awq","raw")
