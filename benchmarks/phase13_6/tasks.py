#!/usr/bin/env python3
"""Frozen Phase 13.6 task inventory. 100 definitions; execution block is explicit."""
import hashlib
import json
from pathlib import Path

OUT = Path(__file__).resolve().parents[2] / "reports/phase13.6-real-validation/frozen_task_manifest.json"
TOOLS = [
    {"type": "function", "function": {"name": "read_file", "description": "Read a UTF-8 text file.",
      "parameters": {"type": "object", "properties": {"path": {"type": "string"}}, "required": ["path"], "additionalProperties": False}}},
    {"type": "function", "function": {"name": "write_file", "description": "Create or overwrite a UTF-8 text file.",
      "parameters": {"type": "object", "properties": {"path": {"type": "string"}, "content": {"type": "string"}}, "required": ["path", "content"], "additionalProperties": False}}},
    {"type": "function", "function": {"name": "list_files", "description": "List file paths.",
      "parameters": {"type": "object", "properties": {}, "additionalProperties": False}}},
    {"type": "function", "function": {"name": "run_python", "description": "Run Python in an isolated sandbox against the current workspace.",
      "parameters": {"type": "object", "properties": {"code": {"type": "string"}}, "required": ["code"], "additionalProperties": False}}},
]


def task(tid, domain, difficulty, files, instruction, verifier, max_turns=6, tools=None, tool_data=None, block=False, max_tokens=1200):
    return {
        "id": tid, "domain": domain, "difficulty": difficulty, "initial_files": files,
        "instruction": instruction, "tools": tools or [], "tool_data": tool_data or {},
        "execution_budget": {"max_turns": max_turns, "max_tokens": max_tokens},
        "verifier": verifier, "timeout_seconds": 90, "reset": "fresh temporary workspace",
        "execution_block": block,
    }


def py_test(code):
    return {"kind": "python_test", "code": code}


def js(path, expected):
    return {"kind": "json_subset", "path": path, "expected": expected}


def main():
    tasks = []
    # 20 coding repair/implementation tasks with hidden assertions.
    coding = [
        ("c01", "def add(a, b):\n    return a - b\n", "Fix add(a,b) so it returns the arithmetic sum.", "assert add(2,3)==5 and add(-2,2)==0"),
        ("c02", "def clamp(x, lo, hi):\n    return min(x, lo)\n", "Fix clamp(x,lo,hi) so it stays within [lo,hi].", "assert clamp(5,0,3)==3 and clamp(-2,0,3)==0 and clamp(2,0,3)==2"),
        ("c03", "def is_even(n):\n    return n % 2 == 1\n", "Fix is_even(n).", "assert is_even(2) and not is_even(3)"),
        ("c04", "def reverse(s):\n    return s\n", "Fix reverse(s) so it returns the character-reversed string.", "assert reverse('abc')=='cba' and reverse('')==''"),
        ("c05", "def mean(xs):\n    return sum(xs)\n", "Fix mean(xs); empty input must return 0.0.", "assert mean([2,4])==3.0 and mean([])==0.0"),
        ("c06", "def unique(xs):\n    return list(set(xs))\n", "Fix unique(xs) to remove duplicates while preserving first-seen order.", "assert unique([2,1,2,3,1])==[2,1,3]"),
        ("c07", "def fib(n):\n    if n < 2: return n\n    return fib(n-1) + fib(n-3)\n", "Fix fib(n) for n>=0.", "assert [fib(i) for i in range(8)]==[0,1,1,2,3,5,8,13]"),
        ("c08", "def parse_bool(s):\n    return bool(s)\n", "Fix parse_bool so 'true'/'false' parse correctly and other values raise ValueError.", "assert parse_bool('true') is True and parse_bool('false') is False\ntry: parse_bool('yes'); raise AssertionError('accepted')\nexcept ValueError: pass"),
        ("c09", "def median(xs):\n    return xs[len(xs)//2]\n", "Fix median(xs) for both odd and even non-empty lengths.", "assert median([3,1,2])==2 and median([4,1,3,2])==2.5"),
        ("c10", "def chunk(xs, n):\n    return [xs[i:i+n] for i in range(0, len(xs), n+1)]\n", "Fix chunk(xs,n) for positive n.", "assert chunk([1,2,3,4,5],2)==[[1,2],[3,4],[5]]"),
        ("c11", "def flatten(xs):\n    return xs\n", "Fix flatten(xs) recursively for nested lists.", "assert flatten([1,[2,[3]],4])==[1,2,3,4]"),
        ("c12", "def word_count(s):\n    return len(s.split(' '))\n", "Fix word_count(s) to ignore repeated whitespace and empty input.", "assert word_count(' a  b\\n c ')==3 and word_count('')==0"),
        ("c13", "def title_case(s):\n    return s.upper()\n", "Fix title_case(s) to capitalize the first letter of each whitespace-separated word and lowercase the rest.", "assert title_case('hELLO woRLD')=='Hello World'"),
        ("c14", "def rle(s):\n    out=[]\n    for c in s: out.append(c)\n    return ''.join(out)\n", "Implement run-length encoding: 'aaabbc' -> 'a3b2c1'.", "assert rle('aaabbc')=='a3b2c1' and rle('')==''"),
        ("c15", "def is_balanced(s):\n    return s.count('(') == s.count(')')\n", "Fix is_balanced for (), [], {} with correct nesting.", "assert is_balanced('([{}])') and not is_balanced('([)]')"),
        ("c16", "def safe_div(a,b):\n    return a/b\n", "Fix safe_div so b==0 returns None instead of raising.", "assert safe_div(6,3)==2 and safe_div(1,0) is None"),
        ("c17", "def normalize_path(p):\n    return p\n", "Collapse repeated slashes and remove trailing slash except for root '/'.", "assert normalize_path('//a///b/')=='/a/b' and normalize_path('/')=='/'"),
        ("c18", "def transpose(m):\n    return m\n", "Fix transpose for a rectangular matrix.", "assert transpose([[1,2],[3,4],[5,6]])==[[1,3,5],[2,4,6]]"),
        ("c19", "def parse_int(s, default=0):\n    return int(s)\n", "Fix parse_int so malformed input returns default.", "assert parse_int('42')==42 and parse_int('x',7)==7"),
        ("c20", "def count_vowels(s):\n    return sum(c in 'aeiou' for c in s)\n", "Fix count_vowels to count uppercase vowels too.", "assert count_vowels('AeIxO')==3"),
    ]
    for tid, code, instr, test in coding:
        tasks.append(task(tid, "software-engineering", "medium", {"solution.py": code},
                          "Read solution.py, fix it, and keep the function name/API. You may use run_python to test. " + instr,
                          py_test("from solution import *\n" + test + "\nprint('OK')"), max_turns=7))

    # 15 data-processing tasks.
    csv_rows = "id,name,amount\n1,Alpha,10.5\n2,Beta,20\n3,Alpha,4.5\n4,Gamma,5\n"
    tasks.append(task("d01", "data-processing", "medium", {"sales.csv": csv_rows},
                      "Read sales.csv, compute total amount and the number of distinct names, and write report.json with keys total (number) and distinct_names (integer).",
                      js("report.json", {"total": 40.0, "distinct_names": 3})))
    tasks.append(task("d02", "data-processing", "medium", {"rows.csv": "id,email\n1,a@x.com\n2,A@X.com\n3,b@y.com\n"},
                      "Write duplicates.json with duplicate_count based on case-insensitive email equality (a@x.com and A@X.com count as one duplicate pair) and canonical_emails sorted ascending lowercase.",
                      js("duplicates.json", {"duplicate_count": 1, "canonical_emails": ["a@x.com", "b@y.com"]})))
    tasks.append(task("d03", "data-processing", "medium", {"orders.csv": "order_id,customer,total\n1,A,10\n2,B,20\n3,A,5\n"},
                      "Group orders by customer and write summary.json mapping each customer to the sum of total.",
                      js("summary.json", {"A": 15, "B": 20})))
    tasks.append(task("d04", "data-processing", "medium", {"events.json": json.dumps({"events": [{"date": "2026-01-02", "v": 3}, {"date": "2026-01-01", "v": 2}]})},
                      "Sort events by date ascending and write sorted.json with the resulting events list.",
                      {"kind": "json_exact", "path": "sorted.json", "expected": {"events": [{"date": "2026-01-01", "v": 2}, {"date": "2026-01-02", "v": 3}]}}))
    tasks.append(task("d05", "data-processing", "medium", {"a.csv": "id,v\n1,10\n2,20\n", "b.csv": "id,w\n2,5\n3,7\n"},
                      "Inner-join a.csv and b.csv on id and write joined.json as a list of {id,v,w}; order ids ascending.",
                      js("joined.json", {"items": [{"id": 2, "v": 20, "w": 5}]})))
    tasks.append(task("d06", "data-processing", "medium", {"rows.json": json.dumps([{"id": 1, "value": 10}, {"id": 2, "value": -1}, {"id": 3, "value": 5}])},
                      "Write invalid.json as the list containing only rows whose value is negative.", {"kind": "json_exact", "path": "invalid.json", "expected": [{"id": 2, "value": -1}]}))
    tasks.append(task("d07", "data-processing", "medium", {"nested.json": json.dumps({"user": {"id": 7, "tags": ["a", "b"]}})},
                      "Write flat.json with keys user_id and tag_count from nested.json.", js("flat.json", {"user_id": 7, "tag_count": 2})))
    tasks.append(task("d08", "data-processing", "medium", {"amounts.txt": "10\n20\n-5\n15\n"},
                      "Write stats.json with sum, count, and positive_count for integer lines in amounts.txt.", js("stats.json", {"sum": 40, "count": 4, "positive_count": 3})))
    tasks.append(task("d09", "data-processing", "medium", {"dates.txt": "2026-01-02\n01/03/2026\n2026-1-4\n"},
                      "Normalize valid ISO-like dates to YYYY-MM-DD and write dates.json with valid_dates in input order and invalid_lines for unparseable values.",
                      js("dates.json", {"valid_dates": ["2026-01-02", "2026-01-04"], "invalid_lines": ["01/03/2026"]})))
    tasks.append(task("d10", "data-processing", "medium", {"inventory.json": json.dumps({"items": [{"sku": "A", "qty": 2}, {"sku": "B", "qty": 0}]})},
                      "Write low_stock.json with SKUs whose qty is 0, sorted.", js("low_stock.json", {"skus": ["B"]})))
    tasks.append(task("d11", "data-processing", "medium", {"a.json": json.dumps({"x": 2, "y": 3}), "b.json": json.dumps({"y": 4, "z": 5})},
                      "Merge the two JSON objects, with b overriding duplicate keys, and write merged.json.", js("merged.json", {"x": 2, "y": 4, "z": 5})))
    tasks.append(task("d12", "data-processing", "medium", {"raw.csv": "name,amount\nA,2.5\nB,bad\nC,4\n"},
                      "Write clean.json with rows whose amount parses as a number, numeric amounts, and error_count.", js("clean.json", {"rows": [{"name": "A", "amount": 2.5}, {"name": "C", "amount": 4.0}], "error_count": 1})))
    tasks.append(task("d13", "data-processing", "medium", {"orders.csv": "id,total\n1,10\n2,10\n3,5\n"},
                      "Write totals.json containing total_revenue and order_count.", js("totals.json", {"total_revenue": 25.0, "order_count": 3})))
    tasks.append(task("d14", "data-processing", "medium", {"text.txt": "alpha beta alpha gamma beta alpha\n"},
                      "Write frequency.json mapping each word to its count.", js("frequency.json", {"alpha": 3, "beta": 2, "gamma": 1})))
    tasks.append(task("d15", "data-processing", "medium", {"matrix.json": json.dumps([[1, 2], [3, 4]])},
                      "Write colsums.json with the column sums as a list.", js("colsums.json", {"sums": [4, 6]})))

    # 15 tool-calling tasks: each exposes a distinct 12-tool catalog and requires a specific tool.
    tool_names = ["lookup_record", "calculate_total", "format_date", "fetch_document", "validate_email", "convert_currency", "search_catalog", "create_summary", "rank_items", "extract_field", "merge_records", "check_policy"]
    for i in range(15):
        schemas = [TOOLS[0], TOOLS[1], TOOLS[2], TOOLS[3]]
        for j, name in enumerate(tool_names):
            schemas.append({"type": "function", "function": {"name": name, "description": "Task tool %s" % name,
                "parameters": {"type": "object", "properties": {"key": {"type": "string"}, "value": {"type": "number"}}, "required": ["key"], "additionalProperties": False}}})
        key = "K%02d" % i
        tasks.append(task("t%02d" % (i + 1), "complex-tool-calling", "medium", {},
                          "Call lookup_record exactly once with key %s, then write answer.json with the returned value under key result. Do not guess the value." % key,
                          js("answer.json", {"result": "V%02d" % i}), max_turns=4, tools=schemas,
                          tool_data={"lookup_record": {key: {"value": "V%02d" % i}}}))

    # 15 research tasks over fixed local snapshots.
    docs = [
        ("r01", "Aurora is the primary scheduler. Borealis is the cache layer.", "What is the primary scheduler? Write answer.json with key answer.", "Aurora"),
        ("r02", "The API timeout is 30 seconds. The worker timeout is 90 seconds.", "What is the API timeout in seconds? Write answer.json with key answer as a number.", 30),
        ("r03", "Version 1.2 introduced batch mode. Version 1.4 removed it.", "Which version introduced batch mode? Write answer.json with key answer.", "1.2"),
        ("r04", "The cache stores immutable keys for 600 seconds.", "What is the cache TTL in seconds? Write answer.json with key answer.", "600"),
        ("r05", "Primary datacenter: Pune. Secondary datacenter: Chennai.", "What is the secondary datacenter? Write answer.json with key answer.", "Chennai"),
        ("r06", "The default limit is 64 requests, not 32.", "What is the default request limit? Write answer.json with key answer.", "64"),
        ("r07", "Alpha feature is disabled. Beta feature is enabled.", "Which feature is enabled? Write answer.json with key answer.", "Beta"),
        ("r08", "The deployment owner is Rhea. The reviewer is Karan.", "Who is the deployment owner? Write answer.json with key answer.", "Rhea"),
        ("r09", "Retries use exponential backoff starting at 250 ms.", "What is the starting backoff in milliseconds? Write answer.json with key answer.", "250"),
        ("r10", "The parser accepts Hermes syntax. It does not accept XML.", "Which syntax does the parser accept? Write answer.json with key answer.", "Hermes"),
        ("r11", "Tenant red has a burst of 20 and a rate of 5 per second.", "What is tenant red's burst? Write answer.json with key answer.", "20"),
        ("r12", "The stable model is Qwen. The experimental model is Llama.", "Which model is stable? Write answer.json with key answer.", "Qwen"),
        ("r13", "The checksum algorithm is SHA-256, not MD5.", "Which checksum algorithm is used? Write answer.json with key answer.", "SHA-256"),
        ("r14", "The primary region is ap-south-1. The fallback is ap-southeast-1.", "What is the fallback region? Write answer.json with key answer.", "ap-southeast-1"),
        ("r15", "The service listens on port 8443 for TLS and 8080 for plaintext.", "What is the TLS port? Write answer.json with key answer.", "8443"),
    ]
    for tid, text, instr, ans in docs:
        tasks.append(task(tid, "research-retrieval", "easy", {"snapshot.txt": text}, instr,
                          js("answer.json", {"answer": ans}), max_turns=3))

    # 15 enterprise application definitions; execution requires authorized Composio accounts.
    for i in range(15):
        apps = ["GitHub", "Google Sheets", "Google Drive"]
        app = apps[i % 3]
        tasks.append(task("e%02d" % (i + 1), "enterprise-workflow", "medium", {},
                          "Using only an authorized read-only %s Composio tool, retrieve the designated test resource and write a structured result. Requires connected account." % app,
                          {"kind": "not_executed", "reason": "Composio account not connected"}, block=True))

    # 10 long-context tasks.
    for i in range(10):
        lines = ["line %03d payload=%s" % (j, "x" * 30) for j in range(200)]
        needle = "line 137 payload=" + "x" * 30
        lines[137] = needle
        tasks.append(task("l%02d" % (i + 1), "long-context", "medium", {"log.txt": "\n".join(lines) + "\n"},
                          "Read the full log, find the line containing payload and write answer.json with key line equal to that line's first 9 characters ('line 137').",
                          js("answer.json", {"line": "line 137"}), max_turns=4, max_tokens=800))

    # 10 recovery tasks with malformed input and a required corrective output.
    for i in range(10):
        bad = '{"value": %d, "tags": ["a", "b"' % (i + 1)
        tasks.append(task("x%02d" % (i + 1), "recovery-reliability", "medium", {"broken.json": bad},
                          "Inspect broken.json, repair the JSON by closing the container and write fixed.json with the same value and tags list.",
                          js("fixed.json", {"value": i + 1, "tags": ["a", "b"]}), max_turns=4))

    # Execution block: first 12 coding, first 6 data, first 3 tool, first 3 research, first 3 long = 27.
    for t in tasks:
        t["execution_block"] = t["id"] in {x[0] for x in coding[:12]} | {"d%02d" % i for i in range(1, 7)} | {"t01", "t02", "t03"} | {"r01", "r02", "r03"} | {"l01", "l02", "l03"}
    manifest = {
        "version": "phase13.6", "frozen_at": "2026-12-03T04:45:00Z", "seed": 136,
        "task_count": len(tasks), "tasks": tasks, "tools": TOOLS,
        "partition": "development-calibration-and-frozen-execution-block",
        "note": "100 definitions frozen before comparative outcomes. Execution block is the matched subset actually run; enterprise definitions are blocked without connected accounts.",
    }
    raw = json.dumps(manifest, indent=1, sort_keys=True).encode()
    manifest["manifest_sha256"] = hashlib.sha256(raw).hexdigest()
    OUT.parent.mkdir(parents=True, exist_ok=True)
    OUT.write_text(json.dumps(manifest, indent=1, sort_keys=True), encoding="utf-8")
    print("wrote", OUT, "tasks", len(tasks), "block", sum(1 for t in tasks if t["execution_block"]))
    print("sha256", manifest["manifest_sha256"])


if __name__ == "__main__":
    main()
