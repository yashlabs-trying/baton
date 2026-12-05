import glob
import json
import os

R = "reports/phase65/raw"
print("=== functional baton selected ===")
for f in ["functional/functional_matrix_baseline.jsonl", "functional/functional_matrix_optimized_baton_all.jsonl"]:
    p = os.path.join(R, f)
    if not os.path.exists(p):
        continue
    print(f)
    for line in open(p):
        r = json.loads(line)
        if r["mode"] in ("ptool_noindex", "e429", "e500", "e503") and r["arm"] == "baton_baseline":
            print(r["arm"], r["mode"], r["stream"], r["status"], r["tool"], "att", r["upstream_attempts"])

print("=== bench baton ===")
for p in sorted(glob.glob(R + "/bench/*baton*.json")):
    d = json.load(open(p))
    r = d["result"]
    lat = r.get("lat_ms", {})
    tt = r.get("ttft_ms", {})
    print(os.path.basename(p), "ok", r.get("ok"), "p50", lat.get("p50"), "p95", lat.get("p95"),
          "p99", lat.get("p99"), "ttft", tt.get("p50"), "cpu", round(d.get("cpu_ms_per_request", 0), 3),
          "rss", d.get("rss_peak", 0) >> 20, "rps", round(r.get("ok_rps", 0), 1))

print("=== bench goref/litellm selected ===")
for arm in ("goref", "litellm_B"):
    for p in sorted(glob.glob(R + "/bench/baseline_*" + arm + "*.json")):
        d = json.load(open(p))
        r = d["result"]
        lat = r.get("lat_ms", {})
        tt = r.get("ttft_ms", {})
        if (d["mode"] == "okslow" and d["level"] in (50, 500)) or (d["mode"] == "ok" and d["level"] in (1, 8)):
            print(arm, d["mode"], d["level"], "p50", lat.get("p50"), "p99", lat.get("p99"),
                  "ttft", tt.get("p50"), "cpu", round(d.get("cpu_ms_per_request", 0), 3),
                  "rps", round(r.get("ok_rps", 0), 1), "rss", d.get("rss_peak", 0) >> 20)

print("=== overload ===")
for p in sorted(glob.glob(R + "/overload/*.json")):
    d = json.load(open(p))
    r = d["result"]
    lat = r.get("lat_ms", {})
    print(os.path.basename(p), "ok", r.get("ok"), "req", r.get("requests"),
          "goodput", round(r.get("ok_rps", 0), 1), "p50", lat.get("p50"), "p99", lat.get("p99"),
          "status", r.get("status"))

print("=== retry ===")
for p in sorted(glob.glob(R + "/retry/*.json")):
    for r in json.load(open(p)):
        if r["arm"] in ("baton", "litellm_C", "goref"):
            print(os.path.basename(p), r["arm"], r["mode"], "sdk", r["sdk_max_retries"],
                  "att/log", r["attempts_per_logical"], "wall", round(r["wall_s_per_logical"], 2),
                  r["outcomes"])
