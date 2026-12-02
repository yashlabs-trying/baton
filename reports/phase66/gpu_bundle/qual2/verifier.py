"""Independent workspace verifier for Qualification 1 tasks.

It inspects only files produced in the task workspace, never the model's
self-reported success.
"""
import json
import os
import subprocess
import sys


def _safe(workspace, rel):
    path = os.path.realpath(os.path.join(workspace, rel))
    root = os.path.realpath(workspace)
    if not (path == root or path.startswith(root + os.sep)):
        raise ValueError("path escapes workspace: %s" % rel)
    return path


def verify(task, workspace):
    spec = task["verifier"]
    kind = spec["kind"]
    if kind == "file_function":
        path = _safe(workspace, spec["path"])
        if not os.path.exists(path):
            return False, "missing file " + spec["path"], {}
        funcs = spec["functions"]
        code = (
            "import importlib.util,json,sys\n"
            "spec=importlib.util.spec_from_file_location('taskmod',%r)\n"
            "mod=importlib.util.module_from_spec(spec)\n"
            "spec.loader.exec_module(mod)\n"
            "print(json.dumps({k:getattr(mod,k)() for k in %r}))\n"
        ) % (path, list(funcs.keys()))
        try:
            p = subprocess.run([sys.executable, "-c", code], cwd=workspace,
                               capture_output=True, text=True, timeout=15)
        except subprocess.TimeoutExpired:
            return False, "function execution timeout", {}
        if p.returncode != 0:
            return False, "import/execution failed: " + (p.stderr[-300:] or ""), {}
        try:
            got = json.loads(p.stdout.strip().splitlines()[-1])
        except Exception:
            return False, "could not parse function output", {}
        for k, want in funcs.items():
            if got.get(k) != want:
                return False, "function %s returned %r want %r" % (k, got.get(k), want), got
        return True, "functions matched", got
    if kind == "json_subset":
        path = _safe(workspace, spec["path"])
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
    if kind == "files_contain":
        for rel, needles in spec["files"].items():
            path = _safe(workspace, rel)
            if not os.path.exists(path):
                return False, "missing file " + rel, {}
            text = open(path, encoding="utf-8", errors="replace").read()
            for needle in needles:
                if needle not in text:
                    return False, "%s missing %r" % (rel, needle), {}
        return True, "files contained expected content", {}
    return False, "unknown verifier kind " + kind, {}
