#!/usr/bin/env python3
"""Offline precision/recall of the double-escape signature detector.

Signature (mirrors internal/gateway escape detector): a string argument with
no real newline that contains a literal backslash-n followed by at least two
spaces or a tab (escaped indentation). Evaluated on every recorded tool call
with arguments: Phase 12 GPU traces (A/D/E/F), Phase 13.6 historical (4 arms)
and Phase 13.6 fresh (4 arms). A call is a 'true failure' when the decoded
argument, written to a file, would be broken code: here approximated by the
verifier failing with SyntaxError 'line continuation'.
usage: detector_eval.py <p12 evidence> <p136 evidence> <out.json>
"""
import json, os, re, sys

SIG = re.compile(r"\\n(?:  |\t)")


def flagged(args):
    hits = []
    for k, v in (args or {}).items():
        if isinstance(v, str) and "\n" not in v and SIG.search(v):
            hits.append(k)
    return hits


def calls_from(r):
    out = []
    for e in r.get("events") or []:
        out.append((e.get("turn"), e["tool"], e.get("arguments") or {}))
    for m in r.get("transcript") or []:
        for tc in m.get("tool_calls") or []:
            try:
                a = json.loads(tc["function"]["arguments"])
            except Exception:
                a = {}
            out.append((None, tc["function"]["name"], a))
    return out


def main(p12, p136, outp):
    sets = {}
    for c in "ADEF":
        sets["p12_" + c] = [json.loads(l) for l in open(os.path.join(p12, "gpu_%s.jsonl" % c))]
    for a in ["direct", "litellm", "baton_off", "baton_masi"]:
        sets["p136_hist_" + a] = [json.loads(l) for l in open(os.path.join(p136, "hist_%s.jsonl" % a))]
        sets["p136_fresh_" + a] = [json.loads(l) for l in open(os.path.join(p136, "agent_%s.jsonl" % a))]
    res = {}
    for name, rows in sets.items():
        tp = fp = fn = tn = 0
        flagged_tasks = []
        for r in rows:
            calls = calls_from(r)
            hit = any(flagged(a) for _, _, a in calls)
            broken = (not r.get("success")) and "line continuation" in (r.get("reason") or "")
            if hit and broken: tp += 1
            elif hit and not broken: fp += 1; flagged_tasks.append(r.get("task_id"))
            elif broken and not hit: fn += 1
            else: tn += 1
        res[name] = {"trajectories": len(rows), "tp": tp, "fp": fp, "fn": fn, "tn": tn, "false_positive_tasks": flagged_tasks}
        print(name, res[name])
    json.dump(res, open(outp, "w"), indent=1, sort_keys=True)


if __name__ == "__main__":
    main(*sys.argv[1:4])
