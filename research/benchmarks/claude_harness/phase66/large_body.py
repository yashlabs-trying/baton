#!/usr/bin/env python3
"""Phase 6.6 large-body before/after with the same mock and host."""
import json
import sys
from pathlib import Path

sys.path.insert(0, "/mnt/c/Users/yashs/baton-phase6-6/benchmarks/claude_harness/phase65")
import phase65_common as C  # noqa: E402
from phase65_bench import Sampler  # noqa: E402

ROOT = Path("/mnt/c/Users/yashs/baton-phase6-6")
OUT = Path("/home/yashs/baton-qual1-research/results/phase66/large")


def config(name, port=8100):
    p = C.baton_config("ok", port=port, path=Path("/home/yashs/baton-qual1-research/configs") / (name + ".yaml"))
    s = p.read_text().replace('aliases: ["ok"]', 'aliases: ["ok", "mock"]')
    p.write_text(s)
    return p


def start(binname, cfg):
    proc = C.start(["/home/yashs/baton-qual1-research/harness/bin/" + binname, "-config", str(cfg)],
                   "baton_" + binname + ".log", pin=0)
    if not C.wait_http("http://127.0.0.1:8100/healthz"):
        C.stop(proc)
        raise RuntimeError("baton " + binname + " failed")
    return proc


def main():
    OUT.mkdir(parents=True, exist_ok=True)
    mock = C.start_mock()
    try:
        arms = [("mock", None, "ok"), ("goref", None, "ok"), ("baton_old", "baton_old", "mock"), ("baton_new", "baton_new", "mock")]
        for arm, binname, model in arms:
            proc = None
            try:
                if arm == "goref":
                    proc = C.start_goref()
                    url = "http://127.0.0.1:4100/v1/chat/completions"
                    pid = proc.pid
                elif arm == "mock":
                    url = "http://127.0.0.1:9000/m/ok/v1/chat/completions"
                    pid = mock.pid
                else:
                    cfg = config(arm)
                    proc = start(binname, cfg)
                    url = "http://127.0.0.1:8100/v1/chat/completions"
                    pid = proc.pid
                for size, secs in ((100 << 10, 15), (1 << 20, 20), (4 << 20, 20)):
                    s = Sampler(pid)
                    s.start()
                    res = C.loadgen(url, ["-model", model, "-prompt", str(size), "-c", "4",
                                          "-d", str(secs) + "s", "-warmup", "3s"], timeout=secs + 60)
                    s.stop_flag.set()
                    s.join()
                    rss = [r["rss"] for r in s.samples] or [0]
                    rec = {"arm": arm, "bytes": size, "result": res, "rss_peak": max(rss)}
                    (OUT / ("%s_%d.json" % (arm, size))).write_text(json.dumps(rec, indent=1))
                    lat = res.get("lat_ms") or {}
                    print("%-10s %-8d ok=%s/%s rps=%.1f p50=%.1f p99=%.1f rss=%dMiB" % (
                        arm, size, res.get("ok"), res.get("requests"), res.get("ok_rps", 0),
                        lat.get("p50", -1), lat.get("p99", -1), max(rss) >> 20), flush=True)
            finally:
                if proc is not None:
                    C.stop(proc)
    finally:
        C.stop(mock)


if __name__ == "__main__":
    main()
