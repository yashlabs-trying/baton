#!/usr/bin/env python3
"""Paired counterfactual for failure-conditioned MASI recovery.

For each partition with a Direct-original run (D) and a Direct-transformed
run (E, the MASI representation sent directly to the same runtime), the
recovery policy is: send the original request; only if the first response
carries the double-escape signature, regenerate once with the transformed
schema. Under deterministic replay the recovered outcome of a flagged task
is E's outcome on that task, unflagged tasks keep D's outcome. Extra calls
= number of flagged first-turn responses. This is an offline estimate from
recorded runs; live confirmation is required (greedy decoding is not
guaranteed to be bit-reproducible).
usage: recovery_counterfactual.py <evidence dir> <D file> <E file> <label>
"""
import json, os, re, sys
SIG = re.compile(r"\\n(?:  |\t)")


def first_call_args(r):
    ev = r.get("events") if isinstance(r.get("events"), list) else []
    if ev:
        return [e.get("arguments") or {} for e in ev if e.get("turn") == ev[0].get("turn")]
    for m in r.get("transcript") or []:
        if m.get("role") == "assistant" and m.get("tool_calls"):
            out = []
            for tc in m["tool_calls"]:
                try:
                    out.append(json.loads(tc["function"]["arguments"]))
                except Exception:
                    out.append({})
            return out
    return []


def flagged(r):
    return any(isinstance(v, str) and "\n" not in v and SIG.search(v) for a in first_call_args(r) for v in (a or {}).values())


d, fd, fe, label = sys.argv[1:5]
D = {json.loads(l)["task_id"]: json.loads(l) for l in open(os.path.join(d, fd))}
E = {json.loads(l)["task_id"]: json.loads(l) for l in open(os.path.join(d, fe))}
common = sorted(set(D) & set(E))
flag = [t for t in common if flagged(D[t])]
rec = sum((E[t]["success"] if t in flag else D[t]["success"]) for t in common)
fixed = [t for t in flag if E[t]["success"]]
harmed_by_always_on = [t for t in common if D[t]["success"] and not E[t]["success"]]
print(json.dumps({"partition": label, "tasks": len(common), "direct_success": sum(D[t]["success"] for t in common),
                  "always_transformed_success": sum(E[t]["success"] for t in common),
                  "recovery_success_estimate": rec, "first_turn_flagged": len(flag), "flagged_fixed_by_transform": len(fixed),
                  "extra_calls": len(flag), "always_on_regressions_avoided": harmed_by_always_on}))
