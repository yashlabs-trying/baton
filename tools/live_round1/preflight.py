import json, os, urllib.request, hashlib
base="https://api.aicredits.in"
key=os.environ.get("AICREDITS_API_KEY","")
def get(path, auth=False):
    req=urllib.request.Request(base+path, headers={"Authorization":"Bearer "+key} if auth else {})
    with urllib.request.urlopen(req, timeout=30) as r:
        return r.status, json.loads(r.read())
out={"key_present":bool(key),"key_fingerprint":hashlib.sha256(key.encode()).hexdigest()[:12] if key else None}
try:
    st, models=get("/api/models")
    out["models_status"]=st
    data=models.get("data",models if isinstance(models,list) else [])
    out["model_count"]=len(data)
    os.makedirs("reports/live-qualification-round1/evidence",exist_ok=True)
    json.dump({"fetched":True,"raw":models},open("reports/live-qualification-round1/evidence/model_catalog_raw.json","w"),indent=1)
except Exception as e:
    out["models_error"]=type(e).__name__+": "+str(e)[:200]
try:
    st, credits=get("/v1/credits",True)
    out["credits_status"]=st
    out["credits"]=credits
except Exception as e:
    out["credits_error"]=type(e).__name__+": "+str(e)[:200]
try:
    st, health=get("/health")
    out["health"]={"status":st,"body":health}
except Exception as e:
    out["health_error"]=type(e).__name__+": "+str(e)[:200]
print(json.dumps(out,indent=1))
