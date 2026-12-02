import hashlib,json
from pathlib import Path
from jinja2 import Environment
root=Path("/mnt/c/Users/yashs/baton-qual3")
tmpl=(root/"profiles/models/qwen2.5-0.5b-instruct/chat_template.jinja").read_text(encoding="utf-8")
env=Environment(trim_blocks=True,lstrip_blocks=True); t=env.from_string(tmpl)
tools=[{"type":"function","function":{"name":"write_file","description":"write","parameters":{"type":"object","properties":{"path":{"type":"string"},"content":{"type":"string"}},"required":["path","content"]}}}]
args_obj={"path":"a.py","content":"def f():\\n    return 1"}
args_enc=json.dumps(args_obj,separators=(",",":"))
cases={
 "object_args":[{"role":"user","content":"write it"},{"role":"assistant","content":None,"tool_calls":[{"id":"call_1","type":"function","function":{"name":"write_file","arguments":args_obj}}]},{"role":"tool","tool_call_id":"call_1","content":"OK"}],
 "encoded_args":[{"role":"user","content":"write it"},{"role":"assistant","content":None,"tool_calls":[{"id":"call_1","type":"function","function":{"name":"write_file","arguments":args_enc}}]},{"role":"tool","tool_call_id":"call_1","content":"OK"}],
 "null_content":[{"role":"user","content":"write it"},{"role":"assistant","content":None,"tool_calls":[{"id":"call_1","type":"function","function":{"name":"write_file","arguments":args_obj}}]},{"role":"tool","tool_call_id":"call_1","content":"OK"}],
}
missing=json.loads(json.dumps(cases["null_content"])); missing[1].pop("content"); cases["missing_content"]=missing
out={}
for name,msgs in cases.items():
 p=t.render(messages=msgs,tools=tools,add_generation_prompt=True)
 out[name]={"sha256":hashlib.sha256(p.encode()).hexdigest(),"length":len(p),"prompt":p}
json.dump(out,open(root/"reports/qualification3/evidence/analysis/prompt_equivalence_matrix.json","w"),indent=1)
for k,v in out.items(): print(k,v["sha256"],v["length"])
print("object==encoded",out["object_args"]["sha256"]==out["encoded_args"]["sha256"])
print("null==missing",out["null_content"]["sha256"]==out["missing_content"]["sha256"])

