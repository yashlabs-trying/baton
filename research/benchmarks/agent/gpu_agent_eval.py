#!/usr/bin/env python3
"""GPU agent evaluation: direct vLLM (conditions A/B) vs Baton gateway (F).

50 executable file-editing tasks. Each task is verified independently in a fresh
sandbox. The same tool schemas, system prompt, turn budget, and sampling are used
for every condition.

Usage:
  python3 research/benchmarks/agent/gpu_agent_eval.py \
    --base-url http://127.0.0.1:8000/v1 --model qwen2.5-0.5b-instruct \
    --condition A --out reports/phase1/GPU_A.json
"""
import argparse
import json
import os
import shutil
import subprocess
import sys
import time
import urllib.error
import urllib.request

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

TOOLS = [
    {"type": "function", "function": {
        "name": "read_file", "description": "Read a text file from the task directory",
        "parameters": {"type": "object", "properties": {"path": {"type": "string"}},
                       "required": ["path"], "additionalProperties": False}}},
    {"type": "function", "function": {
        "name": "write_file", "description": "Create or overwrite a text file with complete content",
        "parameters": {"type": "object", "properties": {"path": {"type": "string"}, "content": {"type": "string"}},
                       "required": ["path", "content"], "additionalProperties": False}}},
]

SYSTEM = ("You are a coding agent operating in a sandbox directory. "
          "Use read_file to inspect files and write_file to change them. "
          "When the task is complete, reply with a short final message and no tool calls.")

def make_tasks():
    tasks = []
    # 10 exact file creations.
    for i in range(10):
        name = f"f{i}.txt"
        content = f"value-{i * 7 + 3}"
        tasks.append({
            "id": f"create-{i}", "category": "create",
            "prompt": f"Create {name} whose entire content is exactly: {content}",
            "setup": lambda d: None,
            "verify": (lambda n, c: lambda d: open(os.path.join(d, n)).read() == c)(name, content),
        })
    # 10 fix-a-bug tasks.
    ops = [("add", "+"), ("sub", "-"), ("mul", "*"), ("div", "//"), ("mod", "%")]
    for i in range(10):
        op, sym = ops[i % len(ops)]
        target = i + 2
        arg = 3
        file = f"m{i}.py"
        prompt = (f"Read {file} and fix {op} so that {op}({target}, {arg}) returns the correct "
                  f"mathematical result. Keep the function name.")
        wrong = {"add": "-", "sub": "+", "mul": "+", "div": "*", "mod": "+"}[op]
        setup = (lambda f, opname, wrong: lambda d: open(os.path.join(d, f), "w").write(
            f"def {opname}(a, b):\n    return a {wrong} b\n"))(file, op, wrong)
        verify = (lambda f, opname, a, b, op: lambda d: subprocess.run(
            ["python3", "-c", f"import sys; sys.path.insert(0,'.'); import {f[:-3]} as m; "
                              f"assert m.{opname}({a},{b}) == ({a} {op} {b})"],
            cwd=d, capture_output=True).returncode == 0)(file, op, target, arg, sym)
        tasks.append({"id": f"fix-{i}", "category": "fix", "prompt": prompt, "setup": setup, "verify": verify})
    # 10 add-function tasks.
    for i in range(10):
        file = f"lib{i}.py"
        fn = f"value{i}"
        val = i * 11 + 5
        prompt = f"Read {file} and add a function {fn}() that returns {val}. Keep existing functions."
        def setup(d, file=file):
            open(os.path.join(d, file), "w").write("def base():\n    return 1\n")
        verify = (lambda f, fn, val: lambda d: subprocess.run(
            ["python3", "-c", f"import sys; sys.path.insert(0,'.'); import {f[:-3]} as m; "
                              f"assert m.base()==1 and m.{fn}()=={val}"],
            cwd=d, capture_output=True).returncode == 0)(file, fn, val)
        tasks.append({"id": f"addfn-{i}", "category": "addfn", "prompt": prompt, "setup": setup, "verify": verify})
    # 10 config edits.
    for i in range(10):
        key = f"flag{i}"
        file = f"cfg{i}.ini"
        prompt = f"Read {file} and set {key} to on. Preserve the other keys."
        def setup(d, file=file, key=key):
            open(os.path.join(d, file), "w").write(f"{key}=off\nother=keep\n")
        verify = (lambda f, k: lambda d: (
            any(line.strip() == f"{k}=on" for line in open(os.path.join(d, f)) if line.startswith(k + "="))
            and "other=keep" in open(os.path.join(d, f)).read()))(file, key)
        tasks.append({"id": f"cfg-{i}", "category": "config", "prompt": prompt, "setup": setup, "verify": verify})
    # 10 syntax fixes.
    for i in range(10):
        file = f"bad{i}.py"
        prompt = f"Read {file} and fix the syntax error so the file parses."
        def setup(d, file=file):
            open(os.path.join(d, file), "w").write(f"def f{i}(:\n    return {i}\n")
        verify = (lambda f: lambda d: subprocess.run(
            ["python3", "-c", f"import ast; ast.parse(open('{f}').read())"],
            cwd=d, capture_output=True).returncode == 0)(file)
        tasks.append({"id": f"syntax-{i}", "category": "syntax", "prompt": prompt, "setup": setup, "verify": verify})
    return tasks[:50]

def post(url, token, body, timeout=600):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    req = urllib.request.Request(url.rstrip("/") + "/chat/completions",
                                 data=json.dumps(body).encode(), headers=headers)
    try:
        with urllib.request.urlopen(req, timeout=timeout) as r:
            return r.status, json.loads(r.read().decode())
    except urllib.error.HTTPError as e:
        raw = e.read().decode(errors="replace")
        try:
            payload = json.loads(raw)
        except Exception:
            payload = {"error": {"message": raw[:1000], "code": f"http_{e.code}"}}
        return e.code, payload

def safe_path(root, path):
    p = os.path.abspath(os.path.join(root, path))
    if not (p == os.path.abspath(root) or p.startswith(os.path.abspath(root) + os.sep)):
        raise ValueError("path escapes sandbox")
    return p

def exec_tool(root, name, args):
    if name == "read_file":
        try:
            with open(safe_path(root, args["path"]), encoding="utf-8", errors="replace") as f:
                return f.read()[:8000]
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

def run_task(task, args, workroot, condition):
    d = os.path.join(workroot, task["id"])
    shutil.rmtree(d, ignore_errors=True)
    os.makedirs(d, exist_ok=True)
    task["setup"](d)
    messages = [{"role": "system", "content": SYSTEM}, {"role": "user", "content": task["prompt"]}]
    st = {"task": task["id"], "category": task["category"], "success": False, "turns": 0,
          "tool_calls": 0, "protocol_errors": [], "gateway_errors": [], "schema_errors": [],
          "latency_ms": [], "prompt_tokens": 0, "completion_tokens": 0, "finish_reasons": [],
          "transcript": [] if args.debug else None}
    for turn in range(args.max_turns):
        st["turns"] += 1
        body = {"model": args.model, "messages": messages, "tools": TOOLS,
                "temperature": args.temperature, "max_tokens": args.max_tokens, "stream": False}
        if args.seed is not None:
            body["seed"] = args.seed
        if args.trace_dir and "8000" in args.base_url:
            body["return_prompt_text"] = True
            body["return_token_ids"] = True
        if args.tool_choice == "required" and turn == 0:
            body["tool_choice"] = "required"
        else:
            body["tool_choice"] = "auto"
        t0 = time.time()
        status, resp = post(args.base_url, args.token, body)
        st["latency_ms"].append(int((time.time() - t0) * 1000))
        if args.trace_dir:
            trace_dir = os.path.join(args.trace_dir)
            os.makedirs(trace_dir, exist_ok=True)
            with open(os.path.join(trace_dir, f"{args.condition}-{task['id']}.jsonl"), "a", encoding="utf-8") as tf:
                tf.write(json.dumps({
                    "turn": turn, "status": status,
                    "request": {k: body[k] for k in ("model", "messages", "tools", "tool_choice", "temperature", "max_tokens", "seed") if k in body},
                    "response": resp,
                }, ensure_ascii=False) + "\n")
        if status != 200:
            st["gateway_errors"].append(resp.get("error", {}))
            break
        try:
            choice = resp["choices"][0]
            msg = choice["message"]
        except Exception:
            st["gateway_errors"].append({"message": "malformed response"})
            break
        if resp.get("usage"):
            st["prompt_tokens"] += resp["usage"].get("prompt_tokens", 0)
            st["completion_tokens"] += resp["usage"].get("completion_tokens", 0)
        st["finish_reasons"].append(choice.get("finish_reason"))
        content = msg.get("content") or ""
        calls = msg.get("tool_calls") or []
        if args.debug:
            st["transcript"].append({"turn": turn, "n_messages": len(messages),
                                     "request_messages": messages[-4:],
                                     "content": content[:1500],
                                     "tool_calls": calls})
        if not calls:
            messages.append({"role": "assistant", "content": content})
            break
        messages.append({"role": "assistant", "content": content or None, "tool_calls": calls})
        for call in calls:
            st["tool_calls"] += 1
            name = call.get("function", {}).get("name", "")
            raw_args = call.get("function", {}).get("arguments", "")
            try:
                targs = json.loads(raw_args)
            except Exception as e:
                st["protocol_errors"].append({"tool": name, "error": "invalid JSON arguments", "raw": raw_args[:500]})
                messages.append({"role": "tool", "tool_call_id": call.get("id", ""), "content": "ERROR: invalid JSON arguments"})
                continue
            if not isinstance(targs, dict):
                st["protocol_errors"].append({"tool": name, "error": "arguments not an object"})
                messages.append({"role": "tool", "tool_call_id": call.get("id", ""), "content": "ERROR: arguments must be an object"})
                continue
            allowed = {t["function"]["name"] for t in TOOLS}
            if name not in allowed:
                st["protocol_errors"].append({"tool": name, "error": "unknown tool"})
                messages.append({"role": "tool", "tool_call_id": call.get("id", ""), "content": "ERROR: unknown tool"})
                continue
            schema_errs = []
            if set(targs.keys()) - {"path", "content"}:
                schema_errs.append("additional properties")
            if "path" not in targs:
                schema_errs.append("missing path")
            if name == "write_file" and "content" not in targs:
                schema_errs.append("missing content")
            if schema_errs:
                st["schema_errors"].append({"tool": name, "errors": schema_errs})
            result = exec_tool(d, name, targs)
            messages.append({"role": "tool", "tool_call_id": call.get("id", ""), "content": result})
    try:
        st["success"] = bool(task["verify"](d))
    except Exception as e:
        st["verify_error"] = str(e)
    return st

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--base-url", required=True)
    ap.add_argument("--token", default="")
    ap.add_argument("--model", default="qwen2.5-0.5b-instruct")
    ap.add_argument("--condition", default="A")
    ap.add_argument("--tool-choice", default="auto", choices=["auto", "required"])
    ap.add_argument("--max-turns", type=int, default=4)
    ap.add_argument("--max-tokens", type=int, default=300)
    ap.add_argument("--tasks", type=int, default=50)
    ap.add_argument("--task-prefix", default="")
    ap.add_argument("--debug", action="store_true")
    ap.add_argument("--out", required=True)
    ap.add_argument("--trace-dir", default="")
    ap.add_argument("--seed", type=int, default=None)
    ap.add_argument("--temperature", type=float, default=0.1)
    ap.add_argument("--task-source", default="dev", choices=["dev", "sealed"])
    args = ap.parse_args()

    if args.task_source == "sealed":
        import sealed_tasks
        tasks = sealed_tasks.make_tasks()
    else:
        tasks = make_tasks()
    if args.task_prefix:
        tasks = [t for t in tasks if t["id"].startswith(args.task_prefix)]
    tasks = tasks[: args.tasks]
    workroot = os.path.join(ROOT, "tests", "live", "gpu-work", args.condition)
    os.makedirs(workroot, exist_ok=True)
    t0 = time.time()
    results = []
    for task in tasks:
        try:
            st = run_task(task, args, workroot, args.condition)
        except Exception as e:
            st = {"task": task["id"], "category": task["category"], "success": False, "turns": 0,
                  "tool_calls": 0, "protocol_errors": [{"error": str(e)}], "gateway_errors": [],
                  "schema_errors": [], "latency_ms": [], "prompt_tokens": 0, "completion_tokens": 0,
                  "finish_reasons": []}
        print(json.dumps({k: st[k] for k in ("task", "category", "success", "turns", "tool_calls")}), flush=True)
        results.append(st)
    elapsed = time.time() - t0
    total = len(results)
    ok = sum(1 for r in results if r["success"])
    summary = {
        "condition": args.condition, "tool_choice": args.tool_choice,
        "base_url": args.base_url, "model": args.model,
        "tasks": total, "success": ok, "success_rate": ok / total if total else 0,
        "turns": sum(r["turns"] for r in results),
        "tool_calls": sum(r["tool_calls"] for r in results),
        "protocol_errors": sum(len(r["protocol_errors"]) for r in results),
        "schema_errors": sum(len(r["schema_errors"]) for r in results),
        "gateway_errors": sum(len(r["gateway_errors"]) for r in results),
        "prompt_tokens": sum(r["prompt_tokens"] for r in results),
        "completion_tokens": sum(r["completion_tokens"] for r in results),
        "wall_seconds": elapsed,
        "gpu_seconds": elapsed,  # single GPU, serial execution
        "tasks_per_gpu_hour": (ok / (elapsed / 3600)) if elapsed > 0 else 0,
        "gpu_seconds_per_success": (elapsed / ok) if ok else None,
        "mean_latency_ms": (sum(sum(r["latency_ms"]) for r in results) /
                            max(1, sum(len(r["latency_ms"]) for r in results))),
        "results": results,
        "note": "50 independently verified file-editing tasks. Costs use GPU-seconds only; no price is assumed.",
    }
    os.makedirs(os.path.dirname(args.out), exist_ok=True)
    with open(args.out, "w", encoding="utf-8") as f:
        json.dump(summary, f, indent=2, ensure_ascii=False)
        f.write("\n")
    print(json.dumps({k: v for k, v in summary.items() if k != "results"}, indent=2))

if __name__ == "__main__":
    main()
