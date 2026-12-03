#!/usr/bin/env python3
"""Model-behaviour taxonomy over every recorded agent trajectory (Phases 9-13.6).

Each trajectory with a verifier reason is classified from its recorded
reason string, tool calls and errors only. Classes are mutually exclusive
and assigned in priority order. Output: one JSONL row per trajectory plus a
summary by phase/file.
usage: taxonomy.py <reports dir> <out.jsonl> <summary.json>
"""
import collections
import json
import os
import re
import sys

ESC = re.compile(r"\\n(?:  |\t)")


def calls(r):
    out = []
    ev = r.get("events") if isinstance(r.get("events"), list) else []
    for e in ev:
        if isinstance(e, dict):
            out.append((e.get("tool"), e.get("arguments") if isinstance(e.get("arguments"), dict) else {}, str(e.get("output", ""))))
    tr = r.get("transcript") if isinstance(r.get("transcript"), list) else []
    for m in tr:
        if isinstance(m, dict):
            for tc in m.get("tool_calls") or []:
                try:
                    a = json.loads(tc["function"]["arguments"])
                except Exception:
                    a = {}
                out.append((tc["function"]["name"], a if isinstance(a, dict) else {}, ""))
    return out


def classify(r):
    reason = str(r.get("reason") or "")
    errs = r.get("errors") if isinstance(r.get("errors"), list) else []
    cs = calls(r)
    if r.get("success"):
        return "success"
    if any(isinstance(e, dict) and e.get("type") == "gateway_error" for e in errs):
        return "transport_or_gateway_error"
    if any(isinstance(v, str) and "\n" not in v and ESC.search(v) for _, a, _ in cs for v in a.values()):
        return "double_escaped_code"
    if "line continuation" in reason:
        return "double_escaped_code"
    if reason.startswith("invalid JSON") or "Expecting property name" in reason:
        return "non_json_artifact"
    if "verifier exception" in reason or "unknown verifier" in reason:
        return "harness_verifier"
    if "sandbox" in reason or "execution_timeout" in reason:
        return "harness_sandbox"
    if not cs:
        # Some archives keep only the verifier reason (no tool trace).
        if reason.startswith("key ") or "mismatch" in reason:
            return "wrong_value"
        if "import/execution failed" in reason or "assertion failed" in reason or "returned" in reason:
            return "wrong_code"
        if reason.startswith("missing file"):
            return "stopped_before_artifact"
        return "no_trace"
    if reason.startswith("missing file") or ("assertion failed" in reason and not any(t == "write_file" for t, _, _ in cs)):
        last_out = cs[-1][2]
        if "ERROR" in last_out or "not found" in last_out:
            return "stopped_after_tool_error"
        return "stopped_before_artifact"
    if reason.startswith("key ") or "mismatch" in reason:
        return "wrong_value"
    if "assertion failed" in reason or "import/execution failed" in reason or "SyntaxError" in reason:
        return "wrong_code"
    if "returned" in reason and "want" in reason:
        return "wrong_code"
    return "other:" + reason[:40]


def main(root, outp, sump):
    rows, summ = [], collections.defaultdict(collections.Counter)
    for d, _, fs in os.walk(root):
        if "phase13.7" in d or "intelligence-lab" in d:
            continue
        for fn in fs:
            if not fn.endswith(".jsonl"):
                continue
            p = os.path.join(d, fn)
            try:
                lines = open(p, encoding="utf-8").readlines()
            except Exception:
                continue
            for l in lines:
                try:
                    r = json.loads(l)
                except Exception:
                    continue
                if not isinstance(r, dict) or "success" not in r or "task_id" not in r or not calls(r) and "reason" not in r:
                    continue
                c = classify(r)
                rel = os.path.relpath(p, root)
                rows.append({"file": rel, "task_id": r.get("task_id"), "condition": r.get("condition"), "class": c,
                             "tool_calls": len(calls(r)), "prompt_tokens": (r.get("usage") or {}).get("prompt_tokens"),
                             "completion_tokens": (r.get("usage") or {}).get("completion_tokens")})
                summ[rel][c] += 1
    with open(outp, "w") as f:
        for r in rows:
            f.write(json.dumps(r) + "\n")
    tot = collections.Counter(r["class"] for r in rows)
    json.dump({"trajectories": len(rows), "files": len(summ), "classes": dict(tot.most_common()),
               "by_file": {k: dict(v) for k, v in sorted(summ.items())}}, open(sump, "w"), indent=1)
    print(len(rows), len(summ)); print(tot.most_common())


if __name__ == "__main__":
    main(*sys.argv[1:4])
