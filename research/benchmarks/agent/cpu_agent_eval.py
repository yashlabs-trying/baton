#!/usr/bin/env python3
"""Capability-limited live agent evaluation against the Baton gateway.

This is NOT the 50-task GPU benchmark. It exercises the real protocol stack
(real model generation, gateway rendering/parsing/validation, tool execution,
verifiers) on a 0.5B CPU model. Failures are expected and attributed to model
capability, not hidden.

Run with the gateway + llama.cpp server already running:
  BATON_URL=http://127.0.0.1:8090 BATON_TOKEN=testtoken python3 research/benchmarks/agent/cpu_agent_eval.py
"""
import json
import os
import shutil
import subprocess
import sys
import time
import urllib.error
import urllib.request

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
OUT = os.path.join(ROOT, "reports", "phase1", "LIVE_CPU_AGENT_RESULTS.json")

TOOLS = [
    {"type": "function", "function": {
        "name": "read_file", "description": "Read a text file",
        "parameters": {"type": "object", "properties": {"path": {"type": "string"}},
                       "required": ["path"], "additionalProperties": False}}},
    {"type": "function", "function": {
        "name": "write_file", "description": "Create or overwrite a text file with full content",
        "parameters": {"type": "object", "properties": {"path": {"type": "string"}, "content": {"type": "string"}},
                       "required": ["path", "content"], "additionalProperties": False}}},
]

SYSTEM = ("You are a coding agent. Use read_file and write_file. "
          "When you have finished the task, reply with a short final message and no tool calls.")

def sh(cmd, cwd):
    return subprocess.run(cmd, cwd=cwd, shell=True, capture_output=True, text=True, timeout=30)

def run_py(code, cwd):
    p = sh(f"python3 -c {json.dumps(code)}", cwd)
    return p.returncode

TASKS = [
    {
        "id": "create-hello", "prompt": 'Create hello.py containing exactly print("hello").',
        "setup": lambda d: None,
        "verify": lambda d: sh("python3 hello.py", d).stdout.strip() == "hello",
    },
    {
        "id": "fix-add", "prompt": "Fix mathx.py so add(2, 3) returns 5. Read it first.",
        "setup": lambda d: open(os.path.join(d, "mathx.py"), "w").write("def add(a, b):\n    return a - b\n"),
        "verify": lambda d: run_py("import sys; sys.path.insert(0,'.'); import mathx; assert mathx.add(2,3)==5", d) == 0,
    },
    {
        "id": "add-function", "prompt": "Add a function two() that returns 2 to m.py, keeping one().",
        "setup": lambda d: open(os.path.join(d, "m.py"), "w").write("def one():\n    return 1\n"),
        "verify": lambda d: run_py("import sys; sys.path.insert(0,'.'); import m; assert m.one()==1 and m.two()==2", d) == 0,
    },
    {
        "id": "config-flag", "prompt": "Set debug to true in config.ini. Keep the same key name.",
        "setup": lambda d: open(os.path.join(d, "config.ini"), "w").write("debug=false\n"),
        "verify": lambda d: "debug=true" in open(os.path.join(d, "config.ini")).read().replace(" ", ""),
    },
    {
        "id": "create-json", "prompt": 'Create data.json with exactly the JSON object {"ok": true}.',
        "setup": lambda d: None,
        "verify": lambda d: json.load(open(os.path.join(d, "data.json"))) == {"ok": True},
    },
    {
        "id": "fix-mul", "prompt": "Fix mul in calc.py so mul(3, 4) returns 12. Read it first.",
        "setup": lambda d: open(os.path.join(d, "calc.py"), "w").write("def mul(a, b):\n    return a + b\n"),
        "verify": lambda d: run_py("import sys; sys.path.insert(0,'.'); import calc; assert calc.mul(3,4)==12", d) == 0,
    },
    {
        "id": "rename-var", "prompt": "Rename the variable old_name to new_name in x.py, changing nothing else.",
        "setup": lambda d: open(os.path.join(d, "x.py"), "w").write("old_name = 5\n"),
        "verify": lambda d: open(os.path.join(d, "x.py")).read().strip() == "new_name = 5",
    },
    {
        "id": "create-readme", "prompt": "Create README.md containing exactly hello world.",
        "setup": lambda d: None,
        "verify": lambda d: open(os.path.join(d, "README.md")).read().strip() == "hello world",
    },
    {
        "id": "fix-syntax", "prompt": "Fix the syntax error in broken.py. Read it first.",
        "setup": lambda d: open(os.path.join(d, "broken.py"), "w").write("def f(:\n    pass\n"),
        "verify": lambda d: run_py("import ast; ast.parse(open('broken.py').read())", d) == 0,
    },
    {
        "id": "two-files", "prompt": "Create a.txt containing A and b.txt containing B.",
        "setup": lambda d: None,
        "verify": lambda d: open(os.path.join(d, "a.txt")).read().strip() == "A" and open(os.path.join(d, "b.txt")).read().strip() == "B",
    },
]

def post(url, token, body, timeout=300):
    req = urllib.request.Request(url + "/v1/chat/completions", data=json.dumps(body).encode(),
                                 headers={"Content-Type": "application/json", "Authorization": "Bearer " + token})
    try:
        with urllib.request.urlopen(req, timeout=timeout) as r:
            return r.status, json.loads(r.read().decode())
    except urllib.error.HTTPError as e:
        try:
            payload = json.loads(e.read().decode())
        except Exception:
            payload = {"error": {"message": "http error"}}
        return e.code, payload

def safe_path(root, path):
    p = os.path.abspath(os.path.join(root, path))
    if not p.startswith(os.path.abspath(root) + os.sep) and p != os.path.abspath(root):
        raise ValueError("path escapes sandbox: " + path)
    return p

def exec_tool(root, name, args):
    if name == "read_file":
        try:
            with open(safe_path(root, args["path"]), encoding="utf-8", errors="replace") as f:
                return f.read()[:4000]
        except Exception as e:
            return "ERROR: " + str(e)
    if name == "write_file":
        try:
            p = safe_path(root, args["path"])
            os.makedirs(os.path.dirname(p), exist_ok=True) if os.path.dirname(p) else None
            with open(p, "w", encoding="utf-8") as f:
                f.write(args.get("content", ""))
            return "OK: wrote " + args["path"]
        except Exception as e:
            return "ERROR: " + str(e)
    return "ERROR: unknown tool " + name

def run_task(task, url, token, workroot):
    d = os.path.join(workroot, task["id"])
    shutil.rmtree(d, ignore_errors=True)
    os.makedirs(d, exist_ok=True)
    task["setup"](d)
    messages = [{"role": "system", "content": SYSTEM},
                {"role": "user", "content": task["prompt"]}]
    stats = {"task": task["id"], "turns": 0, "tool_calls": 0, "protocol_errors": 0,
             "gateway_errors": [], "latency_ms": [], "chars": 0, "tool_names": []}
    success = False
    for turn in range(4):
        stats["turns"] += 1
        body = {
            "model": "qwen2.5-0.5b-instruct",
            "messages": messages,
            "tools": TOOLS,
            "tool_choice": "auto",
            "temperature": 0.1,
            "max_tokens": 200,
            "stream": False,
        }
        t0 = time.time()
        status, resp = post(url, token, body)
        stats["latency_ms"].append(int((time.time() - t0) * 1000))
        if status != 200:
            stats["gateway_errors"].append(resp.get("error", {}))
            break
        try:
            msg = resp["choices"][0]["message"]
        except Exception:
            stats["gateway_errors"].append({"message": "malformed response"})
            break
        content = msg.get("content") or ""
        stats["chars"] += len(content)
        calls = msg.get("tool_calls") or []
        if calls:
            messages.append({"role": "assistant", "content": content or None, "tool_calls": calls})
            for call in calls:
                stats["tool_calls"] += 1
                name = call["function"]["name"]
                stats["tool_names"].append(name)
                try:
                    args = json.loads(call["function"]["arguments"])
                except Exception:
                    stats["protocol_errors"] += 1
                    messages.append({"role": "tool", "tool_call_id": call["id"], "content": "ERROR: invalid JSON arguments"})
                    continue
                if not isinstance(args, dict):
                    stats["protocol_errors"] += 1
                    messages.append({"role": "tool", "tool_call_id": call["id"], "content": "ERROR: arguments must be an object"})
                    continue
                result = exec_tool(d, name, args)
                messages.append({"role": "tool", "tool_call_id": call["id"], "content": result})
            continue
        messages.append({"role": "assistant", "content": content})
        break
    try:
        success = bool(task["verify"](d))
    except Exception as e:
        stats["verify_error"] = str(e)
        success = False
    stats["success"] = success
    return stats

def main():
    url = os.environ.get("BATON_URL", "http://127.0.0.1:8090").rstrip("/")
    token = os.environ.get("BATON_TOKEN", "testtoken")
    workroot = os.path.join(ROOT, "tests", "live", "work")
    os.makedirs(workroot, exist_ok=True)
    print("health:", urllib.request.urlopen(url + "/healthz", timeout=5).status)
    results = []
    for task in TASKS:
        try:
            st = run_task(task, url, token, workroot)
        except Exception as e:
            st = {"task": task["id"], "success": False, "exception": str(e), "turns": 0, "tool_calls": 0,
                  "protocol_errors": 0, "gateway_errors": [], "latency_ms": [], "chars": 0}
        print(json.dumps(st))
        results.append(st)
    total = len(results)
    ok = sum(1 for r in results if r.get("success"))
    summary = {
        "model": "Qwen2.5-0.5B-Instruct Q4_K_M (CPU, llama.cpp)",
        "backend": "llama.cpp raw completions via Baton gateway",
        "tasks": total,
        "success": ok,
        "success_rate": ok / total if total else 0,
        "turns": sum(r.get("turns", 0) for r in results),
        "tool_calls": sum(r.get("tool_calls", 0) for r in results),
        "protocol_errors": sum(r.get("protocol_errors", 0) for r in results),
        "gateway_errors": sum(len(r.get("gateway_errors", [])) for r in results),
        "mean_latency_ms": (sum(sum(r.get("latency_ms", [])) for r in results) /
                            max(1, sum(len(r.get("latency_ms", [])) for r in results))),
        "note": "Capability-limited CPU evaluation; not the 50-task GPU benchmark. Token usage is unavailable on this backend path.",
        "results": results,
    }
    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", encoding="utf-8") as f:
        json.dump(summary, f, indent=2, ensure_ascii=False)
        f.write("\n")
    print(json.dumps({k: v for k, v in summary.items() if k != "results"}, indent=2))

if __name__ == "__main__":
    main()
