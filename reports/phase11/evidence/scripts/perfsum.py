import sys, re, statistics as st, json
rows=[]
for l in open(sys.argv[1]):
    p=l.split()
    tree, rnd, name = p[0], int(p[1]), re.sub(r'-\d+$','',p[2])
    ns=float(p[4]); 
    bop=float(p[p.index('B/op')-1]); al=float(p[p.index('allocs/op')-1])
    rows.append(dict(tree=tree,round=rnd,bench=name,ns_op=ns,b_op=bop,allocs_op=al))
names=sorted({r['bench'] for r in rows})
out=[]
print(f"{'benchmark':40s} {'base med µs':>11s} {'head med µs':>11s} {'Δ%':>7s} {'base allocs':>11s} {'head allocs':>11s} {'base B':>9s} {'head B':>9s}")
for n in names:
    b=[r for r in rows if r['bench']==n and r['tree']=='base']; h=[r for r in rows if r['bench']==n and r['tree']=='head']
    if not b or not h: continue
    bm=st.median(x['ns_op'] for x in b)/1000; hm=st.median(x['ns_op'] for x in h)/1000
    # paired per-round ratio
    pr=[hh['ns_op']/bb['ns_op'] for bb in b for hh in h if hh['round']==bb['round']]
    print(f"{n:40s} {bm:11.1f} {hm:11.1f} {100*(hm/bm-1):+6.1f}% {st.median(x['allocs_op'] for x in b):11.0f} {st.median(x['allocs_op'] for x in h):11.0f} {st.median(x['b_op'] for x in b):9.0f} {st.median(x['b_op'] for x in h):9.0f}   paired-ratio min/med/max {min(pr):.3f}/{st.median(pr):.3f}/{max(pr):.3f}")
    out.append(dict(bench=n,base_median_us=bm,head_median_us=hm,delta_pct=100*(hm/bm-1),paired_ratio_median=st.median(pr),paired_ratio_min=min(pr),paired_ratio_max=max(pr),
        base_allocs=st.median(x['allocs_op'] for x in b),head_allocs=st.median(x['allocs_op'] for x in h),base_bytes=st.median(x['b_op'] for x in b),head_bytes=st.median(x['b_op'] for x in h),rounds=len(pr)))
if len(sys.argv)>2:
    with open(sys.argv[2],'w') as f:
        for r in rows: f.write(json.dumps(r)+'\n')
    with open(sys.argv[3],'w') as f: json.dump(out,f,indent=1)
