"""Summarize Stage C raw loadgen JSON + CPU/RSS samples into a qualification
artifact. Repetitions are kept; medians are reported."""
import glob
import json
import os
import statistics

BASE = os.path.join(os.path.dirname(__file__), "..", "..", "reports", "qualification3", "evidence", "perf")
RAW = os.path.join(BASE, "raw")


def load_meta():
    meta = {}
    with open(os.path.join(RAW, "meta.tsv"), encoding="utf-8") as f:
        header = f.readline().rstrip("\n").split("\t")
        for line in f:
            vals = line.rstrip("\n").split("\t")
            row = dict(zip(header, vals))
            key = (row["arm"], row["workload"], row["repeat"])
            meta[key] = row
    return meta


def main():
    meta = load_meta()
    rows = []
    for path in glob.glob(os.path.join(RAW, "*.json")):
        name = os.path.basename(path)[:-5]
        parts = name.split("_")
        arm = parts[0]
        if parts[-1].startswith("r") and parts[-1][1:].isdigit():
            rep = parts[-1][1:]
            workload = "_".join(parts[1:-1])
        else:
            rep = "1"
            workload = "_".join(parts[1:])
        with open(path, encoding="utf-8") as f:
            s = json.load(f)
        m = meta.get((arm, workload, rep), {})
        attempts = s.get("requests") or (s.get("ok", 0) + len(s.get("errors", {})))
        ticks = int(m.get("cpu_ticks", "0") or 0)
        rss = int(m.get("rss_kb", "0") or 0)
        lat = s.get("lat_ms") or {}
        rows.append({
            "arm": arm, "workload": workload, "repeat": int(rep),
            "requests": s.get("requests", attempts), "ok": s.get("ok", 0),
            "errors": len(s.get("errors", {})), "status": s.get("status", {}),
            "wall_s": s.get("wall_s", 0), "rps": s.get("ok_rps", 0),
            "p50": lat.get("p50", -1), "p95": lat.get("p95", -1), "p99": lat.get("p99", -1),
            "cpu_ms_per_req": (ticks * 10.0 / attempts) if attempts else None,
            "peak_rss_kb": rss,
        })
    groups = {}
    for r in rows:
        groups.setdefault((r["arm"], r["workload"]), []).append(r)
    summary = []
    for (arm, workload), rs in sorted(groups.items()):
        def med(k):
            vals = [r[k] for r in rs if r.get(k) is not None]
            return statistics.median(vals) if vals else None
        summary.append({
            "arm": arm, "workload": workload, "reps": len(rs),
            "p50_ms": med("p50"), "p95_ms": med("p95"), "p99_ms": med("p99"),
            "rps": med("rps"), "cpu_ms_per_req": med("cpu_ms_per_req"),
            "peak_rss_kb": med("peak_rss_kb"), "ok": med("ok"), "errors": med("errors"),
        })
    # overhead vs minimal Go reference A
    ref = {(r["arm"], r["workload"]): r for r in summary}["A", None] if False else {}
    ref = {r["workload"]: r for r in summary if r["arm"] == "A"}
    for r in summary:
        a = ref.get(r["workload"])
        r["p50_ratio_vs_A"] = (r["p50_ms"] / a["p50_ms"]) if a and r["p50_ms"] and a["p50_ms"] > 0 else None
        r["cpu_ratio_vs_A"] = (r["cpu_ms_per_req"] / a["cpu_ms_per_req"]) if a and r["cpu_ms_per_req"] and a["cpu_ms_per_req"] else None
    out = {"hardware": "WSL2 Ubuntu, Intel i5-1155G7, Go 1.27 linux, LiteLLM 1.111.1 proxy",
           "summary": summary, "raw": rows}
    os.makedirs(os.path.join(os.path.dirname(__file__), "..", "..", "reports", "qualification3", "evidence"), exist_ok=True)
    path = os.path.join(os.path.dirname(__file__), "..", "..", "reports", "qualification3", "evidence", "gateway_performance.json")
    with open(path, "w", encoding="utf-8") as f:
        json.dump(out, f, indent=1)
    cols = ["arm", "workload", "p50_ms", "p95_ms", "p99_ms", "rps", "cpu_ms_per_req", "peak_rss_kb", "p50_ratio_vs_A"]
    print("\t".join(cols))
    for r in summary:
        print("\t".join(str(round(r[c], 3)) if isinstance(r[c], float) else str(r[c]) for c in cols))
    print("wrote", path)


if __name__ == "__main__":
    main()

