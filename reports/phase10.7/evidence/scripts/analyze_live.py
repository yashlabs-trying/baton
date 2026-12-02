import json
import pathlib
from collections import Counter

base = pathlib.Path("reports/phase10.7/evidence/gpu/results")
caps = pathlib.Path("reports/phase10.7/evidence/gpu/captures")


def load(name):
    p = base / (name + ".jsonl")
    return [json.loads(l) for l in p.read_text().splitlines() if l.strip()]


def summarize(rows):
    return {
        "tasks": len(rows),
        "success": sum(bool(r["success"]) for r in rows),
        "turns": sum(r["turns"] for r in rows),
        "tool_calls": sum(r["tool_calls"] for r in rows),
        "prompt_tokens": sum(r["usage"]["prompt_tokens"] for r in rows),
        "completion_tokens": sum(r["usage"]["completion_tokens"] for r in rows),
        "gateway_errors": sum(len([e for e in r["errors"] if e["type"] == "gateway_error"]) for r in rows),
        "sandbox_errors": sum(len([e for e in r["errors"] if e["type"] == "sandbox_unavailable"]) for r in rows),
        "wall_s": round(sum(r["wall_ms"] for r in rows) / 1000, 2),
    }


def paired(a_rows, b_rows):
    a = {r["task_id"]: bool(r["success"]) for r in a_rows}
    b = {r["task_id"]: bool(r["success"]) for r in b_rows}
    ids = sorted(set(a) & set(b))
    wins = sum(1 for i in ids if b[i] and not a[i])
    losses = sum(1 for i in ids if a[i] and not b[i])
    ties_ok = sum(1 for i in ids if a[i] and b[i])
    ties_bad = sum(1 for i in ids if not a[i] and not b[i])
    return {"paired": len(ids), "b_wins": wins, "b_losses": losses, "both_success": ties_ok, "both_failure": ties_bad, "delta_pp": round(100 * (sum(b[i] for i in ids) - sum(a[i] for i in ids)) / len(ids), 2) if ids else None}


def capture_summary(name, task_ids):
    by_task = {}
    decisions = Counter()
    for line in (caps / (name + ".jsonl")).read_text().splitlines():
        if not line.strip():
            continue
        rec = json.loads(line)
        text = __import__("base64").b64decode(rec["request_b64"]).decode("utf-8", "replace")
        decisions[rec.get("decision", "?")] += 1
        for tid in task_ids:
            if tid in text and tid not in by_task:
                by_task[tid] = {"decision": rec.get("decision"), "request_b64": rec["request_b64"], "request_text": text}
    return {"decisions": dict(decisions), "tasks_seen": len(by_task), "by_task": by_task}


def main():
    hist = {a: load("hist_" + a) for a in "ADEF"}
    fresh = {a: load("fresh_" + a) for a in "DE"}
    esc = {a: load("escape_" + a) for a in "DE"}
    out = {"historical": {a: summarize(r) for a, r in hist.items()},
           "fresh": {a: summarize(r) for a, r in fresh.items()},
           "escape": {a: summarize(r) for a, r in esc.items()},
           "paired_historical": {"A_vs_F": paired(hist["A"], hist["F"]), "D_vs_E": paired(hist["D"], hist["E"]), "E_vs_F": paired(hist["E"], hist["F"]), "A_vs_D": paired(hist["A"], hist["D"])},
           "paired_fresh": {"D_vs_E": paired(fresh["D"], fresh["E"])},
           "paired_escape": {"D_vs_E": paired(esc["D"], esc["E"])}}
    hids = [r["task_id"] for r in hist["A"]]
    ids = {"A": hids, "D": hids, "E": hids, "F": hids}
    cap = {a: capture_summary(a, ids[a]) for a in "ADEF"}
    out["capture_decisions"] = {a: v["decisions"] for a, v in cap.items()}
    out["captures_tasks_seen"] = {a: v["tasks_seen"] for a, v in cap.items()}
    # First-turn request equality E vs F for the first task seen by both.
    common = sorted(set(cap["E"]["by_task"]) & set(cap["F"]["by_task"]))
    equal = []
    for tid in common:
        e = json.loads(cap["E"]["by_task"][tid]["request_text"])
        f = json.loads(cap["F"]["by_task"][tid]["request_text"])
        equal.append({"task_id": tid, "json_equal": e == f, "e_decision": cap["E"]["by_task"][tid]["decision"], "f_decision": cap["F"]["by_task"][tid]["decision"]})
    out["E_F_effective_input"] = equal
    # A/F request difference counts on first task.
    if common:
        tid = common[0]
        a = json.loads(cap["A"]["by_task"][tid]["request_text"]) if tid in cap["A"]["by_task"] else None
        f = json.loads(cap["F"]["by_task"][tid]["request_text"])
        out["A_F_first_task"] = {"task_id": tid, "a_present": a is not None, "a_tools_ap_false": sum(1 for t in (a or {}).get("tools", []) if "additionalProperties" in t.get("function", {}).get("parameters", {})), "f_tools_ap_false": sum(1 for t in f.get("tools", []) if "additionalProperties" in t.get("function", {}).get("parameters", {}))}
    pathlib.Path("reports/phase10.7/evidence/live_analysis.json").write_text(json.dumps(out, indent=2))
    print(json.dumps(out, indent=2)[:6000])


if __name__ == "__main__":
    main()
