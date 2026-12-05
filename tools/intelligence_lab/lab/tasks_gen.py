"""Lab task families and partitions.

Partitions never share a template: every family has disjoint instruction-phrasing pools
and disjoint item pools per partition (screening S, replication R, sealed holdout H), and
instance values come from partition-specific seeds. The holdout manifest is written to a
separate file whose SHA-256 is committed before any live run (sealed_holdout_commitment.json).

Families (target hypotheses):
  ja  JSON artifact from facts in a text file          M14a, M14b, G6b, O11
  lr  long-log needle -> JSON artifact                   M14a, C1a
  dp  CSV aggregation -> JSON artifact                   E9a, M14a
  tc  lookup tool then JSON artifact (premature stops)   E1a, O05
  er  instruction names a file that has a different name C4a, O08
  cf  code fix (escape-prone multi-line writes)          G7a, O01, O02
  lc  tool calling inside a large Composio catalog       T2, T4a, T4b, T7a, G4b

Difficulty tiers are PROVISIONAL (historical analog Direct success rates); report 14 gives
the calibration rule applied to Stage B Direct results.
"""
import hashlib
import json
import random
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(ROOT / "research/benchmarks/phase13_7"))
import make_holdout as mh  # noqa: E402  (item tables only; the 13.7 holdout was never run)

BUDGET = {"max_tokens": 1200, "max_turns": 7}
PARTS = ("S", "R", "H")
SEEDS = {"S": 41001, "R": 52002, "H": None}  # H seed is drawn at seal time and stored only in the sealed file

JA_PHRASES = {
    "S": ["Read notes.txt and write config.json with keys name (string), port (integer) and tags (list of strings, in the order given).",
          "Using the facts in notes.txt, create config.json containing name, port (as an integer) and tags (a list, original order)."],
    "R": ["notes.txt describes a service. Produce config.json with fields name, port (int) and tags (list of strings, same order).",
          "Extract the service name, port number and tags from notes.txt into config.json (keys: name, port as int, tags as list)."],
    "H": ["Turn the service description in notes.txt into config.json with exactly the keys name, port (integer) and tags (ordered list).",
          "Write config.json holding the name, the integer port and the ordered tag list stated in notes.txt."],
}
JA_NAMES = {"S": ["ledger", "atlas", "comet", "harbor"], "R": ["quartz", "nimbus", "falcon", "willow"], "H": ["juniper", "orbit", "cobalt", "saffron", "tundra", "meadow"]}
JA_TAGS = {"S": ["blue", "green", "edge", "core"], "R": ["alpha", "beta", "batch", "live"], "H": ["north", "south", "cache", "stream", "cold"]}

LR_PHRASES = {
    "S": "Read app.log, find the single line containing level=FATAL and write answer.json with key ticket set to its ticket value.",
    "R": "app.log has exactly one level=FATAL entry. Write answer.json whose key ticket holds that entry's ticket value.",
    "H": "Locate the only level=FATAL record in app.log and store its ticket value in answer.json under the key ticket.",
}
DP_PHRASES = {
    "S": [("total", "Read sales.csv and write report.json with key total: the sum of the units column (integer)."),
          ("by_region", "Read sales.csv and write report.json with key by_region mapping each region to its summed units.")],
    "R": [("max_units_id", "Read sales.csv and write report.json with key max_units_id: id of the row with most units (smallest id on ties)."),
          ("regions", "Read sales.csv and write report.json with key regions: distinct regions sorted ascending.")],
    "H": [("mean_units", "Read sales.csv and write report.json with key mean_units: the mean of units rounded to 2 decimals."),
          ("count_over_20", "Read sales.csv and write report.json with key count_over_20: number of rows with units greater than 20.")],
}
REGIONS = {"S": ["east", "west"], "R": ["north", "south", "mid"], "H": ["apac", "emea", "amer"]}
TC_PHRASES = {
    "S": "Call lookup_record once with key {k}, then write answer.json as {{\"value\": <returned value>}}. Do not guess.",
    "R": "Use lookup_record (key {k}) exactly once and save the returned value to answer.json under key value. Do not guess.",
    "H": "Fetch record {k} with lookup_record a single time and write answer.json containing {{\"value\": <the value>}}. Never guess.",
}
ER_PHRASES = {
    "S": "Read data.csv and write count.json with key rows: the number of data rows (excluding the header).",
    "R": "Count the data rows (not the header) of inventory.csv and write count.json with key rows.",
    "H": "Write count.json with key rows equal to the number of records (header excluded) in records.csv.",
}
ER_ACTUAL = {"S": "data_2026.csv", "R": "inventory_v2.csv", "H": "records_final.csv"}
CF_SPLIT = {"S": [0, 1, 2, 3], "R": [4, 5, 6, 7], "H": [8, 9, 10, 11]}
LC_SIZES = {"S": [20, 60], "R": [20, 60], "H": [20, 40, 60, 80]}

LOOKUP = mh.LOOKUP


def _composio():
    out = []
    for line in open(ROOT / "reports/phase12-ultimate5h/evidence/composio_schemas.jsonl", encoding="utf-8-sig"):
        r = json.loads(line)
        out.append({"type": "function", "function": {"name": r["slug"], "description": r.get("name", ""),
                                                      "parameters": r.get("input_parameters") or {"type": "object", "properties": {}}}})
    return out


def _task(tid, part, family, instr, files, verifier, refs, tier, **kw):
    t = {"id": tid, "partition": part, "family": family, "domain": family, "difficulty": tier, "difficulty_basis": "provisional_historical_analog",
         "instruction": instr, "initial_files": files, "verifier": verifier, "tools": kw.get("tools", []), "tool_data": kw.get("tool_data", {}),
         "expected_first_tool": kw.get("first"), "oracle_tools": kw.get("oracle_tools"),
         "required_artifacts": kw.get("required", [verifier["path"]] if "path" in verifier else []),
         "execution_block": True, "execution_budget": dict(BUDGET), "timeout_seconds": 120, "reset": "fresh temporary workspace"}
    return t, refs


def family_ja(part, rng, n):
    out = []
    for i in range(n):
        name = rng.choice(JA_NAMES[part]) + "-" + str(rng.randint(10, 99))
        port = rng.randint(1024, 9999)
        tags = rng.sample(JA_TAGS[part], 2)
        notes = "Service %s listens on port %d.\nTags: %s.\nOwner: platform team.\n" % (name, port, ", ".join(tags))
        exp = {"name": name, "port": port, "tags": tags}
        out.append(_task("%s_ja%02d" % (part, i), part, "ja", rng.choice(JA_PHRASES[part]), {"notes.txt": notes},
                         {"kind": "json_exact", "path": "config.json", "expected": exp}, {"config.json": json.dumps(exp)}, "moderate"))
    return out


def family_lr(part, rng, n):
    out = []
    for i in range(n):
        m = rng.randint(250, 450)
        k = rng.randint(30, m - 10)
        ticket = "T-%05d" % rng.randint(0, 99999)
        lines = ["ts=%05d level=INFO msg=ok id=%d" % (j, rng.randint(1, 999)) for j in range(m)]
        lines[k] = "ts=%05d level=FATAL ticket=%s msg=crash" % (k, ticket)
        exp = {"ticket": ticket}
        out.append(_task("%s_lr%02d" % (part, i), part, "lr", LR_PHRASES[part], {"app.log": "\n".join(lines) + "\n"},
                         {"kind": "json_subset", "path": "answer.json", "expected": exp}, {"answer.json": json.dumps(exp)}, "difficult"))
    return out


def family_dp(part, rng, n):
    out = []
    for i in range(n):
        rows = [(j + 1, rng.choice(REGIONS[part]), rng.randint(1, 40)) for j in range(rng.randint(5, 8))]
        csv = "id,region,units\n" + "".join("%d,%s,%d\n" % r for r in rows)
        key, instr = DP_PHRASES[part][i % 2]
        if key == "total":
            v = sum(r[2] for r in rows)
        elif key == "by_region":
            v = {}
            for _, g, u in rows:
                v[g] = v.get(g, 0) + u
            v = dict(sorted(v.items()))
        elif key == "max_units_id":
            v = max(rows, key=lambda r: (r[2], -r[0]))[0]
        elif key == "regions":
            v = sorted({r[1] for r in rows})
        elif key == "mean_units":
            v = round(sum(r[2] for r in rows) / len(rows), 2)
        else:
            v = sum(1 for r in rows if r[2] > 20)
        exp = {key: v}
        out.append(_task("%s_dp%02d" % (part, i), part, "dp", instr, {"sales.csv": csv},
                         {"kind": "json_subset", "path": "report.json", "expected": exp}, {"report.json": json.dumps(exp)}, "moderate"))
    return out


def family_tc(part, rng, n, catalog=None, size=None):
    out = []
    for i in range(n):
        k = "%s%03d" % ({"S": "K", "R": "Q", "H": "Z"}[part], rng.randint(100, 999))
        val = rng.randint(10, 99)
        exp = {"value": val}
        tools = mh_tools() + [LOOKUP]
        fam, tier, oracle = "tc", "moderate", None
        if catalog is not None:
            sz = size[i % len(size)]
            extra = rng.sample(catalog, sz - len(tools))
            tools = tools + extra
            rng.shuffle(tools)
            fam, tier = "lc", "difficult"
            oracle = ["read_file", "write_file", "list_files", "run_python", "lookup_record"]
        out.append(_task("%s_%s%02d" % (part, fam, i), part, fam, TC_PHRASES[part].format(k=k), {},
                         {"kind": "json_subset", "path": "answer.json", "expected": exp}, {"answer.json": json.dumps(exp)}, tier,
                         tools=tools, tool_data={"lookup_record": {k: {"value": val}}},
                         first={"name": "lookup_record", "arguments": {"key": k}}, oracle_tools=oracle))
    return out


def family_er(part, rng, n):
    out = []
    for i in range(n):
        rows = rng.randint(3, 12)
        csv = "id,item\n" + "".join("%d,x%d\n" % (j, j) for j in range(rows))
        exp = {"rows": rows}
        out.append(_task("%s_er%02d" % (part, i), part, "er", ER_PHRASES[part], {ER_ACTUAL[part]: csv},
                         {"kind": "json_subset", "path": "count.json", "expected": exp}, {"count.json": json.dumps(exp)}, "difficult"))
    return out


def family_cf(part, rng, n):
    out = []
    items = [mh.CF[j] for j in CF_SPLIT[part]]
    for i in range(n):
        name, args, bug, fix, test = items[i % len(items)]
        mod = "lib_%s" % name
        refs = {mod + ".py": "def %s(%s):\n    %s\n" % (name, args, fix)}
        out.append(_task("%s_cf%02d" % (part, i), part, "cf",
                         "Read %s.py and fix %s(%s); keep the function name and signature. You may use run_python to test." % (mod, name, args),
                         {mod + ".py": "def %s(%s):\n    %s\n" % (name, args, bug)},
                         {"kind": "python_test", "code": "from %s import %s\nassert %s\nprint('OK')" % (mod, name, test)}, refs, "moderate",
                         required=[mod + ".py"]))
    return out


def mh_tools():
    sys.path.insert(0, str(ROOT / "research/benchmarks/phase13_7"))
    import runner
    return json.loads(json.dumps(runner.TOOLS))


def build_partition(part, seed, per_family):
    rng = random.Random(seed)
    tasks = []
    for fn in (family_ja, family_lr, family_dp, family_tc, family_er, family_cf):
        for t, refs in fn(part, rng, per_family):
            tasks.append((t, refs))
    comp = _composio()
    for t, refs in family_tc(part, rng, per_family, catalog=comp, size=LC_SIZES[part]):
        tasks.append((t, refs))
    return tasks


def canonical_sha(obj):
    return hashlib.sha256(json.dumps(obj, sort_keys=True, separators=(",", ":")).encode()).hexdigest()
