#!/usr/bin/env python3
"""Q9/Q10: long sessions and large bodies, with RSS sampling."""
import json
import subprocess
import sys
import threading
import time
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import phase65_common as C  # noqa: E402
from phase65_bench import sample  # noqa: E402

OUT = C.ROOT / "results/phase65/sessions"


class Sampler(threading.Thread):
    def __init__(self, pid):
        super().__init__(daemon=True)
        self.pid = pid
        self.rows = []
        self.stop_flag = threading.Event()

    def run(self):
        t0 = time.time()
        while not self.stop_flag.is_set():
            cpu, rss, fds = sample(self.pid)
            self.rows.append({"t": round(time.time() - t0, 2), "cpu_s": cpu, "rss": rss, "fds": fds})
            self.stop_flag.wait(0.5)


def run_arm(arm, mode, tag):
    proc = None
    try:
        if arm == "baton":
            proc, _ = C.start_baton(mode, tag=tag)
            pid = proc.pid
            port = 8100
        elif arm == "goref":
            proc = C.start_goref()
            pid = proc.pid
            port = 4100
        else:
            proc = C.start_litellm("litellm_B_minimal.yaml")
            pid = proc.pid
            port = 4000
        s = Sampler(pid)
        s.start()
        t0 = time.time()
        p = subprocess.run(["taskset", "-c", "1", str(C.VENV / "bin/python"), str(C.ROOT / "harness/sessions.py"),
                            "--url", "http://127.0.0.1:%d/v1/chat/completions" % port,
                            "--sessions", "20", "--turns", "60", "--obs", "4096", "--model", mode,
                            "--out", str(OUT / ("%s_%s_sessions" % (tag, arm)))],
                           capture_output=True, text=True, timeout=600)
        wall = time.time() - t0
        s.stop_flag.set()
        s.join()
        res = json.loads(p.stdout.strip().splitlines()[-1])
        rss = [r["rss"] for r in s.rows]
        rec = {"tag": tag, "arm": arm, "mode": mode, "wall_s": wall, "result": res,
               "rss_start": rss[0], "rss_peak": max(rss), "rss_end": rss[-1],
               "cpu_s": s.rows[-1]["cpu_s"] - s.rows[0]["cpu_s"], "samples": s.rows}
        (OUT / ("%s_%s_sessions.json" % (tag, arm))).write_text(json.dumps(rec, indent=1), encoding="utf-8")
        print("%-10s %-8s sessions wall=%.1fs ok=%s/%s max_bytes=%d p50_by_decile=%s rss start/peak/end=%d/%d/%dMiB cpu=%.2fs" % (
            tag, arm, wall, res["ok"], res["requests"], res["max_req_bytes"],
            res["latency_ms_by_turn_decile_p50"], rss[0] >> 20, max(rss) >> 20, rss[-1] >> 20,
            s.rows[-1]["cpu_s"] - s.rows[0]["cpu_s"]), flush=True)
    finally:
        if proc is not None:
            C.stop(proc)


def run_large(arm, tag):
    proc = None
    try:
        if arm == "baton":
            proc, _ = C.start_baton("ok", tag=tag)
            url = "http://127.0.0.1:8100/v1/chat/completions"
            pid = proc.pid
        elif arm == "goref":
            proc = C.start_goref()
            url = "http://127.0.0.1:4100/v1/chat/completions"
            pid = proc.pid
        else:
            proc = C.start_litellm("litellm_B_minimal.yaml")
            url = "http://127.0.0.1:4000/v1/chat/completions"
            pid = proc.pid
        for size in (1 << 20, 4 << 20):
            s = Sampler(pid)
            s.start()
            res = C.loadgen(url, ["-model", "ok", "-prompt", str(size), "-c", "4", "-d", "20s", "-warmup", "5s"], timeout=120)
            s.stop_flag.set()
            s.join()
            rss = [r["rss"] for r in s.rows]
            rec = {"tag": tag, "arm": arm, "bytes": size, "result": res,
                   "rss_peak": max(rss), "rss_end": rss[-1], "samples": s.rows}
            (OUT / ("%s_%s_body_%d.json" % (tag, arm, size))).write_text(json.dumps(rec, indent=1), encoding="utf-8")
            lat = res.get("lat_ms") or {}
            print("%-10s %-8s bytes=%d ok=%s/%s rps=%.1f p50=%.1f p99=%.1f rss_peak=%dMiB" % (
                tag, arm, size, res.get("ok"), res.get("requests"), res.get("ok_rps", 0),
                lat.get("p50", -1), lat.get("p99", -1), max(rss) >> 20), flush=True)
    finally:
        if proc is not None:
            C.stop(proc)


def main():
    tag = sys.argv[1] if len(sys.argv) > 1 else "baseline"
    OUT.mkdir(parents=True, exist_ok=True)
    mock = C.start_mock()
    try:
        for arm in ["goref", "baton", "litellm_B"]:
            run_arm(arm, "ok", tag)
        for arm in ["goref", "baton", "litellm_B"]:
            run_large(arm, tag)
    finally:
        C.stop(mock)


if __name__ == "__main__":
    main()
