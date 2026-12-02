import os,json,urllib.request
key=os.environ["AICREDITS_API_KEY"]
r=urllib.request.Request("https://api.aicredits.in/v1/credits",headers={"Authorization":"Bearer "+key})
with urllib.request.urlopen(r,timeout=30) as x: d=json.loads(x.read())
print(json.dumps(d,indent=1))
