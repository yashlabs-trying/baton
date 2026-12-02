#!/usr/bin/env python3
"""Generate a fresh Qualification 3 task partition (160) for later GPU use.\n\nNo GPU was activated. This manifest is not sealed; the championship partition\nmust remain separate.\n"""
import json
import random
from pathlib import Path

SEED = 20261202
OUT = Path(__file__).resolve().parents[2] / "reports/qualification3/q3_gpu_manifest.json"
TOOLS = [
    {"type": "function", "function": {"name": "read_file", "description": "Read a UTF-8 text file.",
      "parameters": {"type": "object", "properties": {"path": {"type": "string"}},
                     "required": ["path"], "additionalProperties": False}}},
    {"type": "function", "function": {"name": "write_file", "description": "Create or overwrite a UTF-8 text file.",
      "parameters": {"type": "object", "properties": {"path": {"type": "string"}, "content": {"type": "string"}},
                     "required": ["path", "content"], "additionalProperties": False}}},
    {"type": "function", "function": {"name": "list_files", "description": "List file paths.",
      "parameters": {"type": "object", "properties": {}, "additionalProperties": False}}},
]


def task(tid, domain, difficulty, files, instruction, verifier, max_turns=5):
    return {
        "id": tid, "domain": domain, "difficulty": difficulty, "initial_files": files,
        "instruction": instruction, "tools": ["read_file", "write_file", "list_files"],
        "allowed_actions": ["read_file", "write_file", "list_files"],
        "execution_budget": {"max_turns": max_turns, "max_tokens": 1024},
        "verifier": verifier, "success_criteria": verifier["kind"],
        "timeout_seconds": 90, "reset": "fresh temporary workspace",
    }


def main():
    rng = random.Random(SEED)
    tasks = []
    n = 0

    def name(prefix):
        nonlocal n
        n += 1
        return "q3_%s_%03d" % (prefix, n)

    # 50 create/add coding
    for i in range(25):
        fn = name("create"); path = fn + ".py"; val = rng.randint(10, 999)
        tasks.append(task(fn, "coding", "easy", {},
                          "Create %s containing function %s() that returns %d." % (path, fn, val),
                          {"kind": "file_function", "path": path, "functions": {fn: val}}))
    for i in range(25):
        fn = name("add"); ex = "base_%d" % i; val = rng.randint(10, 999); path = fn + ".py"
        tasks.append(task(fn, "coding", "medium", {path: "def %s():\n    return 1\n" % ex},
                          "Read %s and add function %s() returning %d. Preserve the existing function." % (path, fn, val),
                          {"kind": "file_function", "path": path, "functions": {ex: 1, fn: val}}, max_turns=6))
    # 30 fix/syntax
    for i in range(30):
        fn = name("fix"); path = fn + ".py"; val = rng.randint(10, 99)
        tasks.append(task(fn, "coding", "medium", {path: "def %s()\n    return %d\n" % (fn, val)},
                          "Fix the syntax error in %s so %s() returns %d when imported." % (path, fn, val),
                          {"kind": "file_function", "path": path, "functions": {fn: val}}, max_turns=5))
    # 30 structured / config / data
    for i in range(15):
        fn = name("config"); path = fn + ".json"; val = rng.randint(100, 999)
        tasks.append(task(fn, "structured", "easy", {path: json.dumps({"name": fn, "value": 0, "enabled": False})},
                          "Set %s value to %d and enabled to true; keep name." % (path, val),
                          {"kind": "json_subset", "path": path, "expected": {"name": fn, "value": val, "enabled": True}}))
    for i in range(15):
        fn = name("data"); path = fn + ".json"; nums = [rng.randint(1, 20) for _ in range(6)]
        total = sum(nums); out = fn + "_result.json"
        tasks.append(task(fn, "structured", "medium", {path: json.dumps({"numbers": nums})},
                          "Read %s, sum numbers, write %s as {\"sum\": <sum>}." % (path, out),
                          {"kind": "json_subset", "path": out, "expected": {"sum": total}}, max_turns=6))
    # 30 multi-file / parallel / sequential
    for i in range(15):
        fn = name("parallel"); a, b = fn + "_a.txt", fn + "_b.txt"
        tasks.append(task(fn, "agent", "medium", {},
                          "Create %s containing %s and %s containing %s." % (a, fn, b, fn.upper()),
                          {"kind": "files_contain", "files": {a: [fn], b: [fn.upper()]}}, max_turns=6))
    for i in range(15):
        fn = name("sequential"); src, out = fn + "_src.json", fn + "_copy.json"; val = rng.randint(1000, 9999)
        tasks.append(task(fn, "agent", "medium", {src: json.dumps({"secret": val})},
                          "Read %s, then write %s with key copied equal to secret." % (src, out),
                          {"kind": "json_subset", "path": out, "expected": {"copied": val}}, max_turns=6))
    # 20 redesigned context (30 lines, explicit read then write)
    for i in range(20):
        fn = name("context"); path = fn + ".txt"; out = fn + "_count.json"
        lines = ["row-%02d %s" % (j, "x" * 20) for j in range(30)]
        tasks.append(task(fn, "context", "medium", {path: "\n".join(lines) + "\n"},
                          "Use read_file to read %s, count its lines, then use write_file to write %s as {\"lines\": <count>}." % (path, out),
                          {"kind": "json_subset", "path": out, "expected": {"lines": 30}}, max_turns=6))

    manifest = {
        "version": "qualification2", "frozen_at": "2026-12-01T00:00:00+05:30",
        "seed": SEED, "task_count": len(tasks), "tools": TOOLS, "tasks": tasks,
        "partition": "qualification2-dev-frozen",
        "note": "Fresh parameters; not the Qualification 1 tasks. Not independently sealed. Keep a separate championship partition.",
    }
    OUT.parent.mkdir(parents=True, exist_ok=True)
    OUT.write_text(json.dumps(manifest, indent=1), encoding="utf-8")
    print("wrote", OUT, "tasks", len(tasks))


if __name__ == "__main__":
    main()

