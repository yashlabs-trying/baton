"""Analyze frozen Q2 transcripts for escaping/history differences.

Read-only. Consumes the frozen Q2 evidence and reports, per task, whether the
first tool-call argument string differs in double-escaped newline form between
arms, and how that correlates with success. Does not modify evidence.
"""
import json
import os
import sys
from collections import Counter, defaultdict

BASE = os.environ.get(
    "Q2_EVIDENCE",
    r"C:\Users\yashs\baton-phase6-6\reports\phase66\measurements\gpu2_evidence\q2\results\run_full",
)
ARMS = ["direct_native", "litellm_native", "baton_native", "direct_raw", "baton_raw_noregen"]


def load(arm):
    out = {}
    with open(os.path.join(BASE, arm + ".jsonl"), encoding="utf-8") as f:
        for line in f:
            if not line.strip():
                continue
            row = json.loads(line)
            out[row["task_id"]] = row
    return out


def first_args(row):
    for msg in row.get("transcript") or []:
        if msg.get("role") == "assistant" and msg.get("tool_calls"):
            for tc in msg["tool_calls"]:
                fn = tc.get("function") or {}
                if fn.get("arguments") is not None:
                    return fn["arguments"]
    return None


def classify(args):
    if args is None:
        return "none"
    # The transcript stores the argument string as the client received it.
    # A literal backslash-n in that string is the model defect; a JSON escape
    # is the same two characters after JSON decoding of the transcript, so
    # inspect the Python string directly.
    if "\\\\n" in args or "\\\\t" in args or "\\\\\\\\" in args:
        return "double_escaped"
    return "normal"


def main():
    data = {a: load(a) for a in ARMS}
    tasks = sorted(data["litellm_native"])
    matrix = Counter()
    per_task = []
    for t in tasks:
        row = {}
        for a in ARMS:
            r = data[a].get(t)
            if not r:
                continue
            row[a] = {
                "success": bool(r.get("success")),
                "kind": classify(first_args(r)),
                "args": first_args(r),
                "turns": r.get("turns"),
                "tokens": (r.get("usage") or {}).get("total_tokens"),
            }
        if "litellm_native" not in row or "baton_native" not in row:
            continue
        key = (row["baton_native"]["kind"], row["litellm_native"]["kind"])
        matrix[key] += 1
        per_task.append({"task": t, **row})
    print("kind matrix (baton_native, litellm_native):", dict(matrix))
    both = [p for p in per_task if p["baton_native"]["kind"] == "double_escaped" and p["litellm_native"]["kind"] == "normal"]
    print("baton double -> litellm normal:", len(both))
    if both:
        print("  baton success:", sum(p["baton_native"]["success"] for p in both))
        print("  litellm success:", sum(p["litellm_native"]["success"] for p in both))
        print("  litellm-only wins:", sum(1 for p in both if p["litellm_native"]["success"] and not p["baton_native"]["success"]))
        print("  baton-only wins:", sum(1 for p in both if p["baton_native"]["success"] and not p["litellm_native"]["success"]))
    same_kind = [p for p in per_task if p["baton_native"]["kind"] == p["litellm_native"]["kind"]]
    print("same kind tasks:", len(same_kind))
    if same_kind:
        print("  baton success:", sum(p["baton_native"]["success"] for p in same_kind))
        print("  litellm success:", sum(p["litellm_native"]["success"] for p in same_kind))
    # raw vs native history encoding kind
    enc = Counter()
    for p in per_task:
        if "baton_raw_noregen" in p:
            enc[(p["baton_native"]["kind"], p["baton_raw_noregen"]["kind"])] += 1
    print("native/raw kind matrix:", dict(enc))
    out = os.path.join(os.path.dirname(__file__), "q2_transcript_analysis.json")
    with open(out, "w", encoding="utf-8") as f:
        json.dump({"matrix": {str(k): v for k, v in matrix.items()}, "tasks": per_task}, f, indent=1)
    print("wrote", out)


if __name__ == "__main__":
    sys.exit(main())
