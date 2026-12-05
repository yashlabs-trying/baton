"""Why lexical selection misses at 100 tools: for every request where k32
misses a required tool, is that tool's BM25 score zero (no word shared with
the request)?"""
import json, sys, collections
sys.argv = [sys.argv[0], sys.argv[1], sys.argv[2], "/dev/null"]
exec(open("sim.py").read().split("VARIANTS = {")[0])
c = collections.Counter()
for line in open(sys.argv[1]):
    s = json.loads(line)
    if s["size"] != 100: continue
    names = s["tools"]; defs = {n: (s["cand_defs"].get(n) or pool[n]) for n in names}
    sc = scores(s["user"], names, defs); order = rank(names, sc); sel = set(names[i] for i in order[:32])
    for r in s["required"]:
        if r in sel: continue
        c["missed_required"] += 1
        c["zero_overlap" if sc[names.index(r)] == 0 else "ranked_below_32"] += 1
print(dict(c))
