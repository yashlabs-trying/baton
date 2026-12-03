#!/usr/bin/env python3
"""Q2/Q3: matched CPU overhead and streaming concurrency for Phase 6.5."""
import json
import os
import subprocess
import sys
import threading
import time
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import phase65_common as C  # noqa: E402

OUT = C.ROOT / "results/phase65/bench"
TCK = os.sysconf("SC_CLK_TCK")


def tree(pid):
    pids, frontier = [pid], [pid]
    while frontier:
        p = frontier.pop()
        try:
            for t in os.listdir("/proc/%d/task" % p):
                with open("/proc/%d/task/%s/children" % (p, t)) as f:
                    for c in f.read().split():
                        pids.append(int(c))
                        frontier.append(int(c))
        except OSError:
            pass
    return pids


def sample(pid):
    cpu, rss, fds = 0.0, 0, 0
    for p in tree(pid):
        try:
            with open("/proc/%d/stat" % p) as f:
                parts = f.read().rsplit(")", 1)[1].split()
            cpu += (int(parts[11]) + int(parts[12])) / TCK
            with open("/proc/%d/status" % p) as f:
                for line in f:
                    if line.startswith("VmRSS:"):
                        rss += int(line.split()[1]) * 1024
            fds += len(os.listdir("/proc/%d/fd" % p))
        except OSError:
            pass
    return cpu, rss, fds


class Sampler(threading.Thread):
    def __init__(self, pid, interval=0.5):
        super().__init__(daemon=True)
        self.pid, self.interval = pid, interval
        self.samples = []
        self.stop_flag = threading.Event()

    def run(self):
        t0 = time.time()
        while not self.stop_flag.is_set():
            cpu, rss, fds = sample(self.pid)
            self.samples.append({"t": round(time.time() - t0, 3), "cpu_s": cpu, "rss": rss, "fds": fds})
            self.stop_flag.wait(self.interval)


def run_arm(arm, mode, level, stream, seconds=20, warmup=5, tag="baseline"):
    C.reset_mock()
    procs = []
    gateway = None
    try:
        if arm == "litellm_B":
            gateway = C.start_litellm("litellm_B_minimal.yaml")
        elif arm == "goref":
            gateway = C.start_goref()
        elif arm == "baton":
            gateway, _ = C.start_baton(mode, regen=(tag == "regen"), tag=tag)
        pid = gateway.pid if gateway else os.getpid()
        sampler = Sampler(pid)
        if gateway:
            sampler.start()
        args = ["-model", mode, "-c", str(level), "-d", "%ds" % seconds, "-warmup", "%ds" % warmup]
        if stream:
            args.append("-stream")
        t0 = time.time()
        if arm == "mock":
            url = "http://127.0.0.1:9000/m/%s/v1/chat/completions" % mode
        elif arm == "baton":
            url = "http://127.0.0.1:8100/v1/chat/completions"
        elif arm == "litellm_B":
            url = "http://127.0.0.1:4000/v1/chat/completions"
        else:
            url = "http://127.0.0.1:4100/v1/chat/completions"
        res = C.loadgen(url, args, timeout=seconds + 60)
        if arm == "mock":
            # Direct arm: measure the mock process, not this script.
            pid = int(open(C.LOGS / "mock.pid").read()) if (C.LOGS / "mock.pid").exists() else 0
        if gateway:
            sampler.stop_flag.set()
            sampler.join()
        rows = sampler.samples
        cpu0 = rows[0]["cpu_s"] if rows else 0
        cpu1 = rows[-1]["cpu_s"] if rows else 0
        peak = max([r["rss"] for r in rows] or [0])
        rec = {
            "arm": arm, "mode": mode, "level": level, "stream": stream,
            "seconds": seconds, "warmup": warmup, "result": res,
            "cpu_s_total": cpu1 - cpu0,
            "cpu_ms_per_request": 1000 * (cpu1 - cpu0) / max(res.get("requests", 1), 1),
            "rss_peak": peak, "fds_peak": max([r["fds"] for r in rows] or [0]),
            "samples": rows,
        }
        OUT.mkdir(parents=True, exist_ok=True)
        name = "%s_%s_%s_c%d.json" % (tag, arm, mode, level)
        (OUT / name).write_text(json.dumps(rec, indent=1), encoding="utf-8")
        lat = res.get("lat_ms") or {}
        ttft = res.get("ttft_ms") or {}
        print("%-8s %-10s c=%-4d stream=%s ok=%s/%s rps=%.1f p50=%.2f p95=%.2f p99=%.2f ttft50=%.1f cpu_ms/req=%.3f rss=%dMiB" % (
            tag, arm, level, stream, res.get("ok"), res.get("requests"), res.get("ok_rps", 0),
            lat.get("p50", -1), lat.get("p95", -1), lat.get("p99", -1), ttft.get("p50", -1),
            rec["cpu_ms_per_request"], peak >> 20), flush=True)
        return rec
    finally:
        for p in procs:
            C.stop(p)
        if gateway is not None:
            C.stop(gateway)


def main():
    tag = sys.argv[1] if len(sys.argv) > 1 else "baseline"
    mock = C.start_mock()
    try:
        open(C.LOGS / "mock.pid", "w").write(str(mock.pid))
        arms = sys.argv[2].split(",") if len(sys.argv) > 2 else ["mock", "goref", "baton", "litellm_B"]
        # Q2 non-streaming overhead
        for arm in arms:
            for level in (1, 8):
                for rep in range(2):
                    run_arm(arm, "ok", level, False, seconds=20, warmup=5, tag=tag + "_q2r%d" % rep)
        # Q3 streaming sweep
        for arm in arms:
            for level in (1, 10, 25, 50, 100, 250, 500):
                run_arm(arm, "okslow", level, True, seconds=20, warmup=5, tag=tag + "_q3")
    finally:
        C.stop(mock)


if __name__ == "__main__":
    main()


