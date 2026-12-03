#!/usr/bin/env python3
"""Inference waste ledger for the Phase 13.6 fresh block and the Phase 12
historical traces.

Every trajectory's tokens are assigned to exactly one category:
  useful            the trajectory passed the independent verifier
  transport_lost    the trajectory ended on a gateway transport error and
                    failed (tokens before the error bought nothing)
  failed_<family>   the trajectory failed for a model or harness reason
                    (family from tools/phase13_7/forensics classification)
Per-call token splits were not recorded in 13.6 (usage is per task), so
the ledger is per trajectory; call-level fields are counts. Repeated
executions are detected exactly: a tool call whose name, arguments and
result equal an earlier call in the same trajectory.

usage: ledger.py <13.6 evidence dir> <forensics jsonl> <phase12 evidence dir> <out dir>
"""
import json
import os
import sys

ARMS = ["direct", "litellm", "baton_off", "baton_masi"]


def main(ev, forensics, p12, out):
    cls = {(r["task_id"], r["arm"]): r["classification"] for r in map(json.loads, open(forensics))}
    rows = []
    for a in ARMS:
        for line in open(os.path.join(ev, "agent_%s.jsonl" % a)):
            r = json.loads(line)
            c = cls[(r["task_id"], a)]
            cat = "useful" if c == "SUCCESS" else ("transport_lost" if c == "TRANSPORT" else "failed_" + c.lower())
            seen, repeats, repeat_tools = set(), 0, []
            for e in r["events"]:
                k = (e["tool"], json.dumps(e["arguments"], sort_keys=True), e["output"])
                if k in seen:
                    repeats += 1
                    repeat_tools.append(e["tool"])
                seen.add(k)
            imports = sum(1 for e in r["events"] if e["tool"] == "run_python" and "ModuleNotFoundError" in e["output"])
            rows.append({"block": "fresh_13.6", "arm": a, "task_id": r["task_id"], "category": cat,
                         "model_calls": r["turns"], "tool_calls": r["tool_calls"],
                         "prompt_tokens": r["usage"]["prompt_tokens"], "completion_tokens": r["usage"]["completion_tokens"],
                         "cached_tokens_reported": r["usage"]["cached_tokens"],
                         "repeated_identical_tool_calls": repeats, "repeated_tools": repeat_tools,
                         "harness_import_failures": imports, "wall_ms": r["wall_ms"]})
    names = {"A": "baton_masi_off", "D": "direct_original", "E": "direct_transformed", "F": "baton_masi_on"}
    for cond, arm in names.items():
        for line in open(os.path.join(p12, "gpu_%s.jsonl" % cond)):
            r = json.loads(line)
            u = r.get("usage") or {}
            rows.append({"block": "historical_p12", "arm": arm, "task_id": r.get("task_id"),
                         "category": "useful" if r.get("success") else "failed_model",
                         "model_calls": r.get("turns", 0), "tool_calls": r.get("tool_calls", 0),
                         "prompt_tokens": u.get("prompt_tokens", 0), "completion_tokens": u.get("completion_tokens", 0),
                         "cached_tokens_reported": None, "repeated_identical_tool_calls": None, "repeated_tools": [],
                         "harness_import_failures": None, "wall_ms": r.get("wall_ms")})
    os.makedirs(out, exist_ok=True)
    with open(os.path.join(out, "inference_waste_ledger.jsonl"), "w") as f:
        for r in rows:
            f.write(json.dumps(r, sort_keys=True) + "\n")
    summary = {}
    for r in rows:
        k = r["block"] + "/" + r["arm"]
        s = summary.setdefault(k, {"tasks": 0, "successes": 0, "model_calls": 0, "tokens": 0, "by_category": {},
                                   "repeated_identical_tool_calls": 0, "harness_import_failures": 0})
        t = r["prompt_tokens"] + r["completion_tokens"]
        s["tasks"] += 1
        s["successes"] += r["category"] == "useful"
        s["model_calls"] += r["model_calls"]
        s["tokens"] += t
        c = s["by_category"].setdefault(r["category"], {"trajectories": 0, "tokens": 0, "model_calls": 0})
        c["trajectories"] += 1
        c["tokens"] += t
        c["model_calls"] += r["model_calls"]
        s["repeated_identical_tool_calls"] += r["repeated_identical_tool_calls"] or 0
        s["harness_import_failures"] += r["harness_import_failures"] or 0
    for s in summary.values():
        useful = s["by_category"].get("useful", {}).get("tokens", 0)
        s["failed_trajectory_token_share"] = round(1 - useful / s["tokens"], 4) if s["tokens"] else None
        s["tokens_per_success"] = round(s["tokens"] / s["successes"], 1) if s["successes"] else None
        s["calls_per_success"] = round(s["model_calls"] / s["successes"], 2) if s["successes"] else None
    json.dump(summary, open(os.path.join(out, "inference_waste_summary.json"), "w"), indent=1, sort_keys=True)
    for k, s in sorted(summary.items()):
        print(k, "succ %d/%d tokens %d failed-share %s tok/succ %s calls/succ %s repeats %d import-fail %d" % (
            s["successes"], s["tasks"], s["tokens"], s["failed_trajectory_token_share"], s["tokens_per_success"],
            s["calls_per_success"], s["repeated_identical_tool_calls"], s["harness_import_failures"]))
        print("    ", {c: (v["trajectories"], v["tokens"]) for c, v in sorted(s["by_category"].items())})


if __name__ == "__main__":
    main(*sys.argv[1:5])
