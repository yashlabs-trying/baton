"""Paired analysis (preregistered in report 06).

For each (intervention arm, baseline arm) over fully paired (task, repeat) units:
  wins / losses / both-success / both-failure, success-rate difference with a 95% CI
  (Newcombe hybrid score interval for paired proportions, method 10), exact McNemar
  p-value, Holm adjustment across the family of comparisons, non-inferiority against a
  preregistered margin (default -5 pp) and tokens per verified success with a bootstrap CI
  (resampling tasks, so repeated template variants are not treated as independent).
"""
import math
import random
from collections import defaultdict


def mcnemar_exact(b, c):
    n = b + c
    if n == 0:
        return 1.0
    k = min(b, c)
    p = sum(math.comb(n, i) for i in range(0, k + 1)) / 2 ** n
    return min(1.0, 2 * p)


def wilson(x, n, z=1.959963984540054):
    if n == 0:
        return (0.0, 1.0)
    p = x / n
    d = 1 + z * z / n
    c = (p + z * z / (2 * n)) / d
    h = z * math.sqrt(p * (1 - p) / n + z * z / (4 * n * n)) / d
    return (c - h, c + h)


def newcombe_paired(a, b, c, d):
    """a: both success, b: intervention-only success, c: baseline-only success, d: both fail.
    Returns (diff, lo, hi) for p_intervention - p_baseline."""
    n = a + b + c + d
    if n == 0:
        return (0.0, -1.0, 1.0)
    p1, p2 = (a + b) / n, (a + c) / n
    l1, u1 = wilson(a + b, n)
    l2, u2 = wilson(a + c, n)
    diff = p1 - p2
    denom = (a + b) * (c + d) * (a + c) * (b + d)
    phi = 0.0 if denom == 0 else (a * d - b * c) / math.sqrt(denom)
    if a * d - b * c > 0:
        phi = max(0.0, (max(a * d - b * c - n / 2, 0)) / math.sqrt(denom)) if denom else 0.0
    dl = math.sqrt(max(0.0, (p1 - l1) ** 2 - 2 * phi * (p1 - l1) * (u2 - p2) + (u2 - p2) ** 2))
    du = math.sqrt(max(0.0, (u1 - p1) ** 2 - 2 * phi * (u1 - p1) * (p2 - l2) + (p2 - l2) ** 2))
    return (diff, diff - dl, diff + du)


def holm(pvals):
    order = sorted(range(len(pvals)), key=lambda i: pvals[i])
    adj = [0.0] * len(pvals)
    running = 0.0
    m = len(pvals)
    for rank, i in enumerate(order):
        running = max(running, min(1.0, (m - rank) * pvals[i]))
        adj[i] = running
    return adj


def paired(outcomes, arm, base, margin=-0.05):
    """outcomes: list of dicts with arm, task_id, repeat, success, tokens"""
    by = defaultdict(dict)
    for o in outcomes:
        by[(o["task_id"], o.get("repeat", 0))][o["arm"]] = o
    a = b = c = d = 0
    units = []
    for key, v in by.items():
        if arm in v and base in v:
            x, y = v[arm]["success"], v[base]["success"]
            a += x and y
            b += x and not y
            c += y and not x
            d += (not x) and (not y)
            units.append((key[0], v[arm], v[base]))
    diff, lo, hi = newcombe_paired(a, b, c, d)
    return {"arm": arm, "baseline": base, "paired_units": a + b + c + d, "intervention_wins": b, "baseline_wins": c,
            "both_success": a, "both_failure": d, "diff": round(diff, 4), "ci95": [round(lo, 4), round(hi, 4)],
            "mcnemar_p": mcnemar_exact(b, c), "noninferior_at_margin": lo > margin, "margin": margin,
            "tokens_per_success": tokens_per_success(units)}


def tokens_per_success(units, reps=2000, seed=7):
    def tps(sample, side):
        tok = sum(u[side]["tokens"] for u in sample)
        s = sum(u[side]["success"] for u in sample)
        return tok / s if s else float("inf")
    if not units:
        return None
    rng = random.Random(seed)
    tasks = sorted({u[0] for u in units})
    groups = defaultdict(list)
    for u in units:
        groups[u[0]].append(u)
    ratios = []
    for _ in range(reps):
        samp = [x for t in (rng.choice(tasks) for _ in tasks) for x in groups[t]]
        i, j = tps(samp, 1), tps(samp, 2)
        if math.isfinite(i) and math.isfinite(j) and j > 0:
            ratios.append(i / j)
    ratios.sort()
    point_i, point_j = tps(units, 1), tps(units, 2)
    return {"intervention": point_i, "baseline": point_j,
            "ratio": (point_i / point_j) if math.isfinite(point_i) and math.isfinite(point_j) and point_j else None,
            "ratio_ci95": [ratios[int(0.025 * len(ratios))], ratios[int(0.975 * len(ratios)) - 1]] if len(ratios) > 40 else None}


def family(comparisons):
    adj = holm([x["mcnemar_p"] for x in comparisons])
    for x, p in zip(comparisons, adj):
        x["holm_p"] = p
    return comparisons


def classify(stage, comp, alpha=0.05):
    """Map a comparison to the spec's labels for the stage it was run in."""
    if comp["diff"] < 0 and comp["ci95"][1] < 0:
        return "REFUTED"
    if stage == "B":
        return "PROMISING SCREENING RESULT" if comp["diff"] > 0 and comp["intervention_wins"] > comp["baseline_wins"] else "NO MEASURABLE BENEFIT"
    if stage == "C":
        return "REPLICATED DEVELOPMENT RESULT" if comp["holm_p"] < alpha and comp["diff"] > 0 else "NO MEASURABLE BENEFIT"
    if stage == "D":
        return "INDEPENDENT HOLDOUT IMPROVEMENT" if comp["holm_p"] < alpha and comp["diff"] > 0 else "NO MEASURABLE BENEFIT"
    return "NO MEASURABLE BENEFIT"
