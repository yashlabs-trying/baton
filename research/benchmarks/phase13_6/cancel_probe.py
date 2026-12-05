import requests,time,json
rows=[]
for name,url,model in [("direct","http://127.0.0.1:18000/v1","qwen2.5-7b-instruct-awq"),("baton","http://127.0.0.1:18002/v1","qwen2.5-7b-instruct-awq")]:
    body={"model":model,"messages":[{"role":"user","content":"Write a long detailed essay about distributed systems. Continue for many paragraphs."}],"stream":True,"temperature":0,"max_tokens":900}
    t=time.time(); got=0
    try:
        r=requests.post(url+"/chat/completions",json=body,headers={"Authorization":"Bearer local"},stream=True,timeout=(10,60))
        for line in r.iter_lines():
            if line:
                got+=1
                if got>=1: break
        r.close()
        rows.append({"arm":name,"closed":True,"first_chunk":got,"elapsed_ms":round((time.time()-t)*1000,2)})
    except Exception as e:
        rows.append({"arm":name,"error":type(e).__name__+": "+str(e)[:200]})
    time.sleep(2)
print(json.dumps(rows,indent=1))
