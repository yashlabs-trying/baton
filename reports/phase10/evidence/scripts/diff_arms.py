import json, sys, collections, hashlib
base = sys.argv[1]
def load(name):
    out=[]
    for line in open(f"{base}/{name}"):
        r=json.loads(line)
        out.append(r)
    return out
def task_of(req):
    for m in req["messages"]:
        if m["role"]=="user": return m["content"][:60]
def strip_ap(o):
    if isinstance(o,dict):
        return {k:strip_ap(v) for k,v in o.items() if not (k=="additionalProperties" and v is False)}
    if isinstance(o,list): return [strip_ap(x) for x in o]
    return o
def diffpaths(a,b,p=""):
    out=[]
    if isinstance(a,dict) and isinstance(b,dict):
        for k in sorted(set(a)|set(b)):
            if k not in a: out.append(f"+{p}/{k}")
            elif k not in b: out.append(f"-{p}/{k}")
            else: out+=diffpaths(a[k],b[k],f"{p}/{k}")
    elif isinstance(a,list) and isinstance(b,list):
        if len(a)!=len(b): out.append(f"len {p} {len(a)}!={len(b)}")
        for i,(x,y) in enumerate(zip(a,b)): out+=diffpaths(x,y,f"{p}[{i}]")
    elif a!=b: out.append(f"~{p}")
    return out
arms={n:load(f) for n,f in [("direct","direct.jsonl"),("litellm","litellm.jsonl"),("c30n","c30n.jsonl"),("p8n","p8n.jsonl")]}
# first turn per task (first request whose messages len==2)
first={}
for n,rs in arms.items():
    d={}
    for r in rs:
        q=json.loads(r["request_text"])
        if len(q["messages"])==2: d.setdefault(task_of(q),q)
    first[n]=d
print({n:len(d) for n,d in first.items()})
agg=collections.Counter()
for n in ["litellm","c30n","p8n"]:
    for t,q in first["direct"].items():
        o=first[n].get(t)
        if o is None: agg[(n,"missing")]+=1; continue
        raw=diffpaths(q,o)
        stripped=diffpaths(strip_ap(q),strip_ap(o))
        for p in raw: agg[(n,"raw",p.split('/')[0][0]+ ('/'.join(p.split('/')[-1:])))]+=1
        for p in stripped: agg[(n,"after_strip",p)]+=1
for k,v in sorted(agg.items()): print(k,v)
# ap occurrences per first request
def find_ap(o,p=""):
    r=[]
    if isinstance(o,dict):
        for k,v in o.items():
            if k=="additionalProperties": r.append((p,v))
            r+=find_ap(v,p+"/"+k)
    elif isinstance(o,list):
        for i,x in enumerate(o): r+=find_ap(x,f"{p}[{i}]")
    return r
q=next(iter(first["direct"].values()))
print("direct AP locations:",find_ap(q))
q=next(iter(first["litellm"].values()))
print("litellm AP locations:",find_ap(q), "keys:",sorted(q.keys()))
print("direct keys:",sorted(next(iter(first["direct"].values())).keys()))
# strict anywhere?
allreq=[json.loads(r["request_text"]) for rs in arms.values() for r in rs]
print("any 'strict' key:", any('"strict"' in json.dumps(x) for x in allreq))
print("tool_choice values:", collections.Counter(x.get("tool_choice") for x in allreq))
print("byte-identical direct vs c30n vs p8n first turns:", sum(json.dumps(first['direct'][t],sort_keys=True)==json.dumps(first['p8n'].get(t),sort_keys=True) for t in first['direct']))
