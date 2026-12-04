"""Evaluate performance samples against the preregistered thresholds.

    python3 -I tools/apex/perfgate.py tools/apex/perf_thresholds.json performance_samples.jsonl > perf_gate.json

Exit 0 only if every comparison passes, every throughput sample has failed == 0,
and enough samples exist. Writes one JSON report to stdout.
"""
import json
import re
import statistics
import sys


def load(path):
    rows = []
    with open(path) as f:
        for line in f:
            line = line.strip()
            if line:
                rows.append(json.loads(line))
    return rows


def med(xs):
    return statistics.median(xs) if xs else None


def main():
    th = json.load(open(sys.argv[1]))
    rows = load(sys.argv[2])
    report = {"checks": [], "pass": True}

    def check(name, ok, **detail):
        report["checks"].append(dict(name=name, pass_=bool(ok), **detail))
        if not ok:
            report["pass"] = False

    tput = [r for r in rows if "rps" in r]
    check("sample_count", len(tput) >= th["required_labels_min"], samples=len(tput))
    bad = [r["label"] for r in tput if r.get("failed", 0) != 0 or r.get("ok", 0) == 0]
    check("no_failed_requests", not bad, failing_labels=bad[:50])

    def series(pattern):
        rx = re.compile(pattern)
        out = {}
        for r in tput:
            m = rx.match(r["label"])
            if m:
                key = m.group(1) if m.groups() else "_"
                out.setdefault(key, []).append(r)
        return out

    b, c = th["baseline"], th["candidate"]
    for gname, g in th["groups"].items():
        base = series(g["match"].replace("{b}", b))
        cand = series(g["match"].replace("{b}", c))
        if not base or set(base) != set(cand):
            check(f"{gname}/coverage", False, baseline=sorted(base), candidate=sorted(cand))
            continue
        for key in sorted(base, key=lambda k: int(k)):
            br, cr = base[key], cand[key]
            brps, crps = med([x["rps"] for x in br]), med([x["rps"] for x in cr])
            bp50, cp50 = med([x["p50_ms"] for x in br]), med([x["p50_ms"] for x in cr])
            bp99, cp99 = med([x["p99_ms"] for x in br]), med([x["p99_ms"] for x in cr])
            check(f"{gname}/{key}/rps", crps >= g["rps_min_ratio"] * brps, baseline=brps, candidate=crps, min_ratio=g["rps_min_ratio"])
            check(f"{gname}/{key}/p50", cp50 <= g["p50_max_ratio"] * bp50 + g["p50_slack_ms"], baseline=bp50, candidate=cp50)
            check(f"{gname}/{key}/p99", cp99 <= g["p99_max_ratio"] * bp99 + g["p99_slack_ms"], baseline=bp99, candidate=cp99)

    def rss(label_rx):
        rx = re.compile(label_rx)
        return [r["rss_kb"] for r in rows if "rss_kb" in r and rx.match(r["label"]) and r["rss_kb"]]

    bi, ci = rss(f"^{b}/idle$"), rss(f"^{c}/idle$")
    check("rss_idle", bool(bi and ci) and med(ci) <= th["rss_idle_max_ratio"] * med(bi), baseline=med(bi), candidate=med(ci))
    ba, ca = rss(f"^{b}/rss_after_r\\d+$"), rss(f"^{c}/rss_after_r\\d+$")
    check("rss_after_load", bool(ba and ca) and med(ca) <= th["rss_after_load_max_ratio"] * med(ba), baseline=med(ba), candidate=med(ca))

    cat = th["catalog"]
    off = [r for r in tput if re.fullmatch(cat["off"], r["label"])]
    on = [r for r in tput if re.fullmatch(cat["on"], r["label"])]
    if off and on:
        check("catalog/p50_overhead", med([x["p50_ms"] for x in on]) <= med([x["p50_ms"] for x in off]) + cat["on_p50_max_extra_ms"],
              off=med([x["p50_ms"] for x in off]), on=med([x["p50_ms"] for x in on]))
        check("catalog/rps", med([x["rps"] for x in on]) >= cat["on_rps_min_ratio"] * med([x["rps"] for x in off]),
              off=med([x["rps"] for x in off]), on=med([x["rps"] for x in on]))
        check("catalog/activation_verified", all("X-Baton-Tool-Catalog-Selected" in (x.get("required_headers") or []) for x in on)
              and all("X-Baton-Tool-Catalog-Selected" in (x.get("forbidden_headers") or []) for x in off))
    else:
        check("catalog/present", False)

    st = th["structured"]
    s_on = [r for r in tput if re.fullmatch(st["label"], r["label"])]
    s_pl = [r for r in tput if re.fullmatch(st["plain"], r["label"])]
    if s_on and s_pl:
        check("structured/p50_overhead", med([x["p50_ms"] for x in s_on]) <= med([x["p50_ms"] for x in s_pl]) + st["p50_max_extra_ms"],
              plain=med([x["p50_ms"] for x in s_pl]), structured=med([x["p50_ms"] for x in s_on]))
        check("structured/activation_verified", all("X-Baton-Response-Validation" in (x.get("required_headers") or []) for x in s_on))
    else:
        check("structured/present", False)

    for ch in report["checks"]:
        ch["pass"] = ch.pop("pass_")
    report["failed"] = [ch["name"] for ch in report["checks"] if not ch["pass"]]
    json.dump(report, sys.stdout, indent=1)
    print()
    sys.exit(0 if report["pass"] else 1)


if __name__ == "__main__":
    main()
