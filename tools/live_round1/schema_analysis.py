import json,os,hashlib
EV="reports/live-qualification-round1/evidence"
tools=[json.loads(l) for l in open(os.path.join(EV,"tool_schema_corpus.jsonl"),encoding="utf-8")]
def depth(x):
 if isinstance(x,dict): return 1+max([depth(v) for v in x.values()] or [0])
 if isinstance(x,list): return 1+max([depth(v) for v in x] or [0])
 return 0
def walk(x,stats):
 if isinstance(x,dict):
  for k,v in x.items():
   if k in ("$ref","oneOf","anyOf","allOf","not"): stats["unsupported_keywords"][k]=stats["unsupported_keywords"].get(k,0)+1
   if k=="additionalProperties": stats["additional_properties"]+=1
   if k=="nullable": stats["nullable"]+=1
   if k=="enum" and isinstance(v,list): stats["enum_total"]+=len(v)
   if k=="properties" and isinstance(v,dict): stats["properties"]+=len(v)
   if k=="required" and isinstance(v,list): stats["required"]+=len(v)
   if k=="description" and isinstance(v,str): stats["description_bytes"]+=len(v)
   walk(v,stats)
 elif isinstance(x,list):
  for v in x: walk(v,stats)
rows=[]; uniq=set(); uniq_schema=set()
for t in tools:
 p=t.get("input_parameters") or {}
 canon=json.dumps(p,sort_keys=True,separators=(",",":"))
 h=hashlib.sha256(canon.encode()).hexdigest()
 st={"properties":0,"required":0,"enum_total":0,"additional_properties":0,"nullable":0,"description_bytes":0,"unsupported_keywords":{}}
 walk(p,st)
 rows.append({"slug":t.get("slug"),"toolkit":t.get("toolkit") or (t.get("toolkit_slug")),"bytes":len(json.dumps(t)),"schema_bytes":len(canon),"schema_sha256":h,"depth":depth(p),**{k:v for k,v in st.items() if k!="unsupported_keywords"},"unsupported_keywords":st["unsupported_keywords"]})
 uniq.add(t.get("slug")); uniq_schema.add(h)
def pct(vals,p):
 vals=sorted(vals); return vals[min(len(vals)-1,int(len(vals)*p))] if vals else 0
summary={"tools":len(rows),"unique_slugs":len(uniq),"unique_schemas":len(uniq_schema),"schema_bytes_total":sum(r["schema_bytes"] for r in rows),"schema_bytes_p50":pct([r["schema_bytes"] for r in rows],.5),"schema_bytes_p95":pct([r["schema_bytes"] for r in rows],.95),"schema_bytes_max":max(r["schema_bytes"] for r in rows),"depth_p95":pct([r["depth"] for r in rows],.95),"properties_p95":pct([r["properties"] for r in rows],.95),"required_p95":pct([r["required"] for r in rows],.95),"with_refs":sum(1 for r in rows if r["unsupported_keywords"].get("$ref")),"with_union":sum(1 for r in rows if any(k in r["unsupported_keywords"] for k in ("oneOf","anyOf","allOf"))),"with_additionalProperties":sum(1 for r in rows if r["additional_properties"]),"with_nullable":sum(1 for r in rows if r["nullable"])}
json.dump({"summary":summary,"tools":rows},open(os.path.join(EV,"tool_schema_analysis.json"),"w"),indent=1)
print(json.dumps(summary,indent=1))
