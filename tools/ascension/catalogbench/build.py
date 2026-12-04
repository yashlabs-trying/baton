#!/usr/bin/env python3
"""Build tool-catalog qualification requests from BFCL v4 (independent public data).

Every BFCL "multiple"/"parallel_multiple"/"live_multiple" query becomes one
OpenAI chat request whose tool list is the query's own candidate functions
plus deterministic random distractors drawn from the union of all BFCL
function definitions, at catalog sizes 20/100/500/1000. The required tools are
the function names in BFCL's ground truth. Names are normalised to the OpenAI
alphabet (dots -> underscores) and BFCL's Python type names mapped to JSON
Schema. A core tool "finish" is present in every catalog (the policy requires
a non-empty core list).
"""
import json, random, re, sys, hashlib
from pathlib import Path

D = Path(sys.argv[1])
OUT = Path(sys.argv[2])
SIZES = [20, 100, 500, 1000]
FILES = ["BFCL_v4_multiple.json", "BFCL_v4_parallel_multiple.json", "BFCL_v4_live_multiple.json", "BFCL_v4_live_parallel_multiple.json"]
TYPE = {"dict": "object", "float": "number", "tuple": "array", "list": "array", "int": "integer", "str": "string", "bool": "boolean"}

def norm_name(n): return re.sub(r"[^A-Za-z0-9_-]", "_", n)[:64]

def fix(s):
    if isinstance(s, dict):
        o = {}
        for k, v in s.items():
            if k == "type" and isinstance(v, str):
                v = TYPE.get(v, v)
                if v in ("any", "Any"):
                    continue
            if k in ("default", "enum", "required") :
                o[k] = v
                continue
            o[k] = fix(v)
        if o.get("type") == "object" and "properties" not in o:
            o["properties"] = {}
        return o
    if isinstance(s, list):
        return [fix(x) for x in s]
    return s

def tool(f):
    return {"type": "function", "function": {"name": norm_name(f["name"]), "description": f.get("description", ""),
            "parameters": fix(f.get("parameters") or {"type": "object", "properties": {}})}}

FINISH = {"type": "function", "function": {"name": "finish", "description": "End the task.", "parameters": {"type": "object", "properties": {}}}}
pool, seen = [], set()
queries = []
for fn in FILES:
    qs = [json.loads(l) for l in open(D / fn)]
    ans = {json.loads(l)["id"]: json.loads(l) for l in open(D / "possible_answer" / fn)}
    for q in qs:
        cands = [tool(f) for f in q["function"]]
        for t in cands:
            if t["function"]["name"] not in seen:
                seen.add(t["function"]["name"]); pool.append(t)
        req = sorted({norm_name(k) for g in ans[q["id"]]["ground_truth"] for k in g})
        user = q["question"][0][-1]["content"] if q["question"] and q["question"][0] else ""
        if not user or not req:
            continue
        queries.append({"id": q["id"], "set": fn.replace("BFCL_v4_", "").replace(".json", ""), "user": user, "cands": cands, "required": req})
rng = random.Random(20261204)
n = 0
json.dump({t["function"]["name"]: t for t in pool + [FINISH]}, open(str(OUT) + ".pool.json", "w"))
with open(OUT, "w") as out:
    for q in queries:
        names = {t["function"]["name"] for t in q["cands"]}
        if len(names) != len(q["cands"]) or not set(q["required"]) <= names:
            continue
        for size in SIZES:
            extra = [t for t in rng.sample(pool, min(len(pool), size + 50)) if t["function"]["name"] not in names and t["function"]["name"] != "finish"]
            tools = q["cands"] + extra[: max(0, size - len(q["cands"]) - 1)] + [FINISH]
            rng.shuffle(tools)
            out.write(json.dumps({"id": q["id"], "set": q["set"], "size": len(tools), "required": q["required"],
                                  "n_candidates": len(q["cands"]), "user": q["user"],
                                  "tools": [t["function"]["name"] for t in tools],
                                  "cand_defs": {t["function"]["name"]: t for t in q["cands"]}}) + "\n")
            n += 1
print("pool", len(pool), "queries", len(queries), "requests", n, file=sys.stderr)
