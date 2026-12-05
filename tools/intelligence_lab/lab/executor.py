"""Common secure tool executor: identical for every arm.

Wraps the Phase 13.7 runner's executor (path confinement, Bubblewrap sandbox for
run_python, safe calculator, table-backed tools) and adds two optional behaviours that
are interventions themselves (off unless an intervention sets the flag):
  write_json        - serialize a JSON value to a file (G6b)
  actionable_errors - append the next valid action to selected errors (C4a/O08/O14)
"""
import json
import os
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(ROOT / "research/benchmarks/phase13_7"))
import runner as _runner  # noqa: E402

TOOLS = _runner.TOOLS
safe_path = _runner.safe_path


def purge_bytecode(workspace):
    """The shared sandbox runs `python -I`, which ignores PYTHONDONTWRITEBYTECODE, so imports
    write __pycache__ into the workspace. A same-size edit within the same second then
    loads stale bytecode (found while validating S_cf01). The lab purges bytecode before
    every run_python and before verification; identical for all arms."""
    import shutil
    for r, ds, _ in os.walk(workspace):
        for d in list(ds):
            if d == "__pycache__":
                shutil.rmtree(os.path.join(r, d), ignore_errors=True)
                ds.remove(d)


def verify(task, workspace):
    """Independent verifier: depends only on the task and the final workspace."""
    purge_bytecode(workspace)
    return _runner.verify(task, workspace)


def execute(workspace, name, args, tool_data, flags):
    if name == "write_json" and flags.get("write_json"):
        path = safe_path(workspace, args["path"])
        os.makedirs(os.path.dirname(path) or workspace, exist_ok=True)
        with open(path, "w", encoding="utf-8") as f:
            json.dump(args.get("value"), f, ensure_ascii=False)
        return "OK"
    if name == "run_python":
        purge_bytecode(workspace)
    out = _runner.execute_tool(workspace, name, args, tool_data)
    if flags.get("actionable_errors"):
        if name == "read_file" and out == "ERROR: file not found":
            files = _runner.execute_tool(workspace, "list_files", {}, tool_data)
            out += "\nAvailable files:\n" + (files or "(none)")
        elif name == "run_python" and out.strip() == "EXIT=0":
            out = "(no output: use print() to see values)\nEXIT=0"
    return out


def initial_workspace(root, task):
    import tempfile
    ws = tempfile.mkdtemp(prefix="lab-", dir=root)
    for rel, content in task["initial_files"].items():
        p = safe_path(ws, rel)
        os.makedirs(os.path.dirname(p) or ws, exist_ok=True)
        with open(p, "w", encoding="utf-8") as f:
            f.write(content)
    return ws
