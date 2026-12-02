import json,sys
base=sys.argv[1]
def first(f):
    for l in open(f"{base}/{f}"):
        r=json.loads(l); q=json.loads(r["request_text"])
        if len(q["messages"])==2: return q
a=first("direct.jsonl"); b=first("litellm.jsonl")
def walk(x,y,p=""):
    if isinstance(x,dict):
        kx=[k for k in x if not (k=="additionalProperties" and x[k] is False)]; ky=list(y)
        if kx!=ky: print("ORDER",p or "/",kx,"vs",ky)
        for k in kx:
            if k in y: walk(x[k],y[k],p+"/"+k)
    elif isinstance(x,list):
        for i,(u,v) in enumerate(zip(x,y)): walk(u,v,f"{p}[{i}]")
walk(a,b)
