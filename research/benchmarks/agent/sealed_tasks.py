"""Frozen Phase 3 sealed task set (25 tasks).

These tasks differ from the development 50-task set and must not be used to tune
the gateway. They are intentionally small executable edits with independent
verifiers, suitable for a capability-limited model. Freeze this file and the
manifest hash before running.
"""
import hashlib
import json
import os
import subprocess


def make_tasks():
    tasks = []
    # 5 exact creates.
    for i in range(5):
        name = f"sealed_note_{i}.txt"
        content = f"sealed-{i * 13 + 2}"
        tasks.append({
            "id": f"sealed-create-{i}", "category": "create",
            "prompt": f"Create {name} whose entire content is exactly: {content}",
            "setup": lambda d: None,
            "verify": (lambda n, c: lambda d: open(os.path.join(d, n)).read() == c)(name, content),
        })
    # 5 arithmetic fixes with different values.
    ops = [("add", "+"), ("sub", "-"), ("mul", "*"), ("div", "//"), ("mod", "%")]
    for i in range(5):
        op, sym = ops[i]
        a, b = 17 + i * 3, 4 + i
        wrong = {"add": "-", "sub": "+", "mul": "+", "div": "*", "mod": "+"}[op]
        file = f"sealed_math_{i}.py"
        tasks.append({
            "id": f"sealed-fix-{i}", "category": "fix",
            "prompt": f"Read {file} and fix {op} so {op}({a}, {b}) is mathematically correct. Keep the function name.",
            "setup": (lambda f, fn, w: lambda d: open(os.path.join(d, f), "w").write(
                f"def {fn}(x, y):\n    return x {w} y\n"))(file, op, wrong),
            "verify": (lambda f, fn, a, b, sym: lambda d: subprocess.run(
                ["python3", "-c", f"import sys; sys.path.insert(0,'.'); import {f[:-3]} as m; "
                                  f"assert m.{fn}({a},{b}) == ({a} {sym} {b})"],
                cwd=d, capture_output=True).returncode == 0)(file, op, a, b, sym),
        })
    # 5 add-function tasks.
    for i in range(5):
        file = f"sealed_lib_{i}.py"
        fn = f"answer_{i}"
        val = 200 + i * 7
        tasks.append({
            "id": f"sealed-addfn-{i}", "category": "addfn",
            "prompt": f"Read {file} and add a function {fn}() that returns {val}. Preserve existing functions.",
            "setup": (lambda f: lambda d: open(os.path.join(d, f), "w").write(
                "def existing():\n    return 1\n"))(file),
            "verify": (lambda f, fn, val: lambda d: subprocess.run(
                ["python3", "-c", f"import sys; sys.path.insert(0,'.'); import {f[:-3]} as m; "
                                  f"assert m.existing()==1 and m.{fn}()=={val}"],
                cwd=d, capture_output=True).returncode == 0)(file, fn, val),
        })
    # 5 config edits.
    for i in range(5):
        key = f"sealed_flag_{i}"
        file = f"sealed_cfg_{i}.ini"
        tasks.append({
            "id": f"sealed-config-{i}", "category": "config",
            "prompt": f"Read {file} and set {key} to enabled. Preserve the other keys.",
            "setup": (lambda f, k: lambda d: open(os.path.join(d, f), "w").write(
                f"{k}=disabled\nkeep_me=yes\n"))(file, key),
            "verify": (lambda f, k: lambda d: any(
                line.strip() == f"{k}=enabled" for line in open(os.path.join(d, f))
                if line.startswith(k + "=")) and "keep_me=yes" in open(os.path.join(d, f)).read())(file, key),
        })
    # 5 syntax fixes.
    for i in range(5):
        file = f"sealed_bad_{i}.py"
        tasks.append({
            "id": f"sealed-syntax-{i}", "category": "syntax",
            "prompt": f"Read {file} and fix the syntax error so the file parses.",
            "setup": (lambda f, i: lambda d: open(os.path.join(d, f), "w").write(
                f"def g{i}(:\n    return {i}\n"))(file, i),
            "verify": (lambda f: lambda d: subprocess.run(
                ["python3", "-c", f"import ast; ast.parse(open('{f}').read())"],
                cwd=d, capture_output=True).returncode == 0)(file),
        })
    assert len(tasks) == 25
    return tasks


def manifest_hash():
    h = hashlib.sha256()
    for t in make_tasks():
        h.update(json.dumps({"id": t["id"], "prompt": t["prompt"]}, sort_keys=True).encode())
    return h.hexdigest()


if __name__ == "__main__":
    print(manifest_hash())
