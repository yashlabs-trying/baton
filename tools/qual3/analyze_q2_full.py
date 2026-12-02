"""Offline Q2 forensic analysis: pairings, failure taxonomy, efficiency, first
divergence. Read-only over frozen Q2 evidence."""
import hashlib
import json
import math
import os
from collections import Counter, defaultdict

BASE = os.environ.get("Q2_EVIDENCE", r"C:\Users\yashs\baton-phase6-6\reports\phase66\measurements\gpu2_evidence\q2\results\run_full")
OUT = r"C:\Users\yashs\baton-qual3\reports\qualification3\evidence\analysis"
os.makedirs(OUT, exist_ok=True)
ARMS = ["direct_native", "litellm_native", "baton_native", "direct_raw", "baton_raw_noregen", "baton_raw_repair"]


def load(arm):
    rows = {}
    with open(os.path.join(BASE, arm + ".jsonl"), encoding="utf-8") as f:
        for line in f:
            if line.strip():
                r = json.loads(line)
                rows[r["task_id"]] = r
    return rows


def mcnemar(a_only, b_only):
    n = a_only + b_only
    if n == 0:
        return 1.0
    # exact two-sided binomial
    k = min(a_only, b_only)
    p = sum(math.comb(n, i) for i in range(k + 1)) * 2.0 / (2 ** n)
    return min(1.0, p)


def first_args(row):
    for m in row.get("transcript") or []:
        if m.get("role") == "assistant" and m.get("tool_calls"):
            for tc in m["tool_calls"]:
                fn = tc.get("function") or {}
                if fn.get("arguments") is not None:
                    return fn["arguments"]
    return None


def esc_class(s):
    if s is None:
        return "none"
    return "double_escaped" if "\\\\n" in s else "normal"


def main():
    data = {a: load(a) for a in ARMS if os.path.exists(os.path.join(BASE, a + ".jsonl"))}
    arms = list(data)
    tasks = sorted(data["baton_native"]) if "baton_native" in data else []
    # per-arm summary
    arm_summary = {}
    for a in arms:
        rs = list(data[a].values())
        ok = sum(1 for r in rs if r.get("success"))
        tokens = sum((r.get("usage") or {}).get("total_tokens", 0) or 0 for r in rs)
        calls = sum(r.get("tool_calls", 0) or 0 for r in rs)
        turns = sum(r.get("turns", 0) or 0 for r in rs)
        fail_reasons = Counter()
        for r in rs:
            if not r.get("success"):
                fail_reasons[(r.get("reason") or "unknown").split(":")[0][:60]] += 1
        arm_summary[a] = {
            "tasks": len(rs), "success": ok, "success_rate": ok / len(rs) if rs else None,
            "tokens": tokens, "tokens_per_success": tokens / ok if ok else None,
            "tool_calls": calls, "calls_per_success": calls / ok if ok else None,
            "turns": turns, "turns_per_success": turns / ok if ok else None,
            "gateway_errors": sum(1 for r in rs if any(e.get("type") == "gateway_error" for e in (r.get("errors") or []))),
            "failure_reasons": dict(fail_reasons.most_common()),
        }
    # pairings
    pairs = [
        ("baton_native", "direct_native"), ("litellm_native", "direct_native"),
        ("litellm_native", "baton_native"), ("baton_raw_noregen", "baton_native"),
        ("baton_raw_noregen", "direct_raw"), ("direct_raw", "direct_native"),
        ("baton_raw_repair", "baton_raw_noregen"),
    ]
    pair_out = {}
    comparisons = []
    for x, y in pairs:
        if x not in data or y not in data:
            continue
        xs = {t for t in tasks if data[x][t].get("success")}
        ys = {t for t in tasks if data[y][t].get("success")}
        a_only = len(xs - ys)
        b_only = len(ys - xs)
        both = len(xs & ys)
        neither = len(tasks) - a_only - b_only - both
        n = a_only + b_only
        delta = (a_only - b_only) / len(tasks) if tasks else None
        pair_out[f"{x}_minus_{y}"] = {
            "a_only": a_only, "b_only": b_only, "both": both, "neither": neither,
            "delta_pp": None if delta is None else delta * 100,
            "mcnemar_p": mcnemar(a_only, b_only) if n else None,
        }
    # per-task comparisons + first divergence for litellm vs baton native
    for t in tasks:
        row = {"task": t}
        for a in arms:
            r = data[a].get(t)
            if not r:
                continue
            row[a] = {
                "success": bool(r.get("success")), "reason": r.get("reason"),
                "turns": r.get("turns"), "calls": r.get("tool_calls"),
                "tokens": (r.get("usage") or {}).get("total_tokens"),
                "args_class": esc_class(first_args(r)),
                "args": first_args(r),
                "errors": r.get("errors"),
            }
        if "baton_native" in row and "litellm_native" in row:
            b, l = row["baton_native"], row["litellm_native"]
            if b["success"] != l["success"]:
                if b["args_class"] != l["args_class"]:
                    row["first_divergence"] = "model_generation:assistant_arguments_escaping"
                    row["causal_confidence"] = "PLAUSIBLE (prompt rendered identical; no upstream capture)"
                elif b.get("reason") != l.get("reason"):
                    row["first_divergence"] = "model_generation_or_verifier"
                    row["causal_confidence"] = "UNRESOLVED"
                else:
                    row["first_divergence"] = "UNKNOWN"
                    row["causal_confidence"] = "UNRESOLVED"
            else:
                row["first_divergence"] = "none_at_outcome"
                row["causal_confidence"] = "CONFIRMED same outcome"
        comparisons.append(row)
    # failure taxonomy aggregated
    taxonomy = Counter()
    for a in arms:
        for r in data[a].values():
            if not r.get("success"):
                reason = (r.get("reason") or "unknown").split(":")[0].strip()[:80]
                taxonomy[reason] += 1
    # type-level gateway errors
    err_types = Counter()
    for a in arms:
        for r in data[a].values():
            for e in (r.get("errors") or []):
                err_types[e.get("type", "?") + ":" + (e.get("error") or "")[:40]] += 1
    os.makedirs(OUT, exist_ok=True)
    out = {
        "source": BASE, "arms": arms, "tasks": len(tasks),
        "arm_summary": arm_summary, "pairs": pair_out,
        "failure_taxonomy": dict(taxonomy.most_common()),
        "gateway_error_types": dict(err_types.most_common()),
    }
    json.dump(out, open(os.path.join(OUT, "q2_analysis.json"), "w"), indent=1)
    json.dump(comparisons, open(os.path.join(OUT, "paired_task_comparisons.json"), "w"), indent=1)
    json.dump(pair_out, open(os.path.join(OUT, "pairwise_tests.json"), "w"), indent=1)
    print(json.dumps({"arms": arm_summary, "pairs": pair_out, "taxonomy": out["failure_taxonomy"]}, indent=1))


if __name__ == "__main__":
    main()



