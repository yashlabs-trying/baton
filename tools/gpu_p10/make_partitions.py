#!/usr/bin/env python3
"""Freeze the Phase 10 task partitions. Deterministic; no network.

Partitions
  A historical   : all 36 Q2 pilot tasks (Phase 9 ran only the first 16)
  B development  : Phase 9 development manifest (40)
  C fresh        : NEW multiline coding tasks, never run on any arm
  E escape ctrl  : NEW tasks whose correct file content contains literal
                   backslash sequences (\\n inside string literals, regexes)
  F general      : Phase 9 sealed holdout (60 structured/agent tasks, unopened)

Partition D (adversarial correctness) is local and deterministic; see
internal/schemaintel and internal/gateway tests.

Usage: python3 tools/gpu_p10/make_partitions.py reports/phase9/evidence reports/phase10/evidence
"""
import hashlib, json, os, random, sys

SRC, DST = sys.argv[1], sys.argv[2]
SEED_C, SEED_E = 20261210, 20261211


def load(name):
    with open(os.path.join(SRC, name), encoding="utf-8") as f:
        return json.load(f)


q2 = load("q2_pilot_manifest.json")
TOOLS = q2["tools"]  # identical tool contracts (root additionalProperties:false)


def task(tid, instruction, verifier, initial=None, difficulty="medium", domain="coding"):
    return {
        "id": tid, "domain": domain, "difficulty": difficulty,
        "initial_files": initial or {}, "instruction": instruction,
        "tools": ["read_file", "write_file", "list_files"],
        "allowed_actions": ["read_file", "write_file", "list_files"],
        "execution_budget": {"max_turns": 5, "max_tokens": 1024},
        "verifier": verifier, "success_criteria": verifier["kind"],
        "timeout_seconds": 90, "reset": "fresh temporary workspace",
    }


def fresh_multiline(n):
    rng = random.Random(SEED_C)
    out = []
    for i in range(n):
        tid = "p10c_%03d" % (i + 1)
        kind = ("loop_sum", "count_vowels", "fizz_count", "add_second", "fix_indent")[i % 5]
        a, b = rng.randint(3, 40), rng.randint(2, 9)
        if kind == "loop_sum":
            want = sum(range(a))
            out.append(task(tid, "Create %s.py with function %s() that uses a for loop to sum the integers from 0 up to but not including %d and returns the total." % (tid, tid, a),
                            {"kind": "file_function", "path": tid + ".py", "functions": {tid: want}}))
        elif kind == "count_vowels":
            word = "".join(rng.choice("abcdefghijklmnopqrstuvwxyz") for _ in range(a % 12 + 5))
            want = sum(c in "aeiou" for c in word)
            out.append(task(tid, "Create %s.py with function %s() that loops over the string %r, counts its vowels (a, e, i, o, u) and returns the count." % (tid, tid, word),
                            {"kind": "file_function", "path": tid + ".py", "functions": {tid: want}}))
        elif kind == "fizz_count":
            want = sum(1 for k in range(1, a + 1) if k % b == 0)
            out.append(task(tid, "Create %s.py with function %s() that iterates k from 1 to %d inclusive, counts how many k are divisible by %d using an if statement, and returns the count." % (tid, tid, a, b),
                            {"kind": "file_function", "path": tid + ".py", "functions": {tid: want}}))
        elif kind == "add_second":
            out.append(task(tid, "Add a function %s_twice() to %s.py that returns twice the value of %s(). Keep the existing function." % (tid, tid, tid),
                            {"kind": "file_function", "path": tid + ".py", "functions": {tid: a, tid + "_twice": 2 * a}},
                            initial={tid + ".py": "def %s():\n    value = %d\n    return value\n" % (tid, a)}))
        else:
            out.append(task(tid, "Fix the indentation error in %s.py so %s() returns %d when imported." % (tid, tid, a * b),
                            {"kind": "file_function", "path": tid + ".py", "functions": {tid: a * b}},
                            initial={tid + ".py": "def %s():\n    x = %d\n  y = %d\n    return x * y\n" % (tid, a, b)}))
    return out


def escape_controls(n):
    """Tasks where the correct file needs literal backslash sequences."""
    rng = random.Random(SEED_E)
    out = []
    for i in range(n):
        tid = "p10e_%03d" % (i + 1)
        kind = ("backslash_n_string", "regex_digits", "windows_path", "escaped_quote")[i % 4]
        w1 = "".join(rng.choice("abcdefghjk") for _ in range(3))
        w2 = "".join(rng.choice("mnpqrstvwx") for _ in range(3))
        if kind == "backslash_n_string":
            want = w1 + "\\n" + w2  # 8 characters: w1, backslash, n, w2
            ins = ("Create %s.py with function %s() that returns the %d-character string made of %r, then a backslash character, "
                   "then the letter n, then %r. It must NOT contain a newline character." % (tid, tid, len(want), w1, w2))
        elif kind == "regex_digits":
            s = "%s%d%s%d" % (w1, rng.randint(1, 99), w2, rng.randint(100, 999))
            want = [x for x in __import__("re").findall(r"\d+", s)]
            ins = "Create %s.py with function %s() that imports re and returns re.findall(r\"\\d+\", %r)." % (tid, tid, s)
        elif kind == "windows_path":
            want = "C:\\%s\\%s.txt" % (w1, w2)
            ins = "Create %s.py with function %s() that returns the Windows path string %s exactly (single backslashes)." % (tid, tid, want)
        else:
            want = 'say "%s"' % w1
            ins = "Create %s.py with function %s() that returns the string %s including the double quotes around %s." % (tid, tid, want, w1)
        out.append(task(tid, ins, {"kind": "file_function", "path": tid + ".py", "functions": {tid: want}}))
    return out


def write(name, obj):
    path = os.path.join(DST, name)
    data = json.dumps(obj, indent=1, sort_keys=True).encode()
    with open(path, "wb") as f:
        f.write(data)
    return {"file": path, "sha256": hashlib.sha256(data).hexdigest(), "tasks": len(obj.get("tasks", []))}


def ref(name, part, note):
    with open(os.path.join(SRC, name), "rb") as f:
        raw = f.read()
    d = json.loads(raw)
    return {"partition": part, "source": os.path.join(SRC, name), "sha256": hashlib.sha256(raw).hexdigest(),
            "tasks": len(d["tasks"]), "note": note}


index = {
    "A_historical": ref("q2_pilot_manifest.json", "A", "All 36; Phase 9 GPU pilot used the first 16 only."),
    "B_development": ref("development_manifest.json", "B", "Tuning allowed; never used for claims."),
    "F_general": ref("sealed_holdout_manifest.json", "F", "Sealed since Phase 9; open only after hypotheses are frozen."),
}
os.makedirs(DST, exist_ok=True)
index["C_fresh"] = dict(write("partition_C_fresh_manifest.json", {"version": "phase10", "partition": "C_fresh", "seed": SEED_C, "tools": TOOLS, "tasks": fresh_multiline(60)}), partition="C")
index["E_escape_controls"] = dict(write("partition_E_escape_manifest.json", {"version": "phase10", "partition": "E_escape_controls", "seed": SEED_E, "tools": TOOLS, "tasks": escape_controls(40)}), partition="E")
index["D_adversarial"] = {"partition": "D", "note": "Local deterministic tests; see 19_LOCAL_VERIFICATION.md"}
with open(os.path.join(DST, "partition_index.json"), "w") as f:
    json.dump(index, f, indent=1, sort_keys=True)
print(json.dumps(index, indent=1, sort_keys=True))
