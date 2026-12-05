#!/usr/bin/env python3
"""Aggregate raw results into data/benchmark_results.json and print markdown tables."""
import glob, json, os, statistics as st, re

R = "/home/claude/research"
out = {"environment": {}, "exp1_overhead": [], "exp2_stream": [], "exp3_sweep": [], "exp4_retry": [],
       "exp5_cancel": {}, "exp6_overload": [], "exp7_sessions": [], "exp7_bodies": [], "functional": {},
       "security_ssrf": {}, "sdk_global_retries": None, "idle_cpu": None}


def load(prefix):
    j = json.load(open(prefix + ".json"))
    p = json.load(open(prefix + ".proc.json")) if os.path.exists(prefix + ".proc.json") else {}
    return j, p


def row(prefix):
    j, p = load(prefix)
    return {"run": os.path.basename(prefix), "arm": p.get("arm"), "requests": j.get("requests"), "ok": j.get("ok"),
            "ok_rps": round(j.get("ok_rps", 0), 2), "lat_ms": j.get("lat_ms"), "ttft_ms": j.get("ttft_ms"),
            "errors": j.get("errors"), "status": j.get("status"), "tool": j.get("tool"),
            "cpu_ms_per_request": round(p.get("cpu_ms_per_request", float("nan")), 3),
            "cpu_s_total": round(p.get("cpu_s_total", float("nan")), 3),
            "rss_start_mib": (p.get("rss_start", 0) >> 20), "rss_peak_mib": (p.get("rss_peak", 0) >> 20),
            "rss_final_mib": (p.get("rss_final", 0) >> 20), "fds_peak": p.get("fds_peak"),
            "upstream_attempts": sum(p.get("upstream", {}).get("attempts", {}).values()) if p else None}


for f in sorted(glob.glob(f"{R}/results/exp1_overhead/*.json")):
    if f.endswith(".proc.json"):
        continue
    out["exp1_overhead"].append(row(f[:-5]))
for d, k in (("exp2_stream", "exp2_stream"), ("exp3_sweep", "exp3_sweep"), ("exp6_overload", "exp6_overload")):
    for f in sorted(glob.glob(f"{R}/results/{d}/*.json")):
        if not f.endswith(".proc.json"):
            out[k].append(row(f[:-5]))
for f in sorted(glob.glob(f"{R}/results/exp7_sessions/*.json")):
    if f.endswith(".proc.json"):
        continue
    j, p = load(f[:-5])
    r = {"run": os.path.basename(f[:-5]), "arm": p.get("arm"), "result": j,
         "cpu_ms_per_request": round(p.get("cpu_ms_per_request", 0), 3),
         "rss_mib": {k: p.get(k, 0) >> 20 for k in ("rss_start", "rss_peak", "rss_end_load", "rss_final")}}
    (out["exp7_bodies"] if "body" in f else out["exp7_sessions"]).append(r)
for f in glob.glob(f"{R}/results/exp4_retry/*.json"):
    out["exp4_retry"] += json.load(open(f))
for f in glob.glob(f"{R}/results/exp5_cancel/*_upstream.json"):
    arm = os.path.basename(f).replace("_upstream.json", "")
    out["exp5_cancel"][arm] = {"upstream": json.load(open(f)),
                               "client": json.load(open(f.replace("_upstream", "_client")))}
for f in glob.glob(f"{R}/results/functional/*.jsonl"):
    out["functional"][os.path.basename(f)[:-6]] = [json.loads(l) for l in open(f)]
for f in glob.glob(f"{R}/results/security/ssrf_*.json"):
    out["security_ssrf"][os.path.basename(f)[5:-5]] = json.load(open(f))
if os.path.exists(f"{R}/results/sdk/global_num_retries.json"):
    try:
        out["sdk_global_retries"] = json.load(open(f"{R}/results/sdk/global_num_retries.json"))
    except Exception:
        pass
if os.path.exists(f"{R}/results/idle_cpu.json"):
    out["idle_cpu"] = json.load(open(f"{R}/results/idle_cpu.json"))
os.makedirs(f"{R}/data", exist_ok=True)
json.dump(out, open(f"{R}/data/benchmark_results.json", "w"), indent=1)

# ---- summaries
def agg(rows, key):
    g = {}
    for r in rows:
        m = re.match(key, r["run"])
        if m:
            g.setdefault(m.group(1), []).append(r)
    return g

print("## Exp1 (non-stream, 1 KiB prompt, 30 s x 3 reps)")
print("| arm | conc | ok rps (mean) | p50 ms | p95 ms | p99 ms | CPU ms/req | RSS peak MiB |")
print("|---|---|---|---|---|---|---|---|")
for k, rs in agg(out["exp1_overhead"], r"(.*_c\d+)_r\d").items():
    arm, c = k.rsplit("_c", 1)
    m = lambda f: st.mean(f(r) for r in rs)
    print(f"| {arm} | {c} | {m(lambda r: r['ok_rps']):.1f} | {m(lambda r: r['lat_ms']['p50']):.2f} | {m(lambda r: r['lat_ms']['p95']):.2f} | "
          f"{m(lambda r: r['lat_ms']['p99']):.2f} | {m(lambda r: r['cpu_ms_per_request']):.2f} | {max(r['rss_peak_mib'] for r in rs)} |")
for name in ("exp2_stream", "exp3_sweep", "exp6_overload"):
    print(f"\n## {name}")
    print("| run | ok/req | ok rps | p50 | p95 | p99 | TTFT p50 | TTFT p99 | CPU ms/req | RSS peak | errors |")
    print("|---|---|---|---|---|---|---|---|---|---|---|")
    for r in out[name]:
        print(f"| {r['run']} | {r['ok']}/{r['requests']} | {r['ok_rps']} | {r['lat_ms']['p50']:.1f} | {r['lat_ms']['p95']:.1f} | "
              f"{r['lat_ms']['p99']:.1f} | {r['ttft_ms']['p50']:.1f} | {r['ttft_ms']['p99']:.1f} | {r['cpu_ms_per_request']} | {r['rss_peak_mib']} | {r['errors']} |")
print("\n## exp7")
for r in out["exp7_sessions"] + out["exp7_bodies"]:
    print(r["run"], json.dumps(r["result"])[:300], r["rss_mib"], r["cpu_ms_per_request"])
print("\n## exp4 retry")
for r in out["exp4_retry"]:
    print(r["arm"], "sdk", r["sdk_max_retries"], r["model"], "att/logical", r["attempts_per_logical"], "wall_s", round(r["wall_s_per_logical"], 2), r["outcomes"])
print("\n## exp5 cancel")
for k, v in out["exp5_cancel"].items():
    print(k, v["upstream"])
print("\n## ssrf")
for k, v in out["security_ssrf"].items():
    print(k, [(x["case"], x["status"], x["canary_hits"]) for x in v])
print("\n## sdk", json.dumps(out["sdk_global_retries"]))
