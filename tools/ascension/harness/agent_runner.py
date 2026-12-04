#!/usr/bin/env python3
"""Execute a frozen Qualification 1 manifest against an OpenAI-compatible endpoint.

Records task-level outcomes, turns, tool calls, tokens, latency and errors.
Uses only the client-visible protocol; success is decided by verifier.py.
"""
import argparse
import hashlib
import json
import os
import shutil
import sys
import tempfile
import time
from pathlib import Path

from openai import OpenAI

sys.path.insert(0, str(Path(__file__).resolve().parent))
from verifier import verify  # noqa: E402
import sandbox  # noqa: E402
from qual2_tools import TOOLS  # noqa: E402


def safe_path(workspace, rel):
    path = os.path.realpath(os.path.join(workspace, rel))
    root = os.path.realpath(workspace)
    if not (path == root or path.startswith(root + os.sep)):
        raise ValueError("path escapes workspace")
    return path


def execute_tool(workspace, name, args):
    if name == "read_file":
        path = safe_path(workspace, args["path"])
        if not os.path.exists(path):
            return "ERROR: file not found"
        return open(path, encoding="utf-8", errors="replace").read()
    if name == "write_file":
        path = safe_path(workspace, args["path"])
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path, "w", encoding="utf-8") as f:
            f.write(args.get("content", ""))
        return "OK"
    if name == "list_files":
        return "\n".join(sorted(os.path.relpath(os.path.join(r, n), workspace)
                                for r, _, ns in os.walk(workspace) for n in ns))
    return "ERROR: unknown tool"


EXTRA = {}  # extra request parameters (arm F: parallel_tool_calls=False)
CLIENT_REPAIR = None  # path to the escapereplay binary when --client-repair is set


def client_repair(name, raw):
    """Arm E: apply the same production repair client-side (Direct + equivalent repair)."""
    if CLIENT_REPAIR is None or name != "write_file":
        return raw, False
    import subprocess
    p = subprocess.run([CLIENT_REPAIR], input=json.dumps({"arguments": raw}) + "\n",
                       capture_output=True, text=True, timeout=10)
    out = json.loads(p.stdout)
    return out.get("repaired_arguments", raw), bool(out.get("repaired"))


def run_task(client, model, task, root):
    workspace = tempfile.mkdtemp(prefix="qual1-", dir=root)
    for rel, content in task["initial_files"].items():
        path = safe_path(workspace, rel)
        os.makedirs(os.path.dirname(path), exist_ok=True)
        open(path, "w", encoding="utf-8").write(content)
    messages = [
        {"role": "system", "content": "You are a coding agent. Use the provided tools to modify the workspace. Verify your work, then reply briefly."},
        {"role": "user", "content": task["instruction"]},
    ]
    calls = 0
    client_repairs = []
    turns = 0
    errors = []
    usage = {"prompt_tokens": 0, "completion_tokens": 0, "total_tokens": 0}
    sources = []
    gateway_repairs = []
    hashes = []
    started = time.time()
    budget = task["execution_budget"]
    for turn in range(budget["max_turns"]):
        turns += 1
        try:
            raw_http = client.chat.completions.with_raw_response.create(
                model=model, messages=messages, tools=TOOLS if task["tools"] else None,
                tool_choice="auto", temperature=0, max_tokens=budget["max_tokens"],
                seed=123, timeout=task["timeout_seconds"], **EXTRA)
            resp = raw_http.parse()
        except Exception as exc:  # noqa: BLE001
            errors.append({"type": "gateway_error", "error": type(exc).__name__, "message": str(exc)[:300]})
            break
        hashes.append(hashlib.sha256(json.dumps(
            {"messages": messages, "tools": TOOLS if task["tools"] else None},
            sort_keys=True).encode()).hexdigest())
        src = "unknown"
        rawresp = raw_http  # exposes response headers (the championship harness read a private attribute that does not exist, so it never saw them)
        if rawresp is not None:
            src = rawresp.headers.get("x-baton-usage-source", "unknown")
        sources.append(src)
        if rawresp is not None:
            for h in ("x-baton-repairs", "x-baton-repaired"):
                if rawresp.headers.get(h):
                    gateway_repairs.append(rawresp.headers.get(h))
        if resp.usage:
            usage["prompt_tokens"] += resp.usage.prompt_tokens or 0
            usage["completion_tokens"] += resp.usage.completion_tokens or 0
            usage["total_tokens"] += resp.usage.total_tokens or 0
        msg = resp.choices[0].message
        tool_calls = msg.tool_calls or []
        messages.append({"role": "assistant", "content": msg.content,
                         "tool_calls": [{"id": c.id, "type": "function",
                                         "function": {"name": c.function.name, "arguments": c.function.arguments}}
                                        for c in tool_calls]})
        if not tool_calls:
            break
        for c in tool_calls:
            calls += 1
            try:
                raw, fixed = client_repair(c.function.name, c.function.arguments)
                if fixed:
                    client_repairs.append(c.function.name)
                args = json.loads(raw)
                out = execute_tool(workspace, c.function.name, args)
            except Exception as exc:  # noqa: BLE001
                out = "ERROR: %s" % exc
                errors.append({"type": "tool_error", "error": type(exc).__name__, "message": str(exc)[:200]})
            messages.append({"role": "tool", "tool_call_id": c.id, "content": out})
    transcript = [{"role": m.get("role"), "content": (m.get("content") or "")[:2000],
                   "tool_calls": m.get("tool_calls")} for m in messages]
    sandbox_status = "ok"
    try:
        ok, reason, observed = verify(task, workspace)
        if reason.startswith("sandbox_unavailable"):
            sandbox_status = "unavailable"
            errors.append({"type": "sandbox_unavailable", "error": "SandboxUnavailable", "message": reason[:300]})
        elif reason.startswith("execution_timeout"):
            sandbox_status = "timeout"
        elif reason.startswith("resource_limit_exceeded"):
            sandbox_status = "resource_limit"
        elif reason.startswith("sandbox_violation"):
            sandbox_status = "violation"
    except Exception as exc:  # noqa: BLE001
        sandbox_status = "harness_error"
        ok, reason, observed = False, "verifier exception: %s" % exc, {}
    return {
        "sandbox_status": sandbox_status,
        "task_id": task["id"], "domain": task["domain"], "difficulty": task["difficulty"],
        "success": bool(ok), "reason": reason, "observed": observed,
        "turns": turns, "tool_calls": calls, "errors": errors, "client_repairs": client_repairs,
        "gateway_repairs": gateway_repairs,
        "usage": usage, "usage_sources": sources, "prompt_hashes": hashes,
        "transcript": transcript,
        "wall_ms": round((time.time() - started) * 1000, 2),
        "workspace": workspace,
    }


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--base-url", required=True)
    ap.add_argument("--model", required=True)
    ap.add_argument("--token", required=True)
    ap.add_argument("--manifest", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--condition", required=True)
    ap.add_argument("--limit", type=int, default=0)
    ap.add_argument("--no-stream", action="store_true", default=True)
    ap.add_argument("--no-parallel-tool-calls", action="store_true", help="arm F: send parallel_tool_calls=false")
    ap.add_argument("--client-repair", default="", help="escapereplay binary: apply the repair client-side (arm E)")
    a = ap.parse_args()
    global CLIENT_REPAIR
    CLIENT_REPAIR = a.client_repair or None
    if a.no_parallel_tool_calls:
        EXTRA["parallel_tool_calls"] = False
    manifest = json.load(open(a.manifest, encoding="utf-8"))
    tasks = manifest["tasks"]
    if a.limit:
        tasks = tasks[: a.limit]
    sandbox_ok, sandbox_detail = sandbox.preflight()
    if not sandbox_ok:
        print("SANDBOX_UNAVAILABLE: %s" % sandbox_detail, file=sys.stderr)
        raise SystemExit(3)
    root = tempfile.mkdtemp(prefix="qual1-suite-")
    client = OpenAI(base_url=a.base_url, api_key=a.token, max_retries=0, timeout=120)
    rows = []
    out = Path(a.out)
    out.parent.mkdir(parents=True, exist_ok=True)
    with open(out, "w", encoding="utf-8") as f:
        for i, task in enumerate(tasks):
            row = run_task(client, a.model, task, root)
            row["condition"] = a.condition
            rows.append(row)
            f.write(json.dumps(row) + "\n")
            f.flush()
            print("%s %s %s turns=%d calls=%d" % (
                a.condition, task["id"], "PASS" if row["success"] else "FAIL",
                row["turns"], row["tool_calls"]), flush=True)
    total = len(rows)
    ok = sum(1 for r in rows if r["success"])
    summary = {
        "condition": a.condition, "tasks": total, "success": ok,
        "success_rate": ok / total if total else 0,
        "turns": sum(r["turns"] for r in rows), "tool_calls": sum(r["tool_calls"] for r in rows),
        "prompt_tokens": sum(r["usage"]["prompt_tokens"] for r in rows),
        "completion_tokens": sum(r["usage"]["completion_tokens"] for r in rows),
        "gateway_errors": sum(len([e for e in r["errors"] if e["type"] == "gateway_error"]) for r in rows),
        "tool_errors": sum(len([e for e in r["errors"] if e["type"] == "tool_error"]) for r in rows),
        "wall_s": sum(r["wall_ms"] for r in rows) / 1000,
        "results": rows,
    }
    Path(str(out) + ".summary.json").write_text(json.dumps(summary, indent=1), encoding="utf-8")
    print(json.dumps({k: v for k, v in summary.items() if k != "results"}, indent=1))


if __name__ == "__main__":
    main()


