import json, sys, re, collections
base=sys.argv[1]
def recs(f): return [json.loads(l) for l in open(f"{base}/{f}")]
def strip_ap_text(o):
    if isinstance(o,dict): return {k:strip_ap_text(v) for k,v in o.items() if not (k=="additionalProperties" and v is False)}
    if isinstance(o,list): return [strip_ap_text(x) for x in o]
    return o
def first(rs):
    d={}
    for r in rs:
        q=json.loads(r["request_text"])
        if len(q["messages"])==2:
            t=[m for m in q["messages"] if m["role"]=="user"][0]["content"]
            d.setdefault(t,(q,r))
    return d
D=first(recs("direct.jsonl")); L=first(recs("litellm.jsonl"))
same_order=0
for t in D:
    a=json.dumps(strip_ap_text(D[t][0]),separators=(",",":"))   # preserves insertion order
    b=json.dumps(L[t][0],separators=(",",":"))
    same_order+= a==b
print("first-turn: direct-with-AP-stripped == litellm (order-preserving, compact):",same_order,"/",len(D))
# whitespace / byte differences
t=next(iter(D)); print("bytes direct",D[t][1]["request_bytes"],"litellm",L[t][1]["request_bytes"])
print("litellm raw request head:",L[t][1]["request_text"][:160])
def classify(resp_text):
    r=json.loads(resp_text); m=r["choices"][0]["message"]
    out=[]
    for tc in (m.get("tool_calls") or []):
        args=tc["function"]["arguments"]
        a=json.loads(args)
        for v in a.values():
            if isinstance(v,str):
                if "\n" in v: out.append("real_nl")
                if "\\n" in v: out.append("literal_bs_n")
    return out, r["usage"]["prompt_tokens"]
for name,d in [("direct",D),("litellm",L)]:
    c=collections.Counter(); pt=[]
    for t,(q,r) in d.items():
        cls,p=classify(r["response_text"]); pt.append(p)
        c[tuple(sorted(set(cls))) or ("no_multiline_string",)]+=1
    print(name,"first-turn arg classes:",dict(c),"prompt_tokens range",min(pt),max(pt))
# all turns: any literal \\n in litellm write_file content at all?
for name,f in [("direct","direct.jsonl"),("litellm","litellm.jsonl"),("p8n","p8n.jsonl")]:
    c=collections.Counter()
    for r in recs(f):
        try: cls,_=classify(r["response_text"])
        except Exception as e: c["unparsed"]+=1; continue
        for x in set(cls): c[x]+=1
    print(name,"all-turn responses w/ class:",dict(c), "n=",len(recs(f)))
