#!/usr/bin/env python3
"""Direct raw-completion agent baseline using the pinned Qwen template.

This keeps the same task harness and verifier as the native arms but sends the
Baton-equivalent rendered prompt to /v1/completions. It is NOT Baton; it exists
to attribute the raw-path effect.
"""
import argparse
import hashlib
import json
import os
import re
import sys
import tempfile
import time
import urllib.error
import urllib.request
from pathlib import Path

import jinja2

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
from verifier import verify  # noqa: E402

TOOL_RE = re.compile(r"<tool_call>\s*(\{.*?\})\s*</tool_call>", re.S)
TEMPLATE = Path("/workspace/baton/profiles/models/qwen2.5-7b-instruct-awq/chat_template.jinja")


def safe_path(workspace, rel):
    path = os.path.realpath(os.path.join(workspace, rel))
    root = os.path.realpath(workspace)
    if not (path == root or path.startswith(root + os.sep)):
        raise ValueError("path escapes workspace")
    return path


def execute_tool(workspace, name, args):
    if name == "read_file":
        p = safe_path(workspace, args["path"])
        if not os.path.exists(p):
            return "ERROR: file not found"
        return open(p, encoding="utf-8", errors="replace").read()
    if name == "write_file":
        p = safe_path(workspace, args["path"])
        os.makedirs(os.path.dirname(p), exist_ok=True)
        open(p, "w", encoding="utf-8").write(args.get("content", ""))
        return "OK"
    if name == "list_files":
        return "\n".join(sorted(os.path.relpath(os.path.join(r, n), workspace)
                                for r, _, ns in os.walk(workspace) for n in ns))
    return "ERROR: unknown tool"


def render(template, messages, tools):
    env = jinja2.Environment(trim_blocks=True, lstrip_blocks=False)
    env.filters["tojson"] = lambda v: json.dumps(v, ensure_ascii=False)
    cooked = []
    for m in messages:
        m = dict(m)
        if m.get("tool_calls"):
            tcs = []
            for tc in m["tool_calls"]:
                fn = dict(tc.get("function") or {})
                try:
                    fn["arguments"] = json.loads(fn.get("arguments") or "{}")
                except Exception:
                    pass
                tcs.append({"id": tc.get("id", ""), "type": "function", "function": fn})
            m["tool_calls"] = tcs
        cooked.append(m)
    return env.from_string(template).render(messages=cooked, tools=tools, add_generation_prompt=True)


def post(base, token, model, prompt, budget):
    body = {"model": model, "prompt": prompt, "stream": False, "temperature": 0,
            "max_tokens": budget["max_tokens"], "seed": 123}
    req = urllib.request.Request(base.rstrip("/") + "/completions", data=json.dumps(body).encode(),
                                 method="POST", headers={"Content-Type": "application/json",
                                                          "Authorization": "Bearer " + token})
    with urllib.request.urlopen(req, timeout=120) as r:
        return json.loads(r.read())


def parse_calls(text):
    calls = []
    for m in TOOL_RE.finditer(text):
        try:
            obj = json.loads(m.group(1))
            name = obj.get("name")
            args = obj.get("arguments")
            if isinstance(args, str):
                args = json.loads(args)
            if name and isinstance(args, dict):
                calls.append({"id": "raw_%d" % len(calls), "name": name, "arguments": json.dumps(args)})
        except Exception:
            continue
    return calls


def run_task(base, token, model, template, task, root):
    workspace = tempfile.mkdtemp(prefix="q2raw-", dir=root)
    for rel, content in task["initial_files"].items():
        p = safe_path(workspace, rel)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        open(p, "w", encoding="utf-8").write(content)
    messages = [{"role": "system", "content": "You are a coding agent. Use the provided tools to modify the workspace. Verify your work, then reply briefly."},
                {"role": "user", "content": task["instruction"]}]
    budget = task["execution_budget"]
    turns = calls = 0
    usage = {"prompt_tokens": 0, "completion_tokens": 0, "total_tokens": 0}
    sources = []
    hashes = []
    errors = []
    started = time.time()
    for _ in range(budget["max_turns"]):
        turns += 1
        prompt = render(template, messages, TOOLS(task))
        hashes.append(hashlib.sha256(prompt.encode()).hexdigest())
        try:
            resp = post(base, token, model, prompt, budget)
        except Exception as exc:
            errors.append({"type": "gateway_error", "error": type(exc).__name__, "message": str(exc)[:300]})
            break
        if resp.get("usage"):
            for k in usage:
                usage[k] += resp["usage"].get(k, 0)
            sources.append("backend")
        else:
            sources.append("unknown")
        choice = (resp.get("choices") or [{}])[0]
        text = choice.get("text") or ""
        finish = choice.get("finish_reason")
        tool_calls = parse_calls(text)
        if not tool_calls:
            messages.append({"role": "assistant", "content": text})
            break
        messages.append({"role": "assistant", "content": None,
                         "tool_calls": [{"id": c["id"], "type": "function",
                                         "function": {"name": c["name"], "arguments": c["arguments"]}} for c in tool_calls]})
        for c in tool_calls:
            calls += 1
            try:
                out = execute_tool(workspace, c["name"], json.loads(c["arguments"]))
            except Exception as exc:
                out = "ERROR: %s" % exc
                errors.append({"type": "tool_error", "error": type(exc).__name__, "message": str(exc)[:200]})
            messages.append({"role": "tool", "tool_call_id": c["id"], "content": out})
    transcript = [{"role": m.get("role"), "content": (m.get("content") or "")[:2000],
                   "tool_calls": m.get("tool_calls")} for m in messages]
    try:
        ok, reason, observed = verify(task, workspace)
    except Exception as exc:
        ok, reason, observed = False, "verifier exception: %s" % exc, {}
    return {"task_id": task["id"], "domain": task["domain"], "difficulty": task["difficulty"],
            "success": bool(ok), "reason": reason, "observed": observed,
            "turns": turns, "tool_calls": calls, "errors": errors,
            "usage": usage, "usage_sources": sources, "prompt_hashes": hashes,
            "transcript": transcript,
            "wall_ms": round((time.time() - started) * 1000, 2), "workspace": workspace}


def TOOLS(task):
    names = set(task.get("tools") or [])
    return [t for t in _TOOLS if t["function"]["name"] in names]


_TOOLS = []


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--base-url", required=True)
    ap.add_argument("--model", required=True)
    ap.add_argument("--token", required=True)
    ap.add_argument("--manifest", required=True)
    ap.add_argument("--template", default=str(TEMPLATE))
    ap.add_argument("--out", required=True)
    ap.add_argument("--condition", default="direct_raw")
    ap.add_argument("--limit", type=int, default=0)
    a = ap.parse_args()
    global _TOOLS
    manifest = json.load(open(a.manifest, encoding="utf-8"))
    _TOOLS = manifest["tools"]
    tasks = manifest["tasks"][: a.limit] if a.limit else manifest["tasks"]
    root = tempfile.mkdtemp(prefix="q2raw-suite-")
    template = open(a.template, encoding="utf-8").read()
    out = Path(a.out)
    out.parent.mkdir(parents=True, exist_ok=True)
    rows = []
    with open(out, "w", encoding="utf-8") as f:
        for t in tasks:
            row = run_task(a.base_url, a.token, a.model, template, t, root)
            row["condition"] = a.condition
            rows.append(row)
            f.write(json.dumps(row) + "\n")
            f.flush()
            print(a.condition, t["id"], "PASS" if row["success"] else "FAIL", "turns", row["turns"], flush=True)
    ok = sum(1 for r in rows if r["success"])
    summary = {"condition": a.condition, "tasks": len(rows), "success": ok,
               "success_rate": ok / len(rows) if rows else 0,
               "turns": sum(r["turns"] for r in rows), "tool_calls": sum(r["tool_calls"] for r in rows),
               "prompt_tokens": sum(r["usage"]["prompt_tokens"] for r in rows),
               "completion_tokens": sum(r["usage"]["completion_tokens"] for r in rows),
               "wall_s": sum(r["wall_ms"] for r in rows) / 1000,
               "gateway_errors": sum(1 for r in rows for e in r["errors"] if e["type"] == "gateway_error"),
               "results": rows}
    Path(str(out) + ".summary.json").write_text(json.dumps(summary, indent=1), encoding="utf-8")
    print(json.dumps({k: v for k, v in summary.items() if k != "results"}, indent=1))


if __name__ == "__main__":
    main()

