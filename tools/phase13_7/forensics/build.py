#!/usr/bin/env python3
"""Phase 13.7 forensics over the Phase 13.6 fresh 27-task block (4 arms).

Inputs are the unmodified Phase 13.6 evidence files. Outputs:
  phase13_6_task_forensics.jsonl   one row per task x arm (108 rows)
  failure_first_divergence.jsonl   one row per task x non-direct arm
  transport_error_evidence.jsonl   every gateway/connection error, both blocks
  forensics_summary.json           paired tables, exact tests, families

Classification is per trajectory, from recorded events and verifier output;
nothing is inferred from aggregate scores. Request/response captures, gateway
logs and tunnel logs were not recorded in 13.6; fields that need them are
reported as null with the reason.
"""
import json
import math
import os
import sys

ARMS = ["direct", "litellm", "baton_off", "baton_masi"]


def load(d, name):
    rows = {}
    for line in open(os.path.join(d, name), encoding="utf-8"):
        r = json.loads(line)
        rows[r["task_id"]] = r
    return rows


def sig(e):
    return (e["tool"], json.dumps(e["arguments"], sort_keys=True))


def transport_errors(r):
    return [e for e in r.get("errors", []) if e.get("type") == "gateway_error"]


def wrote_target(r, task):
    path = task["verifier"].get("path") or ("solution.py" if task["verifier"]["kind"] == "python_test" else None)
    return any(e["tool"] == "write_file" and e["arguments"].get("path") == path for e in r["events"]), path


def classify(r, task):
    if r["success"]:
        return "SUCCESS", "verifier passed"
    terr = transport_errors(r)
    reason = r["reason"]
    if terr and not r["events"]:
        return "TRANSPORT", "502 backend_unreachable EOF before the first model turn"
    wrote, path = wrote_target(r, task)
    if terr:
        return "TRANSPORT", "502 backend_unreachable EOF at turn %d; trajectory ended" % len({e['turn'] for e in r['events']})
    if reason.startswith("verifier exception"):
        return "HARNESS", "verifier crashed on the produced artifact (%s)" % reason
    if reason.startswith("missing file"):
        return "MODEL_STOPPED_BEFORE_ARTIFACT", "ended the turn without writing %s" % path
    if reason.startswith("invalid JSON"):
        return "MODEL_INVALID_JSON", "wrote %s that is not JSON (%s)" % (path, reason.split(":", 1)[1].strip()[:60])
    if reason.startswith("assertion failed"):
        if not wrote:
            return "MODEL_STOPPED_BEFORE_ARTIFACT", "tested a fix in run_python but never wrote solution.py"
        return "MODEL_WRONG_SOLUTION", "solution.py written but fails the independent assertion"
    if reason.startswith("key ") or reason == "exact mismatch":
        return "MODEL_WRONG_VALUE", reason
    return "OTHER", reason


def first_divergence(ref, r):
    """Earliest stage at which r departs from the reference (Direct) run."""
    a, b = ref["events"], r["events"]
    terr = transport_errors(r)
    n = min(len(a), len(b))
    k = 0
    while k < n and sig(a[k]) == sig(b[k]) and a[k]["output"] == b[k]["output"]:
        k += 1
    same_prefix_usage = (ref["usage"]["prompt_tokens"] == r["usage"]["prompt_tokens"]
                         and ref["usage"]["completion_tokens"] == r["usage"]["completion_tokens"])
    if k == len(a) == len(b) and not terr and same_prefix_usage and ref["success"] == r["success"]:
        return {"diverged": False, "stage": None, "turn": None, "detail": "identical tool calls, tool results and token usage"}
    turn = b[k]["turn"] if k < len(b) else (a[k]["turn"] if k < len(a) else None)
    if terr and k == len(b):
        t = len({e["turn"] for e in b})
        return {"diverged": True, "stage": "4/6 selected backend / upstream bytes (transport)", "turn": t,
                "detail": "identical up to the failed call; 502 EOF before any response byte; the runner stops on gateway errors"}
    if k < len(a) and k < len(b) and a[k]["tool"] == b[k]["tool"]:
        what = "same tool, different arguments"
    elif k < len(a) and k < len(b):
        what = "different tool (%s vs Direct %s)" % (b[k]["tool"], a[k]["tool"])
    elif k >= len(b):
        what = "ended the turn with no tool call where Direct called %s" % (a[k]["tool"] if k < len(a) else "nothing")
    else:
        what = "called %s where Direct ended the turn" % b[k]["tool"]
    return {"diverged": True, "stage": "9 model generation (input differed at stage 3/7: MASI schema transform -> rendered prompt)"
            if r.get("condition") == "baton_masi" else "9 model generation", "turn": turn, "detail": what}


def mcnemar_exact(b, c):
    n = b + c
    if n == 0:
        return 1.0
    k = min(b, c)
    p = sum(math.comb(n, i) for i in range(0, k + 1)) / 2 ** n
    return min(1.0, 2 * p)


def fisher_two_sided(a, b, c, d):
    """2x2 [[a,b],[c,d]] exact two-sided p."""
    n = a + b + c + d
    r1, c1 = a + b, a + c

    def p(x):
        return math.comb(c1, x) * math.comb(n - c1, r1 - x) / math.comb(n, r1)
    obs = p(a)
    lo, hi = max(0, r1 - (n - c1)), min(r1, c1)
    return min(1.0, sum(p(x) for x in range(lo, hi + 1) if p(x) <= obs * (1 + 1e-9)))


def main():
    ev, manifest, out = sys.argv[1], sys.argv[2], sys.argv[3]
    os.makedirs(out, exist_ok=True)
    tasks = {t["id"]: t for t in json.load(open(manifest, encoding="utf-8"))["tasks"] if t.get("execution_block")}
    R = {a: load(ev, "agent_%s.jsonl" % a) for a in ARMS}
    for a in ARMS:
        for r in R[a].values():
            r["condition"] = a
    rows, divs = [], []
    for tid in sorted(tasks):
        t = tasks[tid]
        for a in ARMS:
            r = R[a][tid]
            cls, why = classify(r, t)
            terr = transport_errors(r)
            rows.append({
                "task_id": tid, "domain": t["domain"], "arm": a,
                "instruction": t["instruction"], "verifier_kind": t["verifier"]["kind"],
                "success": r["success"], "verifier_result": r["reason"][:300],
                "classification": cls, "classification_detail": why,
                "turns": r["turns"], "tool_calls": r["tool_calls"],
                "prompt_tokens": r["usage"]["prompt_tokens"], "completion_tokens": r["usage"]["completion_tokens"],
                "tool_sequence": [e["tool"] for e in r["events"]],
                "first_tool": r["events"][0]["tool"] if r["events"] else None,
                "first_arguments": r["events"][0]["arguments"] if r["events"] else None,
                "transport": {"errors": len(terr), "message": terr[0]["message"][:200] if terr else None,
                              "failed_call_index": len({e['turn'] for e in r['events']}) if terr else None},
                "harness_run_python_import_failures": sum(1 for e in r["events"] if e["tool"] == "run_python" and "ModuleNotFoundError" in e["output"]),
                "effective_model_input": None, "model_text_response": None,
                "unavailable_reason": "13.6 did not record request/response captures; only tool calls, tool results, usage and verifier output exist",
            })
            if a != "direct":
                d = first_divergence(R["direct"][tid], r)
                d.update({"task_id": tid, "arm": a, "direct_success": R["direct"][tid]["success"], "arm_success": r["success"]})
                divs.append(d)
    with open(os.path.join(out, "phase13_6_task_forensics.jsonl"), "w") as f:
        for r in rows:
            f.write(json.dumps(r, sort_keys=True) + "\n")
    with open(os.path.join(out, "failure_first_divergence.jsonl"), "w") as f:
        for d in divs:
            f.write(json.dumps(d, sort_keys=True) + "\n")

    # Transport evidence across fresh and historical blocks.
    terrs = []
    calls = {}
    for block, names in (("fresh", {a: "agent_%s.jsonl" % a for a in ARMS}),
                         ("historical", {a: "hist_%s.jsonl" % a for a in ARMS})):
        for a, fn in names.items():
            n_calls = 0
            for line in open(os.path.join(ev, fn), encoding="utf-8"):
                r = json.loads(line)
                n_calls += r["turns"]
                for e in transport_errors(r):
                    terrs.append({"block": block, "arm": a, "task_id": r["task_id"], "error": e["error"],
                                  "message": e["message"][:240], "task_wall_ms": r.get("wall_ms"),
                                  "calls_before_failure": r["turns"] - 1, "task_success": r["success"]})
            calls[(block, a)] = n_calls
    with open(os.path.join(out, "transport_error_evidence.jsonl"), "w") as f:
        for e in terrs:
            f.write(json.dumps(e, sort_keys=True) + "\n")

    # Paired outcomes.
    def paired(x, y):
        both = sum(R[x][t]["success"] and R[y][t]["success"] for t in tasks)
        xo = sorted(t for t in tasks if R[x][t]["success"] and not R[y][t]["success"])
        yo = sorted(t for t in tasks if R[y][t]["success"] and not R[x][t]["success"])
        neither = sum(not R[x][t]["success"] and not R[y][t]["success"] for t in tasks)
        return {"a": x, "b": y, "both": both, "a_only": xo, "b_only": yo, "neither": neither,
                "mcnemar_exact_p": round(mcnemar_exact(len(xo), len(yo)), 4)}
    pairs = [paired("direct", a) for a in ("litellm", "baton_off", "baton_masi")] + [paired("baton_off", "baton_masi")]
    identical_off = [t for t in tasks if not first_divergence(R["direct"][t], R["baton_off"][t])["diverged"]]
    identical_lite = [t for t in tasks if not first_divergence(R["direct"][t], R["litellm"][t])["diverged"]]
    # Transport-corrected Baton-off: where off is byte-identical to Direct up
    # to the failure, the counterfactual is Direct's recorded outcome.
    off_corrected = sum(R["direct"][t]["success"] if transport_errors(R["baton_off"][t]) else R["baton_off"][t]["success"] for t in tasks)
    fam = {}
    for r in rows:
        if r["classification"] == "SUCCESS":
            continue
        k = (r["arm"], r["classification"])
        fam.setdefault(k, []).append(r["task_id"])
    cls_by_arm = {a: {} for a in ARMS}
    for (a, c), ts in fam.items():
        cls_by_arm[a][c] = sorted(ts)
    err_counts = {}
    for e in terrs:
        err_counts[(e["block"], e["arm"])] = err_counts.get((e["block"], e["arm"]), 0) + 1
    rates = {"%s/%s" % k: {"errors": err_counts.get(k, 0), "calls": v} for k, v in calls.items()}
    d_err = sum(err_counts.get((b, "direct"), 0) for b in ("fresh", "historical"))
    d_calls = sum(calls[(b, "direct")] for b in ("fresh", "historical"))
    b_err = sum(err_counts.get((b, a), 0) for b in ("fresh", "historical") for a in ("baton_off", "baton_masi"))
    b_calls = sum(calls[(b, a)] for b in ("fresh", "historical") for a in ("baton_off", "baton_masi"))
    summary = {
        "tasks": len(tasks),
        "success": {a: sum(R[a][t]["success"] for t in tasks) for a in ARMS},
        "paired": pairs,
        "baton_off_identical_to_direct": sorted(identical_off),
        "baton_off_differs_from_direct": sorted(set(tasks) - set(identical_off)),
        "litellm_identical_to_direct": sorted(identical_lite),
        "baton_off_transport_corrected_success": off_corrected,
        "all_arms_failed": sorted(t for t in tasks if not any(R[a][t]["success"] for a in ARMS)),
        "all_arms_solved": sorted(t for t in tasks if all(R[a][t]["success"] for a in ARMS)),
        "classification_by_arm": cls_by_arm,
        "transport_error_rates": rates,
        "transport_direct_vs_baton": {"direct_errors": d_err, "direct_calls": d_calls, "baton_errors": b_err, "baton_calls": b_calls,
                                      "fisher_exact_p": round(fisher_two_sided(d_err, d_calls - d_err, b_err, b_calls - b_err), 4)},
        "harness_import_failures_by_arm": {a: sum(r["harness_run_python_import_failures"] for r in rows if r["arm"] == a) for a in ARMS},
        "missing_artifacts": ["request/response captures", "gateway logs", "vLLM server logs", "ssh tunnel log (/tmp/tunnel136.log)",
                              "baton-phase13.6-measured-candidate.bundle", "baton-phase13.6-real-validation-reports.zip"],
    }
    json.dump(summary, open(os.path.join(out, "forensics_summary.json"), "w"), indent=1, sort_keys=True)
    print(json.dumps({k: summary[k] for k in ("success", "baton_off_differs_from_direct", "baton_off_transport_corrected_success",
                                              "transport_direct_vs_baton", "harness_import_failures_by_arm")}, indent=1))
    for p in pairs:
        print(p)
    for a in ARMS:
        print(a, {c: len(v) for c, v in cls_by_arm[a].items()})


if __name__ == "__main__":
    main()
