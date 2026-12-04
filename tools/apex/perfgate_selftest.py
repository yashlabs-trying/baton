"""Self-test for perfgate.py: a clean synthetic run must pass; a run with a
5%+ throughput regression and a failed-request sample must fail on exactly
those checks. Run: python3 -I tools/apex/perfgate_selftest.py"""
import json
import os
import subprocess
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))


def rows():
    out = []
    for b in ("rc1", "final"):
        out.append({"label": f"{b}/idle", "rss_kb": 10000})
        for r in (1, 2, 3):
            for c in (1, 8, 32):
                out.append({"label": f"{b}/small/c{c}/r{r}", "rps": 1000, "p50_ms": 1.0, "p99_ms": 3.0, "ok": 100, "failed": 0})
            out.append({"label": f"{b}/stream/c32/r{r}", "rps": 900, "p50_ms": 1.2, "p99_ms": 3.0, "ok": 100, "failed": 0})
            for sz in (1024, 1048576):
                out.append({"label": f"{b}/body{sz}/c4/r{r}", "rps": 100, "p50_ms": 5, "p99_ms": 9, "ok": 100, "failed": 0})
            out.append({"label": f"{b}/rss_after_r{r}", "rss_kb": 12000})
    for r in (1, 2, 3):
        out.append({"label": f"final/catalog120_off/c8/r{r}", "rps": 800, "p50_ms": 2, "p99_ms": 4, "ok": 10, "failed": 0,
                    "forbidden_headers": ["X-Baton-Tool-Catalog-Selected"]})
        out.append({"label": f"final/catalog120_on/c8/r{r}", "rps": 780, "p50_ms": 2.3, "p99_ms": 4, "ok": 10, "failed": 0,
                    "required_headers": ["X-Baton-Tool-Catalog-Selected"]})
        out.append({"label": f"final/structured_observe/c8/r{r}", "rps": 980, "p50_ms": 1.1, "p99_ms": 3, "ok": 10, "failed": 0,
                    "required_headers": ["X-Baton-Response-Validation"]})
    return out


def gate(th, rs):
    d = tempfile.mkdtemp()
    tp, sp = os.path.join(d, "th.json"), os.path.join(d, "s.jsonl")
    json.dump(th, open(tp, "w"))
    open(sp, "w").write("\n".join(json.dumps(r) for r in rs))
    p = subprocess.run([sys.executable, "-I", os.path.join(HERE, "perfgate.py"), tp, sp], capture_output=True, text=True)
    return p.returncode, json.loads(p.stdout)["failed"]


th = json.load(open(os.path.join(HERE, "perf_thresholds.json")))
th["required_labels_min"] = 10
rc, failed = gate(th, rows())
assert rc == 0 and failed == [], (rc, failed)
bad = rows()
for r in bad:
    if r["label"].startswith("final/small/c8/"):
        r["rps"] = 940  # -6%
    if r["label"] == "final/stream/c32/r2":
        r["failed"] = 3
rc, failed = gate(th, bad)
assert rc == 1 and failed == ["no_failed_requests", "small/8/rps"], (rc, failed)
noact = rows()
for r in noact:
    if r["label"].startswith("final/catalog120_on"):
        r.pop("required_headers")
rc, failed = gate(th, noact)
assert rc == 1 and failed == ["catalog/activation_verified"], (rc, failed)
print("perfgate selftest ok")
