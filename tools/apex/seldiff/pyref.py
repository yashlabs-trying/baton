"""Cross-language differential harness for the frozen tool-catalog policy.

Generates deterministic adversarial cases and runs them through the UNMODIFIED
frozen Python reference (tools/intelligence_lab/lab/interventions.py,
LexicalPrune with restore=True). Emits one JSON line per case with the
reference's model-facing tool names on turn 1 and turn 2.

    PYTHONHASHSEED=0 python3 -P -s tools/apex/seldiff/pyref.py --cases 5000 --seed 1 > cases.jsonl
    go run ./tools/apex/seldiff < cases.jsonl > go.jsonl
    PYTHONHASHSEED=0 python3 -P -s tools/apex/seldiff/pyref.py --compare cases.jsonl go.jsonl

Do not use -I to vary hash seeds: it implies -E, which ignores PYTHONHASHSEED.

Scope note: the reference has no minimum-catalog gate (that was applied per
arm). Cases with fewer than MIN_TOOLS tools record the reference output but are
expected to abstain in Go.
"""
import argparse
import copy
import json
import os
import random
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
LAB = os.path.normpath(os.path.join(HERE, "..", "..", "intelligence_lab"))
sys.path.insert(0, LAB)
from lab import interventions as ref  # noqa: E402  (frozen reference, unmodified)

MIN_TOOLS = 20
CORE = ["read_file", "write_file", "list_files", "run_python"]

WORDS = ("read write list file files customer record order invoice search query fetch update delete create "
         "user account email calendar event ticket issue repo branch commit deploy build test log metric alert "
         "price stock weather city map route image audio video text translate summarize parse json csv sql "
         "table row column index cache session token auth key secret config env path dir run python shell").split()
UNI = ["é", "Ü", "İ", "\u212a", "\u212aelvin", "ß", "ı", "Σ", "日本語", "😀", "\u0301", "Ａ", "ǅ", "ﬁ", "\u00a0", "\t", "\n", "_", "-", "/"]


def rword(r):
    w = r.choice(WORDS)
    x = r.random()
    if x < 0.08:
        w = w.upper()
    elif x < 0.14:
        w = w.capitalize()
    elif x < 0.22:
        w += str(r.randint(0, 99))
    elif x < 0.30:
        w = r.choice(UNI) + w + r.choice(UNI)
    return w


def rtext(r, lo, hi):
    return r.choice([" ", "_", "-", ". ", ", "]).join(rword(r) for _ in range(r.randint(lo, hi)))


def rnum_literal(r):
    return r.choice(["0", "-0", "1", "100", "-7", "1.0", "0.5", "0.50", "1e3", "1E16", "1e-5", "0.0001",
                     "123456789012345678901", "1.5e300", "1e400", "-0.0", "3.14159", "2.5E-7", "1e16", "1e15"])


def rjson_string(r):
    parts = []
    for _ in range(r.randint(0, 4)):
        c = r.random()
        if c < 0.5:
            parts.append(rword(r))
        elif c < 0.6:
            parts.append(r.choice(["\\u00e9", "\\u00E9", "\\u0041", "\\ud83d\\ude00", "\\ud800", "\\n", "\\t", "\\/", "\\\"", "\\\\"]))
        else:
            parts.append(r.choice(UNI).replace("\\", "\\\\").replace("\n", "\\n").replace("\t", "\\t"))
    return '"' + r.choice([" ", "_", ""]).join(parts) + '"'


def rparams(r, depth=0):
    """Raw JSON text (not Python objects): duplicate keys and number spellings survive."""
    c = r.random()
    if depth > 3 or c < 0.15:
        return r.choice([rjson_string(r), rnum_literal(r), "true", "false", "null"])
    if c < 0.30:
        return "[" + ",".join(rparams(r, depth + 1) for _ in range(r.randint(0, 3))) + "]"
    keys = [rword(r) for _ in range(r.randint(0, 4))]
    if keys and r.random() < 0.1:
        keys.append(keys[0])  # duplicate key: last value wins, first position kept
    sep = r.choice([",", ", ", ",\n  "])
    return "{" + sep.join('"%s":%s' % (k.replace("\\", "").replace('"', "").replace("\n", "").replace("\t", ""), rparams(r, depth + 1)) for k in keys) + "}"


def schema_params(r):
    props = {rword(r).replace("\\", ""): {"type": r.choice(["string", "integer", "number", "boolean"]),
                                         "description": rtext(r, 0, 6)} for _ in range(r.randint(0, 4))}
    return json.dumps({"type": "object", "properties": props, "required": list(props)[:1]}, ensure_ascii=r.random() < 0.5)


def gen_case(r, i):
    n = r.choice([19, 20, 21, r.randint(20, 40), r.randint(20, 80), r.randint(40, 160), r.randint(150, 400)])
    names, tools = set(), []
    families = [rword(r).lower() for _ in range(3)]
    for j in range(n):
        while True:
            if r.random() < 0.4:  # similar names
                nm = "%s_%s_%d" % (r.choice(families), rword(r).lower(), r.randint(0, 9))
            else:
                nm = "%s_%s" % (rword(r).lower(), rword(r).lower())
            nm = "".join(ch for ch in nm if ch.isascii() and (ch.isalnum() or ch == "_")) or "t%d" % j
            if nm not in names:
                break
        names.add(nm)
        t = {"name": nm}
        d = r.random()
        if d < 0.1:
            pass  # description absent
        elif d < 0.2:
            t["description"] = ""
        elif d < 0.3 and tools:
            t["description"] = tools[-1].get("description", "")  # equivalent descriptions
        else:
            t["description"] = rtext(r, 1, 16)
        p = r.random()
        if p < 0.1:
            pass  # parameters absent
        elif p < 0.6:
            t["parameters"] = schema_params(r)
        else:
            t["parameters"] = rparams(r)
        tools.append(t)
    present_core = [c for c in CORE if r.random() < 0.6]
    for c in present_core:
        if c not in names and tools:
            tools[r.randrange(len(tools))]["name"] = c
            names = {t["name"] for t in tools}
    if len({t["name"] for t in tools}) != len(tools):
        return None
    # Make the parameters text parse under the reference (json.loads); skip otherwise.
    for t in tools:
        if "parameters" in t:
            try:
                json.loads(t["parameters"])
            except ValueError:
                return None
    k = r.choice([8, 8, 8, 2, 4, 6, 12, 1, 30])
    query = rtext(r, 0, 20) if r.random() > 0.05 else ""
    calls = []
    for _ in range(r.randint(0, 3)):
        c = r.random()
        if c < 0.45:
            calls.append(r.choice(tools)["name"])
        elif c < 0.6:
            calls.append("unknown_" + rword(r).lower())
        else:
            calls.append(r.choice(tools)["name"])
    return {"id": i, "tools": tools, "query": query, "followup": rtext(r, 0, 8), "calls": calls,
            "k": k, "core": CORE, "min_tools": MIN_TOOLS}


def ref_tool(t):
    f = {"name": t["name"]}
    if "description" in t:
        f["description"] = t["description"]
    if "parameters" in t:
        f["parameters"] = json.loads(t["parameters"])
    return {"type": "function", "function": f}


def run_ref(case):
    iv = ref.LexicalPrune(k=case["k"], core=case["core"], restore=True)
    ctx = {"episode": {}, "edits": []}
    tools = [ref_tool(t) for t in case["tools"]]
    msgs = [{"role": "system", "content": "sys"}, {"role": "user", "content": case["query"]}]
    req1 = {"messages": copy.deepcopy(msgs), "tools": tools}
    out1 = iv.transform_request(req1, ctx)
    names1 = [t["function"]["name"] for t in out1["tools"]]
    kept = list(ctx["episode"]["kept"])
    msg = {"role": "assistant", "content": None,
           "tool_calls": [{"id": "c%d" % j, "type": "function", "function": {"name": n, "arguments": "{}"}}
                          for j, n in enumerate(case["calls"])]}
    msg = iv.transform_response(msg, dict(ctx, edits=[]))
    msgs.append({"role": "assistant", "content": None, "tool_calls": msg["tool_calls"] or None})
    for j, _ in enumerate(case["calls"]):
        msgs.append({"role": "tool", "tool_call_id": "c%d" % j, "content": "ok"})
    msgs.append({"role": "user", "content": case["followup"]})
    out2 = iv.transform_request({"messages": msgs, "tools": tools}, dict(ctx, edits=[]))
    names2 = [t["function"]["name"] for t in out2["tools"]]
    return {"kept": kept, "turn1": names1, "turn2": names2,
            "restored": bool(ctx["episode"].get("full_catalog_restored"))}


HASH_SEEDS = range(32)
MAX_REPLAYS = 20


def ref_hash_variants(case):
    """Run the reference on one case under fixed hash seeds 0..31."""
    import subprocess
    env = {k: v for k, v in os.environ.items() if not k.startswith("PYTHON")}
    inp = json.dumps({k: v for k, v in case.items() if k != "ref"})
    out = []
    for hs in HASH_SEEDS:
        env["PYTHONHASHSEED"] = str(hs)
        p = subprocess.run([sys.executable, "-P", "-s", os.path.abspath(__file__), "--replay"],
                           input=inp, capture_output=True, text=True, env=env, check=True)
        out.append(json.loads(p.stdout))
    return out


def generate(nc, seed):
    r = random.Random(seed)
    i = 0
    while i < nc:
        c = gen_case(r, i)
        if c is None:
            continue
        c["ref"] = run_ref(c)
        sys.stdout.write(json.dumps(c, ensure_ascii=False) + "\n")
        i += 1


def compare(cases_path, go_path):
    cases = {}
    with open(cases_path, encoding="utf-8") as f:
        for line in f:
            c = json.loads(line)
            cases[c["id"]] = c
    stats = {"cases": 0, "eligible": 0, "below_min": 0, "match": 0, "mismatch": 0,
             "go_abstain_ambiguous": 0, "restored": 0, "applied_turn1": 0}
    mismatches = []
    replays = 0  # bounded: a real defect mismatches thousands of cases
    with open(go_path, encoding="utf-8") as f:
        for line in f:
            g = json.loads(line)
            c = cases[g["id"]]
            ref_ = c["ref"]
            stats["cases"] += 1
            n = len(c["tools"])
            all_names = [t["name"] for t in c["tools"]]
            if n < c["min_tools"]:
                stats["below_min"] += 1
                ok = g["turn1"] == all_names and g["turn2"] == all_names and not g["applied1"]
            else:
                stats["eligible"] += 1
                ok = (g["turn1"] == ref_["turn1"] and g["turn2"] == ref_["turn2"]
                      and (g["kept"] == ref_["kept"] or not g["applied1"]))
                stats["restored"] += ref_["restored"]
                stats["applied_turn1"] += g["applied1"]
            if not ok and n >= c["min_tools"] and replays < MAX_REPLAYS:
                replays += 1
                alt = ref_hash_variants(c)
                if any(g["turn1"] == v["turn1"] and g["turn2"] == v["turn2"]
                       and (g["kept"] == v["kept"] or not g["applied1"]) for v in alt):
                    # The frozen reference is not a function of its input
                    # here: _bm25 sums over set(q), so float rounding (and
                    # near-tie order) follows the hash seed. Go matches one of
                    # the reference's own outputs for this case.
                    stats["ref_hash_order_dependent"] = stats.get("ref_hash_order_dependent", 0) + 1
                    sys.stderr.write(json.dumps({"ref_hash_order_dependent": c["id"],
                                                 "distinct_ref_outputs": len({json.dumps(v, sort_keys=True) for v in alt})}) + "\n")
                    ok = True
            if ok:
                stats["match"] += 1
            else:
                stats["mismatch"] += 1
                mismatches.append({"id": c["id"], "n": n, "k": c["k"], "go": g, "ref": ref_})
            sys.stdout.write(json.dumps({"id": c["id"], "n": n, "k": c["k"], "eligible": n >= c["min_tools"],
                                         "match": ok, "ref_restored": ref_["restored"],
                                         "go_reason1": g["reason1"], "go_reason2": g["reason2"]}) + "\n")
    sys.stderr.write(json.dumps(stats) + "\n")
    for m in mismatches[:5]:
        sys.stderr.write(json.dumps(m)[:2000] + "\n")
    return 1 if mismatches else 0


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--cases", type=int, default=2000)
    ap.add_argument("--seed", type=int, default=1)
    ap.add_argument("--compare", nargs=2)
    ap.add_argument("--replay", action="store_true", help="run the reference on one case from stdin")
    a = ap.parse_args()
    if a.replay:
        sys.stdout.write(json.dumps(run_ref(json.loads(sys.stdin.read()))))
        sys.exit(0)
    if a.compare:
        sys.exit(compare(*a.compare))
    generate(a.cases, a.seed)
