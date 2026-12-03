#!/usr/bin/env python3
"""Matched real-agent runner for Phase 13.7 (derived from the Phase 13.6 runner).

Changes from 13.6, identical for every arm:
  - run_python puts the workspace on sys.path (13.6 ran `python -I -c`, so
    `from solution import ...` always failed in the agent's own tests while
    the verifier inserted the path: a harness defect, not a model failure).
  - every call records the request messages, raw response, response headers
    (X-Baton-*), wall-clock timestamps and per-call usage, so effective
    model input and first divergence can be reconstructed.
  - verifier exceptions are reported as failures with the exception type.
  - --transform drop-root-ap-false sends the MASI representation directly to
    the backend (arm F, direct-transformed control) without a gateway.
  - first-tool expectations come from the manifest, never from task ids.
OpenAI SDK with max_retries=0 as in 13.6, so transport failures are not hidden.
"""
import argparse
import ast
import json
import os
import shutil
import sys
import tempfile
import time
from pathlib import Path

from openai import OpenAI

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "claude_harness" / "qual2"))
import sandbox  # noqa: E402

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


TRANSFORM = ""


def safe_path(workspace, rel):
    path = os.path.realpath(os.path.join(workspace, rel))
    root = os.path.realpath(workspace)
    if not (path == root or path.startswith(root + os.sep)):
        raise ValueError("path escapes workspace")
    return path


def safe_calc(expr):
    node = ast.parse(expr, mode="eval")
    allowed = (ast.Expression, ast.BinOp, ast.UnaryOp, ast.Constant, ast.Add, ast.Sub, ast.Mult, ast.Div, ast.Pow, ast.USub, ast.UAdd, ast.Mod)
    if any(not isinstance(n, allowed) for n in ast.walk(node)):
        raise ValueError("unsupported expression")
    return eval(compile(node, "<calc>", "eval"), {"__builtins__": {}}, {})


def execute_tool(workspace, name, args, tool_data):
    if name == "read_file":
        path = safe_path(workspace, args["path"])
        return open(path, encoding="utf-8", errors="replace").read() if os.path.exists(path) else "ERROR: file not found"
    if name == "write_file":
        path = safe_path(workspace, args["path"])
        os.makedirs(os.path.dirname(path) or workspace, exist_ok=True)
        open(path, "w", encoding="utf-8").write(args.get("content", ""))
        return "OK"
    if name == "list_files":
        return "\n".join(sorted(os.path.relpath(os.path.join(r, n), workspace) for r, _, ns in os.walk(workspace) for n in ns))
    if name == "run_python":
        try:
            p = sandbox.run_python(workspace, "import sys\nsys.path.insert(0, '/workspace')\n" + args.get("code", ""), timeout=12)
        except Exception as exc:
            return "ERROR: %s: %s" % (type(exc).__name__, exc)
        return (p.stdout + p.stderr)[:6000] + ("\nEXIT=%d" % p.returncode)
    if name == "calculate_total":
        return str(safe_calc(args.get("key", "0")))
    if name in tool_data:
        table = tool_data[name]
        key = args.get("key")
        if key not in table:
            return "ERROR: unknown key"
        return json.dumps(table[key], sort_keys=True)
    return "ERROR: unknown tool"


def verify(task, workspace):
    spec = task["verifier"]
    kind = spec["kind"]
    if kind == "not_executed":
        return False, "not_executed", {}
    if kind == "python_test":
        try:
            p = sandbox.run_python(workspace, "import sys\nsys.path.insert(0, '/workspace')\n" + spec["code"], timeout=15)
        except sandbox.SandboxUnavailable as exc:
            return False, "sandbox_unavailable: %s" % exc, {}
        except sandbox.SandboxTimeout:
            return False, "execution_timeout", {}
        except sandbox.SandboxOutputLimit:
            return False, "resource_limit_exceeded", {}
        except sandbox.SandboxViolation as exc:
            return False, "sandbox_violation: %s" % exc, {}
        ok = p.returncode == 0 and p.stdout.strip().splitlines()[-1:] == ["OK"]
        return ok, ("tests passed" if ok else ("assertion failed: " + (p.stderr[-500:] or p.stdout[-500:]))), {"returncode": p.returncode}
    if kind == "json_subset":
        path = safe_path(workspace, spec["path"])
        if not os.path.exists(path):
            return False, "missing file " + spec["path"], {}
        try:
            got = json.load(open(path, encoding="utf-8"))
        except Exception as exc:
            return False, "invalid JSON: %s" % exc, {}
        for k, want in spec["expected"].items():
            if got.get(k) != want:
                return False, "key %s got %r want %r" % (k, got.get(k), want), got
        return True, "json subset matched", got
    if kind == "json_exact":
        path = safe_path(workspace, spec["path"])
        if not os.path.exists(path):
            return False, "missing file " + spec["path"], {}
        try:
            got = json.load(open(path, encoding="utf-8"))
        except Exception as exc:
            return False, "invalid JSON: %s" % exc, {}
        return got == spec["expected"], "exact match" if got == spec["expected"] else "exact mismatch", got
    if kind == "files_contain":
        for rel, needles in spec["files"].items():
            path = safe_path(workspace, rel)
            if not os.path.exists(path):
                return False, "missing file " + rel, {}
            text = open(path, encoding="utf-8", errors="replace").read()
            for needle in needles:
                if needle not in text:
                    return False, "%s missing %r" % (rel, needle), {}
        return True, "files contained expected content", {}
    return False, "unknown verifier kind " + kind, {}


def expected_first_tool(task):
    exp = task.get("expected_first_tool") or {}
    return exp.get("name"), exp.get("arguments")


def drop_root_ap_false(tools):
    """Arm F: the MASI profile's representation (root additionalProperties:false
    removed when the root is type object), applied by the client."""
    out = json.loads(json.dumps(tools))
    for t in out:
        p = (t.get("function") or {}).get("parameters")
        if isinstance(p, dict) and p.get("type") == "object" and p.get("additionalProperties") is False:
            del p["additionalProperties"]
    return out


def run_task(client, model, task, root):
    workspace = tempfile.mkdtemp(prefix="p137-", dir=root)
    for rel, content in task["initial_files"].items():
        path = safe_path(workspace, rel)
        os.makedirs(os.path.dirname(path) or workspace, exist_ok=True)
        open(path, "w", encoding="utf-8").write(content)
    tools = task["tools"] or TOOLS
    if TRANSFORM == "drop-root-ap-false":
        tools = drop_root_ap_false(tools)
    messages = [
        {"role": "system", "content": "You are a careful problem-solving agent. Use tools to inspect and change the workspace. Verification is external; do not merely claim success."},
        {"role": "user", "content": task["instruction"]},
    ]
    calls = 0
    turns = 0
    errors = []
    first_tool = None
    usage = {"prompt_tokens": 0, "completion_tokens": 0, "total_tokens": 0, "cached_tokens": 0}
    events = []
    captures = []
    started = time.time()
    budget = task["execution_budget"]
    for turn in range(budget["max_turns"]):
        turns += 1
        t0 = time.time()
        sent = json.loads(json.dumps(messages))
        try:
            raw = client.chat.completions.with_raw_response.create(
                model=model, messages=messages, tools=tools, tool_choice="auto",
                temperature=0, max_tokens=budget["max_tokens"], seed=136,
                timeout=task["timeout_seconds"])
            resp = raw.parse()
            hdrs = {k: v for k, v in raw.headers.items() if k.lower().startswith("x-baton-")}
        except Exception as exc:  # noqa: BLE001
            errors.append({"type": "gateway_error", "error": type(exc).__name__, "message": str(exc)[:400]})
            hdr = getattr(getattr(exc, "response", None), "headers", None) or {}
            captures.append({"turn": turn, "t_start": t0, "t_end": time.time(), "request_messages": sent,
                             "error": str(exc)[:400], "headers": {k: v for k, v in dict(hdr).items() if k.lower().startswith("x-baton-")}})
            break
        captures.append({"turn": turn, "t_start": t0, "t_end": time.time(), "request_messages": sent,
                         "response": resp.model_dump(), "headers": hdrs})
        latency_ms = round((time.time() - t0) * 1000, 2)
        u = resp.usage
        if u:
            usage["prompt_tokens"] += getattr(u, "prompt_tokens", 0) or 0
            usage["completion_tokens"] += getattr(u, "completion_tokens", 0) or 0
            usage["total_tokens"] += getattr(u, "total_tokens", 0) or 0
            details = getattr(u, "prompt_tokens_details", None)
            usage["cached_tokens"] += (getattr(details, "cached_tokens", 0) or 0) if details else 0
        src = "unknown"
        rawresp = getattr(resp, "_response", None)
        if rawresp is not None:
            src = rawresp.headers.get("x-baton-usage-source", "unknown")
        msg = resp.choices[0].message
        tool_calls = msg.tool_calls or []
        messages.append({"role": "assistant", "content": msg.content,
                         "tool_calls": [{"id": c.id, "type": "function",
                                         "function": {"name": c.function.name, "arguments": c.function.arguments}} for c in tool_calls]})
        if not tool_calls:
            break
        for c in tool_calls:
            calls += 1
            try:
                args = json.loads(c.function.arguments)
            except Exception as exc:  # noqa: BLE001
                args = {}
                errors.append({"type": "tool_argument_error", "error": type(exc).__name__, "message": str(exc)[:200]})
            if first_tool is None:
                first_tool = {"name": c.function.name, "arguments": args}
            try:
                out = execute_tool(workspace, c.function.name, args, task.get("tool_data", {}))
            except Exception as exc:  # noqa: BLE001
                out = "ERROR: %s" % exc
                errors.append({"type": "tool_error", "error": type(exc).__name__, "message": str(exc)[:200]})
            events.append({"turn": turn, "tool": c.function.name, "arguments": args, "output": out[:1000], "latency_ms": latency_ms, "source": src})
            messages.append({"role": "tool", "tool_call_id": c.id, "content": out[:6000]})
    try:
        ok, reason, observed = verify(task, workspace)
    except Exception as exc:  # noqa: BLE001
        ok, reason, observed = False, "verifier exception: %s: %s" % (type(exc).__name__, exc), {}
    want_name, want_args = expected_first_tool(task)
    return {
        "task_id": task["id"], "domain": task["domain"], "difficulty": task["difficulty"],
        "success": bool(ok), "reason": reason, "observed": observed,
        "turns": turns, "tool_calls": calls, "errors": errors,
        "first_tool": first_tool,
        "first_tool_expected": want_name,
        "first_tool_correct": (first_tool or {}).get("name") == want_name if want_name else None,
        "first_arguments_correct": (first_tool or {}).get("arguments") == want_args if want_args else None,
        "usage": usage, "events": events, "captures": captures, "wall_ms": round((time.time() - started) * 1000, 2),
        "workspace": workspace,
    }


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--base-url", required=True)
    ap.add_argument("--model", required=True)
    ap.add_argument("--token", default="local")
    ap.add_argument("--manifest", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--condition", required=True)
    ap.add_argument("--ids", default="")
    ap.add_argument("--limit", type=int, default=0)
    ap.add_argument("--transform", default="", choices=["", "drop-root-ap-false"])
    a = ap.parse_args()
    global TRANSFORM
    TRANSFORM = a.transform
    manifest = json.load(open(a.manifest, encoding="utf-8"))
    tasks = [t for t in manifest["tasks"] if t.get("execution_block")]
    if a.ids:
        wanted = set(a.ids.split(","))
        tasks = [t for t in tasks if t["id"] in wanted]
    if a.limit:
        tasks = tasks[:a.limit]
    sandbox_ok, sandbox_detail = sandbox.preflight()
    if not sandbox_ok:
        print("SANDBOX_UNAVAILABLE: %s" % sandbox_detail, file=sys.stderr)
        raise SystemExit(3)
    root = tempfile.mkdtemp(prefix="p137-suite-")
    client = OpenAI(base_url=a.base_url, api_key=a.token, max_retries=0, timeout=120)
    out = Path(a.out)
    out.parent.mkdir(parents=True, exist_ok=True)
    rows = []
    with open(out, "w", encoding="utf-8") as f:
        for task in tasks:
            row = run_task(client, a.model, task, root)
            row["condition"] = a.condition
            rows.append(row)
            f.write(json.dumps(row) + "\n")
            f.flush()
            print("%s %s %s turns=%d calls=%d cached=%d" % (a.condition, task["id"], "PASS" if row["success"] else "FAIL", row["turns"], row["tool_calls"], row["usage"]["cached_tokens"]), flush=True)
    total = len(rows)
    ok = sum(1 for r in rows if r["success"])
    summary = {
        "condition": a.condition, "tasks": total, "success": ok,
        "success_rate": ok / total if total else 0,
        "turns": sum(r["turns"] for r in rows), "tool_calls": sum(r["tool_calls"] for r in rows),
        "prompt_tokens": sum(r["usage"]["prompt_tokens"] for r in rows),
        "completion_tokens": sum(r["usage"]["completion_tokens"] for r in rows),
        "cached_tokens": sum(r["usage"]["cached_tokens"] for r in rows),
        "gateway_errors": sum(len([e for e in r["errors"] if e["type"] == "gateway_error"]) for r in rows),
        "tool_errors": sum(len([e for e in r["errors"] if e["type"] == "tool_error"]) for r in rows),
        "wall_s": round(sum(r["wall_ms"] for r in rows) / 1000, 3),
        "results": rows,
    }
    Path(str(out) + ".summary.json").write_text(json.dumps(summary, indent=1), encoding="utf-8")
    print(json.dumps({k: v for k, v in summary.items() if k != "results"}, indent=1))


if __name__ == "__main__":
    main()
