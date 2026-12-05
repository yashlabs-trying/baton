#!/usr/bin/env python3
"""Phase B analysis: per-arm success, paired wins/losses/ties vs A, D promotion rule,
repairs, incorrect repairs on fresh controls, tokens per success, 502 classification."""
import json, sys, collections, math
rows = [json.loads(l) for l in open(sys.argv[1])]
OUT = sys.argv[2]
arms = ["A_direct", "B_litellm", "C_baton", "D_baton_repair", "E_direct_client_repair", "F_direct_sequential", "S2_baton_sequential"]
by = {(r["condition"], r["rep"], r["task_id"]): r for r in rows}
tasks = sorted({r["task_id"] for r in rows}, key=lambda t: (next(x["suite"] for x in rows if x["task_id"] == t), t))
suite = {r["task_id"]: r["suite"] for r in rows}
reps = sorted({r["rep"] for r in rows})
def wilson(k, n, z=1.96):
    if n == 0: return (0, 0)
    p = k / n; d = 1 + z * z / n; c = p + z * z / (2 * n); h = z * math.sqrt(p * (1 - p) / n + z * z / (4 * n * n))
    return ((c - h) / d, (c + h) / d)
res = {"per_arm": {}, "paired_vs_A": {}, "per_task": {}, "promotion_D": {}, "errors": {}}
for a in arms:
    rs = [r for r in rows if r["condition"] == a]
    if not rs: continue
    k = sum(r["success"] for r in rs); n = len(rs)
    ok = [r for r in rs if r["success"]]
    res["per_arm"][a] = {
        "n": n, "success": k, "rate": k / n, "wilson95": wilson(k, n),
        "orig20": f'{sum(r["success"] for r in rs if r["suite"]=="realwork20")}/{sum(1 for r in rs if r["suite"]=="realwork20")}',
        "fresh10": f'{sum(r["success"] for r in rs if r["suite"]=="fresh10")}/{sum(1 for r in rs if r["suite"]=="fresh10")}',
        "by_rep": {rp: f'{sum(r["success"] for r in rs if r["rep"]==rp)}/{sum(1 for r in rs if r["rep"]==rp)}' for rp in reps},
        "tokens_total": sum(r["usage"]["total_tokens"] for r in rs),
        "tokens_per_success": sum(r["usage"]["total_tokens"] for r in rs) / max(1, k),
        "turns": sum(r["turns"] for r in rs), "tool_calls": sum(r["tool_calls"] for r in rs),
        "wall_s": sum(r["wall_ms"] for r in rs) / 1000, "wall_s_per_success": sum(r["wall_ms"] for r in rs) / 1000 / max(1, k),
        "gateway_errors": sum(1 for r in rs for e in r["errors"] if e["type"] == "gateway_error"),
        "tool_errors": sum(1 for r in rs for e in r["errors"] if e["type"] == "tool_error"),
        "gateway_repair_events": sum(len(r["gateway_repairs"]) for r in rs), "client_repair_events": sum(len(r["client_repairs"]) for r in rs),
    }
    ge = collections.Counter()
    for r in rs:
        for e in r["errors"]:
            if e["type"] == "gateway_error":
                m = e["message"]; code = "unknown_tool" if "unknown_tool" in m else ("502" if "502" in m else m[:60])
                ge[code] += 1
    res["errors"][a] = dict(ge)
    if a != "A_direct":
        w = l = t = 0; lost = []; won = []
        for rp in reps:
            for tk in tasks:
                x, y = by.get(("A_direct", rp, tk)), by.get((a, rp, tk))
                if not x or not y: continue
                if y["success"] and not x["success"]: w += 1; won.append(f"{tk}@r{rp}")
                elif x["success"] and not y["success"]: l += 1; lost.append(f"{tk}@r{rp}")
                else: t += 1
        res["paired_vs_A"][a] = {"wins": w, "losses": l, "ties": t, "won": won, "lost": lost}
for tk in tasks:
    res["per_task"][tk] = {"suite": suite[tk], **{a: "".join("P" if by.get((a, rp, tk), {}).get("success") else ("F" if (a, rp, tk) in by else "-") for rp in reps) for a in arms}}
creates = [t for t in tasks if "create" in t and suite[t] == "realwork20"]
for rp in reps:
    dw = sum(1 for t in creates if by[("D_baton_repair", rp, t)]["success"] and not by[("A_direct", rp, t)]["success"])
    res["promotion_D"][f"rep{rp}_create_wins"] = f"{dw}/{len(creates)}"
dl = [f"{t}@r{rp}" for rp in reps for t in tasks if by[("A_direct", rp, t)]["success"] and not by[("D_baton_repair", rp, t)]["success"]]
fresh_bad = [f"{t}@r{rp}" for rp in reps for t in tasks if suite[t] == "fresh10" and by[("D_baton_repair", rp, t)]["gateway_repairs"] and not by[("D_baton_repair", rp, t)]["success"]]
res["promotion_D"].update({"creates": creates, "losses_vs_A": dl, "fresh_controls_failing_with_repair": fresh_bad,
    "fresh_controls_repair_activations": sum(len(by[("D_baton_repair", rp, t)]["gateway_repairs"]) for rp in reps for t in tasks if suite[t] == "fresh10")})
p = res["promotion_D"]
p["rule_met"] = all(int(p[f"rep{rp}_create_wins"].split("/")[0]) >= 3 for rp in reps) and not dl and not fresh_bad
json.dump(res, open(OUT, "w"), indent=1)
print(json.dumps({k: v for k, v in res.items() if k != "per_task"}, indent=1)[:6000])
print("\nper-task (rep1rep2):"); print("task".ljust(26), " ".join(a[:6] for a in arms))
for tk, v in res["per_task"].items(): print(tk.ljust(26), " ".join(v[a].ljust(6) for a in arms))
