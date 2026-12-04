import json, os, random, glob, re
random.seed(20261204)
srcs = {
 'python': glob.glob('/usr/lib/python3.12/**/*.py', recursive=True),
 'go': glob.glob(os.popen('go env GOROOT').read().strip()+'/src/**/*.go', recursive=True),
 'javascript': glob.glob('/home/claude/.npm-global/lib/node_modules/**/*.js', recursive=True),
}
ext={'python':'.py','go':'.go','javascript':'.js'}
cases=[]
for lang, files in srcs.items():
    files=[f for f in files if os.path.getsize(f) < 20000]
    random.shuffle(files)
    nfull=0; nline=0
    for f in files:
        try: txt=open(f,encoding='utf-8').read()
        except Exception: continue
        if '\r' in txt or len(txt) < 40: continue
        if nfull < 150:
            # (a) simulated model failure: real file collapsed onto one line with literal \n
            snippet='\n'.join(txt.split('\n')[:25])
            collapsed=snippet.replace('\\','\\\\') if False else snippet
            if '\\' not in snippet:   # literal-escape-free files: the collapse is unambiguous
                cases.append({'id':f'{lang}_fail_{nfull}','category':lang+'_simulated_failure','path':'x'+ext[lang],
                    'content':snippet.replace('\n','\\n').replace('\t','\\t'),'should_repair':True,'intended':snippet,'source':f})
            else:
                cases.append({'id':f'{lang}_fail_bs_{nfull}','category':lang+'_simulated_failure_with_backslashes','path':'x'+ext[lang],
                    'content':snippet.replace('\n','\\n'),'should_repair':True,'intended':snippet,'source':f})
            # (b) the real file itself: must never change
            cases.append({'id':f'{lang}_real_{nfull}','category':lang+'_real_file','path':'x'+ext[lang],
                'content':snippet,'should_repair':False,'intended':None,'source':f})
            nfull+=1
        # (c) single real lines that contain an intentional \n escape
        for ln in txt.split('\n'):
            if nline >= 150: break
            if '\\n' in ln and len(ln) < 200:
                cases.append({'id':f'{lang}_line_{nline}','category':lang+'_line_with_escape','path':'x'+ext[lang],
                    'content':ln.strip(),'should_repair':False,'intended':None,'source':f})
                nline+=1
        if nfull>=150 and nline>=150: break
json.dump(cases,open('/tmp/escape_heldout.json','w'))
import collections
print(len(cases), collections.Counter(c['category'] for c in cases))
