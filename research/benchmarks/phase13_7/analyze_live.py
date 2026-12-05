#!/usr/bin/env python3
"""Preregistered paired analysis for the Phase 13.7 live holdout.

Arms are runner JSONL files (one row per task). Reference arm: A (Direct).
For every other arm, on tasks present in both:
  - paired 2x2 table, exact two-sided McNemar p (binomial on discordant
    pairs) and one-sided p for "arm better than reference";
  - paired success-rate difference with a 95% Newcombe hybrid-score CI
    (method 10, Newcombe 1998);
  - non-inferiority verdict at margin DELTA: lower CI bound > -DELTA;
  - tokens and physical model calls per verified success, with 95% paired
    bootstrap CIs over tasks (10,000 resamples, fixed seed);
  - client-visible transport errors.
Family-level results are reported for every task family in the manifest.
Undefined quantities stay null; nothing is imputed.

usage: analyze_live.py MANIFEST OUT.json A=a.jsonl B=b.jsonl ...
"""
import json
import math
import random
import sys

DELTA = 0.05
Z = 1.959963984540054


def wilson(k, n):
    if n == 0:
        return (None, None)
    p = k / n
    d = 1 + Z * Z / n
    c = (p + Z * Z / (2 * n)) / d
    h = Z * math.sqrt(p * (1 - p) / n + Z * Z / (4 * n * n)) / d
    return c - h, c + h


def newcombe_paired(a, b, c, d):
    """95% CI for p1 - p2 (paired), a=both, b=arm only, c=ref only, d=neither."""
    n = a + b + c + d
    if n == 0:
        return None, None, None
    p1, p2 = (a + b) / n, (a + c) / n
    l1, u1 = wilson(a + b, n)
    l2, u2 = wilson(a + c, n)
    denom = (a + b) * (c + d) * (a + c) * (b + d)
    phi = 0.0 if denom == 0 else (a * d - b * c) / math.sqrt(denom)
    if a * d - b * c > 0:
        phi = max(0.0, (a * d - b * c - n / 2) / math.sqrt(denom)) if denom else 0.0
    diff = p1 - p2
    lo = diff - math.sqrt(max(0.0, (p1 - l1) ** 2 - 2 * phi * (p1 - l1) * (u2 - p2) + (u2 - p2) ** 2))
    hi = diff + math.sqrt(max(0.0, (u1 - p1) ** 2 - 2 * phi * (u1 - p1) * (p2 - l2) + (p2 - l2) ** 2))
    return diff, lo, hi


def binom_tail(k, n):
    return sum(math.comb(n, i) for i in range(k, n + 1)) / 2 ** n if n else 1.0


def mcnemar(b, c):
    n = b + c
    if n == 0:
        return 1.0, 1.0
    two = min(1.0, 2 * min(binom_tail(b, n), binom_tail(c, n)))
    return two, binom_tail(b, n)  # one-sided: arm-only wins >= b


def per_success(rows, key, rng, n_boot=10000):
    def stat(rs):
        s = sum(1 for r in rs if r["success"])
        return sum(key(r) for r in rs) / s if s else None
    point = stat(rows)
    if point is None:
        return None, None, None
    boots = []
    for _ in range(n_boot):
        v = stat([rows[rng.randrange(len(rows))] for _ in rows])
        if v is not None:
            boots.append(v)
    boots.sort()
    return point, boots[int(0.025 * len(boots))], boots[int(0.975 * len(boots)) - 1]


def load(path):
    return {json.loads(l)["task_id"]: json.loads(l) for l in open(path, encoding="utf-8") if l.strip()}


def main():
    manifest, outp = sys.argv[1], sys.argv[2]
    arms = dict(a.split("=", 1) for a in sys.argv[3:])
    fam = {t["id"]: t.get("family") or t.get("domain") for t in json.load(open(manifest))["tasks"]}
    R = {k: load(v) for k, v in arms.items()}
    ref = "A"
    rng = random.Random(1307)
    tokens = lambda r: r["usage"]["prompt_tokens"] + r["usage"]["completion_tokens"]
    calls = lambda r: r["turns"]
    res = {"reference": ref, "delta_noninferiority": DELTA, "arms": {}, "comparisons": {}}
    for k, rows in R.items():
        rs = list(rows.values())
        res["arms"][k] = {"tasks": len(rs), "success": sum(r["success"] for r in rs),
                          "transport_errors": sum(1 for r in rs for e in r.get("errors", []) if e.get("type") == "gateway_error"),
                          "tokens_per_success": per_success(rs, tokens, rng), "calls_per_success": per_success(rs, calls, rng),
                          "by_family": {}}
        for f in sorted(set(fam.values())):
            fr = [r for t, r in rows.items() if fam.get(t) == f]
            if fr:
                res["arms"][k]["by_family"][f] = {"tasks": len(fr), "success": sum(r["success"] for r in fr)}
    for k in R:
        if k == ref:
            continue
        for scope in ["all"] + sorted(set(fam.values())):
            common = [t for t in R[k] if t in R[ref] and (scope == "all" or fam.get(t) == scope)]
            if not common:
                continue
            a = sum(R[k][t]["success"] and R[ref][t]["success"] for t in common)
            b = sum(R[k][t]["success"] and not R[ref][t]["success"] for t in common)
            c = sum(R[ref][t]["success"] and not R[k][t]["success"] for t in common)
            d = len(common) - a - b - c
            two, one = mcnemar(b, c)
            diff, lo, hi = newcombe_paired(a, b, c, d)
            res["comparisons"].setdefault(k, {})[scope] = {
                "n": len(common), "both": a, "arm_only": b, "ref_only": c, "neither": d,
                "arm_only_tasks": sorted(t for t in common if R[k][t]["success"] and not R[ref][t]["success"]),
                "ref_only_tasks": sorted(t for t in common if R[ref][t]["success"] and not R[k][t]["success"]),
                "diff": diff, "ci95": [lo, hi], "mcnemar_two_sided_p": two, "one_sided_p_arm_better": one,
                "noninferior_at_delta": (lo is not None and lo > -DELTA)}
    json.dump(res, open(outp, "w"), indent=1, sort_keys=True)
    for k, v in res["arms"].items():
        print(k, "success %d/%d" % (v["success"], v["tasks"]), "transport_errors", v["transport_errors"],
              "tok/succ", v["tokens_per_success"][0] and round(v["tokens_per_success"][0]))
    for k, v in res["comparisons"].items():
        a = v["all"]
        print(k, "vs", ref, "diff %+.3f CI [%.3f, %.3f]" % (a["diff"], a["ci95"][0], a["ci95"][1]),
              "McNemar p=%.3f" % a["mcnemar_two_sided_p"], "non-inferior" if a["noninferior_at_delta"] else "not shown non-inferior")


if __name__ == "__main__":
    main()
