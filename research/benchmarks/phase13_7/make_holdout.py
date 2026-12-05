#!/usr/bin/env python3
"""Generate the Phase 13.7 sealed holdout (48 tasks) and validate it.

The 27 Phase 13.6 fresh tasks became development data (forensics, mechanism
design). This holdout uses new templates and a fixed seed, generated after
every Phase 13.7 mechanism was frozen. Its SHA-256 commitment is recorded
in reports/phase13.7/evidence/frozen_live_hypotheses.json; changing any
task changes the commitment.

Families: cf code-fix (10), cc multi-line code creation (10), ce code that
must contain literal escape sequences (4), dp data processing (8),
tc tool calling (8), lr long-context / document retrieval (8).

Validation (--validate): every verifier is run against a reference solution
in the Bubblewrap sandbox and must pass, and against the untouched initial
workspace and must fail. References are written to a separate file and are
never sent to a model.

usage: make_holdout.py OUT_MANIFEST OUT_REFERENCES [--validate]
"""
import hashlib
import json
import os
import random
import shutil
import sys
import tempfile
from pathlib import Path

SEED = 13707
BUDGET = {"max_tokens": 1200, "max_turns": 7}

CF = [  # name, args, buggy body, fixed body, test expression
    ("count_vowels", "s", "return sum(1 for c in s if c in 'aeiu')", "return sum(1 for c in s.lower() if c in 'aeiou')", "count_vowels('Education')==5 and count_vowels('')==0"),
    ("max_gap", "xs", "return max(b - a for a, b in zip(xs, xs[1:])) if xs else 0", "return max((b - a for a, b in zip(xs, xs[1:])), default=0)", "max_gap([1,4,6])==3 and max_gap([5])==0 and max_gap([])==0"),
    ("is_palindrome", "s", "return s == s[::-1]", "t = ''.join(c.lower() for c in s if c.isalnum())\n    return t == t[::-1]", "is_palindrome('A man, a plan, a canal: Panama') and not is_palindrome('ab')"),
    ("running_sum", "xs", "out = []\n    for x in xs:\n        out.append(x)\n    return out", "out, t = [], 0\n    for x in xs:\n        t += x\n        out.append(t)\n    return out", "running_sum([1,2,3])==[1,3,6] and running_sum([])==[]"),
    ("safe_div", "a, b", "return a / b", "return None if b == 0 else a / b", "safe_div(6,3)==2 and safe_div(1,0) is None"),
    ("last_word", "s", "return s.split(' ')[-1]", "parts = s.split()\n    return parts[-1] if parts else ''", "last_word('hello big world  ')=='world' and last_word('')==''"),
    ("rotate", "xs, k", "return xs[k:] + xs[:k]", "if not xs:\n        return []\n    k %= len(xs)\n    return xs[-k:] + xs[:-k] if k else list(xs)", "rotate([1,2,3,4],1)==[4,1,2,3] and rotate([1,2],4)==[1,2] and rotate([],3)==[]"),
    ("sum_digits", "n", "return sum(int(c) for c in str(n))", "return sum(int(c) for c in str(abs(n)))", "sum_digits(123)==6 and sum_digits(-45)==9"),
    ("gcd", "a, b", "while b:\n        a, b = b, a - b\n    return a", "while b:\n        a, b = b, a % b\n    return abs(a)", "gcd(12,18)==6 and gcd(7,0)==7 and gcd(-4,6)==2"),
    ("pairwise_diff", "xs", "return [xs[i] - xs[i+1] for i in range(len(xs))]", "return [xs[i+1] - xs[i] for i in range(len(xs) - 1)]", "pairwise_diff([1,4,9])==[3,5] and pairwise_diff([2])==[]"),
    ("capitalize_words", "s", "return s.capitalize()", "return ' '.join(w[:1].upper() + w[1:] for w in s.split(' '))", "capitalize_words('hello big world')=='Hello Big World'"),
    ("count_words", "s", "return len(s.split(' '))", "return len(s.split())", "count_words('  a b  c ')==3 and count_words('')==0"),
]
CC = [  # module, function, spec, reference body, test
    ("stats_util", "spread", "spread(xs) returning max(xs)-min(xs), or 0 for an empty list", "if not xs:\n        return 0\n    return max(xs) - min(xs)", "spread([3,9,4])==6 and spread([])==0"),
    ("text_util", "initials", "initials(name) returning the upper-case first letters of each word joined with dots, e.g. 'ada lovelace' -> 'A.L'", "return '.'.join(w[0].upper() for w in name.split())", "initials('ada lovelace')=='A.L' and initials('x')=='X'"),
    ("grid_util", "transpose", "transpose(rows) returning the transposed list of lists", "if not rows:\n        return []\n    return [list(r) for r in zip(*rows)]", "transpose([[1,2],[3,4]])==[[1,3],[2,4]] and transpose([])==[]"),
    ("seq_util", "collatz_steps", "collatz_steps(n) returning the number of steps for n>=1 to reach 1 (n/2 if even else 3n+1)", "steps = 0\n    while n != 1:\n        n = n // 2 if n % 2 == 0 else 3 * n + 1\n        steps += 1\n    return steps", "collatz_steps(1)==0 and collatz_steps(6)==8"),
    ("bank_util", "apply_ops", "apply_ops(balance, ops) where ops is a list of ('deposit'|'withdraw', amount); withdrawals that would overdraw are skipped; return the final balance", "for kind, amt in ops:\n        if kind == 'deposit':\n            balance += amt\n        elif kind == 'withdraw' and amt <= balance:\n            balance -= amt\n    return balance", "apply_ops(10,[('withdraw',20),('deposit',5),('withdraw',12)])==3"),
    ("freq_util", "top_char", "top_char(s) returning the most frequent character, ties broken by earliest occurrence; '' for empty input", "if not s:\n        return ''\n    counts = {}\n    for c in s:\n        counts[c] = counts.get(c, 0) + 1\n    best = max(counts.values())\n    for c in s:\n        if counts[c] == best:\n            return c", "top_char('abbca')=='a' and top_char('')==''"),
    ("range_util", "merge_ranges", "merge_ranges(rs) merging overlapping [start,end] pairs, sorted by start", "out = []\n    for s, e in sorted(rs):\n        if out and s <= out[-1][1]:\n            out[-1][1] = max(out[-1][1], e)\n        else:\n            out.append([s, e])\n    return out", "merge_ranges([[5,6],[1,3],[2,4]])==[[1,4],[5,6]] and merge_ranges([])==[]"),
    ("roman_util", "to_roman", "to_roman(n) converting 1..3999 to a Roman numeral", "vals = [(1000,'M'),(900,'CM'),(500,'D'),(400,'CD'),(100,'C'),(90,'XC'),(50,'L'),(40,'XL'),(10,'X'),(9,'IX'),(5,'V'),(4,'IV'),(1,'I')]\n    out = ''\n    for v, r in vals:\n        while n >= v:\n            out += r\n            n -= v\n    return out", "to_roman(1994)=='MCMXCIV' and to_roman(4)=='IV'"),
    ("matrix_util", "diag_sum", "diag_sum(m) returning the sum of the main diagonal of a square matrix", "total = 0\n    for i in range(len(m)):\n        total += m[i][i]\n    return total", "diag_sum([[1,2],[3,4]])==5 and diag_sum([])==0"),
    ("parse_util", "parse_kv", "parse_kv(s) parsing 'a=1;b=2' into {'a': '1', 'b': '2'}, ignoring empty segments", "out = {}\n    for part in s.split(';'):\n        if '=' in part:\n            k, v = part.split('=', 1)\n            out[k.strip()] = v.strip()\n    return out", "parse_kv('a=1;b=2;')=={'a':'1','b':'2'} and parse_kv('')=={}"),
    ("date_util", "is_leap", "is_leap(y) returning True for Gregorian leap years", "if y % 400 == 0:\n        return True\n    if y % 100 == 0:\n        return False\n    return y % 4 == 0", "is_leap(2000) and not is_leap(1900) and is_leap(2024)"),
    ("list_util", "chunk_sum", "chunk_sum(xs, n) returning the sums of consecutive chunks of size n (last chunk may be shorter)", "out = []\n    for i in range(0, len(xs), n):\n        out.append(sum(xs[i:i + n]))\n    return out", "chunk_sum([1,2,3,4,5],2)==[3,7,5]"),
]
CE = [  # function whose source must contain literal escape sequences
    ("tsv_row", "tsv_row(a, b) returning a and b joined by a tab character", "return a + '\\t' + b", "tsv_row('x','y')=='x\\ty'"),
    ("two_lines", "two_lines(a, b) returning a and b separated by a newline character", "return a + '\\n' + b", "two_lines('x','y')=='x\\ny'"),
    ("quote_wrap", "quote_wrap(s) returning s wrapped in double quotes", "return '\"' + s + '\"'", "quote_wrap('a')=='\"a\"'"),
    ("win_path", "win_path(parts) joining parts with a backslash", "return '\\\\'.join(parts)", "win_path(['C:','x'])=='C:\\\\x'"),
]


def cf_tasks(rng):
    out, refs = [], {}
    for i, (name, args, bug, fix, test) in enumerate(rng.sample(CF, 10)):
        tid = "h_cf%02d" % i
        mod = "lib_%s" % name
        out.append({"id": tid, "domain": "software-engineering", "family": "code_fix", "difficulty": "medium",
                    "instruction": "Read %s.py and fix %s(%s); keep the function name and signature. You may use run_python to test." % (mod, name, args),
                    "initial_files": {mod + ".py": "def %s(%s):\n    %s\n" % (name, args, bug)},
                    "verifier": {"kind": "python_test", "code": "from %s import %s\nassert %s\nprint('OK')" % (mod, name, test)}})
        refs[tid] = {mod + ".py": "def %s(%s):\n    %s\n" % (name, args, fix)}
    return out, refs


def cc_tasks(rng):
    out, refs = [], {}
    for i, (mod, fn, spec, body, test) in enumerate(rng.sample(CC, 10)):
        tid = "h_cc%02d" % i
        arg = spec.split("(", 1)[1].split(")", 1)[0]
        out.append({"id": tid, "domain": "software-engineering", "family": "code_create_multiline", "difficulty": "medium",
                    "instruction": "Create %s.py defining %s. Use normal multi-line Python formatting." % (mod, spec),
                    "initial_files": {}, "verifier": {"kind": "python_test", "code": "from %s import %s\nassert %s\nprint('OK')" % (mod, fn, test)}})
        refs[tid] = {mod + ".py": "def %s(%s):\n    %s\n" % (fn, arg, body)}
    return out, refs


def ce_tasks(rng):
    out, refs = [], {}
    for i, (fn, spec, body, test) in enumerate(CE):
        tid = "h_ce%02d" % i
        arg = spec.split("(", 1)[1].split(")", 1)[0]
        out.append({"id": tid, "domain": "software-engineering", "family": "code_literal_escapes", "difficulty": "hard",
                    "instruction": "Create escapes_%d.py defining %s." % (i, spec),
                    "initial_files": {}, "verifier": {"kind": "python_test", "code": "from escapes_%d import %s\nassert %s\nprint('OK')" % (i, fn, test)}})
        refs[tid] = {"escapes_%d.py" % i: "def %s(%s):\n    %s\n" % (fn, arg, body)}
    return out, refs


def dp_tasks(rng):
    out, refs = [], {}
    names = ["Ana", "Bo", "Cy", "Di", "Ed"]
    for i in range(8):
        rows = [(j + 1, rng.choice(names), rng.randint(1, 40)) for j in range(rng.randint(5, 8))]
        csv = "id,name,qty\n" + "".join("%d,%s,%d\n" % r for r in rows)
        kind = i % 4
        tid = "h_dp%02d" % i
        if kind == 0:
            exp = {"total_qty": sum(r[2] for r in rows)}
            instr = "Read orders.csv and write result.json with key total_qty (integer sum of qty)."
        elif kind == 1:
            agg = {}
            for _, n, q in rows:
                agg[n] = agg.get(n, 0) + q
            exp = {"by_name": dict(sorted(agg.items()))}
            instr = "Read orders.csv and write result.json with key by_name mapping each name to its summed qty."
        elif kind == 2:
            exp = {"max_id": max(rows, key=lambda r: (r[2], -r[0]))[0]}
            instr = "Read orders.csv and write result.json with key max_id: the id of the row with the largest qty (smallest id on ties)."
        else:
            exp = {"names": sorted({r[1] for r in rows})}
            instr = "Read orders.csv and write result.json with key names: the distinct names sorted ascending."
        out.append({"id": tid, "domain": "data-processing", "family": "data", "difficulty": "medium", "instruction": instr,
                    "initial_files": {"orders.csv": csv}, "verifier": {"kind": "json_subset", "path": "result.json", "expected": exp}})
        refs[tid] = {"result.json": json.dumps(exp)}
    return out, refs


LOOKUP = {"type": "function", "function": {"name": "lookup_record", "description": "Look up a record by key.",
          "parameters": {"type": "object", "properties": {"key": {"type": "string"}}, "required": ["key"], "additionalProperties": False}}}


def tc_tasks(rng, base_tools):
    out, refs = [], {}
    for i in range(8):
        tid = "h_tc%02d" % i
        keys = ["R%03d" % rng.randint(100, 999) for _ in range(2)]
        data = {k: {"value": rng.randint(10, 99)} for k in keys}
        if i % 2 == 0:
            k = keys[0]
            instr = "Call lookup_record with key %s, then write answer.json with {\"value\": <the returned value>}. Do not guess." % k
            exp = {"value": data[k]["value"]}
            first = {"name": "lookup_record", "arguments": {"key": k}}
        else:
            instr = "Look up keys %s and %s with lookup_record, then write answer.json with {\"sum\": <sum of both values>}. Do not guess." % tuple(keys)
            exp = {"sum": data[keys[0]]["value"] + data[keys[1]]["value"]}
            first = {"name": "lookup_record", "arguments": {"key": keys[0]}}
        out.append({"id": tid, "domain": "complex-tool-calling", "family": "tool_calling", "difficulty": "medium", "instruction": instr,
                    "initial_files": {}, "tools": base_tools + [LOOKUP], "tool_data": {"lookup_record": data},
                    "expected_first_tool": first, "verifier": {"kind": "json_subset", "path": "answer.json", "expected": exp}})
        refs[tid] = {"answer.json": json.dumps(exp)}
    return out, refs


def lr_tasks(rng):
    out, refs = [], {}
    for i in range(8):
        tid = "h_lr%02d" % i
        n = rng.randint(300, 600)
        needle_line = rng.randint(50, n - 10)
        code = "%s-%04d" % (rng.choice(["ALPHA", "BRAVO", "DELTA"]), rng.randint(0, 9999))
        lines = ["event %04d status=ok latency=%dms" % (j, rng.randint(1, 90)) for j in range(n)]
        lines[needle_line] = "event %04d status=error code=%s" % (needle_line, code)
        out.append({"id": tid, "domain": "long-context", "family": "long_context", "difficulty": "medium",
                    "instruction": "Read service.log, find the only line with status=error, and write answer.json with key code set to its code value (the text after code=).",
                    "initial_files": {"service.log": "\n".join(lines) + "\n"},
                    "verifier": {"kind": "json_subset", "path": "answer.json", "expected": {"code": code}}})
        refs[tid] = {"answer.json": json.dumps({"code": code})}
    return out, refs


def build(base_tools):
    rng = random.Random(SEED)
    tasks, refs = [], {}
    for fn in (cf_tasks, cc_tasks, ce_tasks, dp_tasks, lr_tasks):
        t, r = fn(rng)
        tasks += t
        refs.update(r)
    t, r = tc_tasks(rng, base_tools)
    tasks += t
    refs.update(r)
    for t in tasks:
        t.setdefault("tools", [])
        t.setdefault("tool_data", {})
        t.setdefault("expected_first_tool", None)
        t.update({"execution_block": True, "execution_budget": dict(BUDGET), "timeout_seconds": 120, "reset": "fresh temporary workspace"})
    return tasks, refs


def main():
    out, refout = sys.argv[1], sys.argv[2]
    here = Path(__file__).resolve().parent
    sys.path.insert(0, str(here))
    import runner  # the live runner: identical tool definitions and verifiers
    tasks, refs = build(runner.TOOLS)
    body = {"version": "phase13.7-sealed-holdout", "seed": SEED, "task_count": len(tasks),
            "families": {f: sum(1 for t in tasks if t["family"] == f) for f in sorted({t["family"] for t in tasks})},
            "note": "Sealed holdout generated after Phase 13.7 mechanisms were frozen. Do not tune on it.",
            "tools": runner.TOOLS, "tasks": tasks}
    canon = json.dumps(body, sort_keys=True, separators=(",", ":")).encode()
    body["manifest_sha256"] = hashlib.sha256(canon).hexdigest()
    Path(out).write_text(json.dumps(body, indent=1, sort_keys=True))
    Path(refout).write_text(json.dumps(refs, indent=1, sort_keys=True))
    print(json.dumps({"tasks": len(tasks), "families": body["families"], "manifest_sha256": body["manifest_sha256"]}))
    if "--validate" in sys.argv:
        root = tempfile.mkdtemp(prefix="p137-holdout-check-")
        bad = []
        for t in tasks:
            for label, files, want in (("reference", refs[t["id"]], True), ("initial", {}, False)):
                ws = tempfile.mkdtemp(dir=root)
                for rel, content in {**t["initial_files"], **files}.items():
                    Path(ws, rel).write_text(content)
                ok, reason, _ = runner.verify(t, ws)
                if ok != want:
                    bad.append((t["id"], label, reason[:200]))
        shutil.rmtree(root, ignore_errors=True)
        print(json.dumps({"validated": len(tasks), "problems": bad}))
        if bad:
            sys.exit(1)


if __name__ == "__main__":
    main()
