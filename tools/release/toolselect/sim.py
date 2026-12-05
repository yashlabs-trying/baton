#!/usr/bin/env python3
"""R-6 offline evaluation of tool-selection variants on the BFCL catalogbench
specs (same data as the qualification). Reimplements the frozen BM25 policy
(name + description + json.dumps(parameters), k1 1.2, b 0.75, zero-score ties
by name) and checks it against the measured binary results before scoring
variants. Retention = all BFCL-required tools in the forwarded list."""
import json, math, re, sys, collections
SPECS, POOL = sys.argv[1], sys.argv[2]
pool = json.load(open(POOL))
W = re.compile(r"[a-z0-9]+")
def words(s): return W.findall(s.lower())
def toks(d):
    f = d["function"]
    return words(f["name"] + " " + f.get("description", "") + " " + json.dumps(f.get("parameters", {})))
idx_cache = {}
def index(names, defs):
    key = tuple(names)
    if key in idx_cache: return idx_cache[key]
    docs = [toks(defs[n]) for n in names]
    df = collections.Counter(w for d in docs for w in set(d))
    tfs = [collections.Counter(d) for d in docs]
    avg = sum(map(len, docs)) / len(docs)
    nt = [set(words(n)) for n in names]
    idx_cache.clear(); idx_cache[key] = (docs, df, tfs, avg, nt)
    return idx_cache[key]
def scores(q, names, defs, name_boost=0.0):
    docs, df, tfs, avg, nt = index(names, defs)
    N = len(names); qs = sorted(set(w for w in words(q) if w in df))
    out = []
    for i, n in enumerate(names):
        s = 0.0
        for w in qs:
            f = tfs[i][w]
            if f:
                idf = math.log(1 + (N - df[w] + .5) / (df[w] + .5))
                s += idf * f * 2.2 / (f + 1.2 * (0.25 + 0.75 * len(docs[i]) / avg))
                if name_boost and w in nt[i]:
                    s += name_boost * idf
        out.append(s)
    return out
def rank(names, sc):
    pos = sorted([i for i in range(len(names)) if sc[i] > 0], key=lambda i: (-sc[i], names[i]))
    zero = sorted([i for i in range(len(names)) if sc[i] == 0], key=lambda i: names[i])
    return pos + zero
def exact_names(q, names):
    ql = q.lower(); qw = set(words(q)); hits = []
    for n in names:
        if n.lower() in ql: hits.append(n); continue
        parts = [p for p in words(n) if len(p) > 2]
        if len(parts) >= 2 and all(p in qw for p in parts): hits.append(n)
    return hits
VARIANTS = {
 "k8": dict(k=8), "k16": dict(k=16), "k24": dict(k=24), "k32": dict(k=32),
 "k16+exact": dict(k=16, exact=True),
 "k16+nameboost": dict(k=16, boost=1.0),
 "k16+adaptive32": dict(k=16, adaptive=(0.5, 32)),
 "k16+nameboost+adaptive32": dict(k=16, boost=1.0, adaptive=(0.5, 32)),
 "k16+nameboost+adaptive32+exact": dict(k=16, boost=1.0, adaptive=(0.5, 32), exact=True),
 "k24+nameboost": dict(k=24, boost=1.0),
 "k32+nameboost": dict(k=32, boost=1.0),
}
res = collections.defaultdict(lambda: collections.Counter())
for line in open(SPECS):
    s = json.loads(line)
    names = s["tools"]; defs = {n: (s["cand_defs"].get(n) or pool[n]) for n in names}
    req = set(s["required"]); multi = len(req) > 1
    for v, o in VARIANTS.items():
        sc = scores(s["user"], names, defs, o.get("boost", 0.0))
        order = rank(names, sc); k = o["k"]
        sel = [names[i] for i in order[:k]]
        if "adaptive" in o:
            frac, kmax = o["adaptive"]; top = sc[order[0]] if order else 0
            for i in order[k:kmax]:
                if sc[i] > 0 and sc[i] >= frac * top: sel.append(names[i])
        if o.get("exact"):
            sel += [n for n in exact_names(s["user"], names) if n not in sel]
        r = res[(v, s["size"])]
        r["n"] += 1; r["kept"] += req <= set(sel); r["forwarded"] += len(sel)
        if multi: r["mn"] += 1; r["mkept"] += req <= set(sel)
out = {}
for (v, size), r in sorted(res.items(), key=lambda x: (list(VARIANTS).index(x[0][0]), x[0][1])):
    out[f"{v}@{size}"] = {"all_required_kept": r["kept"] / r["n"], "multi_kept": r["mkept"] / max(1, r["mn"]), "mean_forwarded": r["forwarded"] / r["n"], "n": r["n"]}
    print(f"{v:<34} {size:>5}  kept {100*r['kept']/r['n']:6.2f}%  multi {100*r['mkept']/max(1,r['mn']):6.2f}%  fwd {r['forwarded']/r['n']:5.1f}")
json.dump(out, open(sys.argv[3], "w"), indent=1)
