import json, os, re, sys
SIG = re.compile(r"\\n(?:  |\t)")
tot_calls=flag_calls=0; flag_ok=0; flag_fail=0; files=0; trajs=0
per={}
for root,_,fs in os.walk(sys.argv[1]):
    if 'phase13.7' in root: continue
    for fn in fs:
        if not fn.endswith('.jsonl'): continue
        p=os.path.join(root,fn)
        try: lines=open(p,encoding='utf-8').readlines()
        except Exception: continue
        used=False
        for l in lines:
            try: r=json.loads(l)
            except Exception: continue
            if not isinstance(r,dict): continue
            calls=[]
            ev=r.get('events'); ev=ev if isinstance(ev,list) else []
            for e in ev:
                if isinstance(e,dict) and isinstance(e.get('arguments'),dict): calls.append(e['arguments'])
            tr=r.get('transcript') or r.get('messages'); tr=tr if isinstance(tr,list) else []
            for m in tr:
                if not isinstance(m,dict): continue
                for tc in m.get('tool_calls') or []:
                    try: calls.append(json.loads(tc['function']['arguments']))
                    except Exception: pass
            if not calls: continue
            used=True; trajs+=1
            hit=False
            for a in calls:
                tot_calls+=1
                if isinstance(a,dict) and any(isinstance(v,str) and '\n' not in v and SIG.search(v) for v in a.values()):
                    flag_calls+=1; hit=True
            if hit:
                ok=bool(r.get('success'))
                flag_ok+=ok; flag_fail+= (not ok)
                per.setdefault(p,[0,0]); per[p][0 if ok else 1]+=1
        files+=used
print('files',files,'trajectories',trajs,'tool_calls',tot_calls,'flagged_calls',flag_calls,'flagged_traj_success',flag_ok,'flagged_traj_failed',flag_fail)
for p,(o,f) in sorted(per.items()): print('  ',p.replace(sys.argv[1],''),'ok',o,'fail',f)
