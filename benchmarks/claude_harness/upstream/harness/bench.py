#!/usr/bin/env python3
"""Runs one loadgen experiment against a running arm while sampling the arm's
process tree for CPU time and RSS from /proc. Writes <out>.json/.csv (loadgen) and
<out>.proc.json (resource samples). Usage:
  bench.py --arm litellm_litellm_B_minimal --port 4000 --out results/x/y -- <loadgen args>
"""
import argparse, json, os, subprocess, threading, time, urllib.request

R = "/home/claude/research"
TCK = os.sysconf("SC_CLK_TCK")


def tree(pid):
    pids, frontier = [pid], [pid]
    while frontier:
        p = frontier.pop()
        try:
            for t in os.listdir(f"/proc/{p}/task"):
                with open(f"/proc/{p}/task/{t}/children") as f:
                    for c in f.read().split():
                        pids.append(int(c)); frontier.append(int(c))
        except OSError:
            pass
    return pids


def sample(pid):
    cpu, rss, fds = 0.0, 0, 0
    for p in tree(pid):
        try:
            with open(f"/proc/{p}/stat") as f:
                parts = f.read().rsplit(")", 1)[1].split()
            cpu += (int(parts[11]) + int(parts[12])) / TCK
            with open(f"/proc/{p}/status") as f:
                for line in f:
                    if line.startswith("VmRSS:"):
                        rss += int(line.split()[1]) * 1024
            fds += len(os.listdir(f"/proc/{p}/fd"))
        except OSError:
            pass
    return cpu, rss, fds


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--arm", required=True)
    ap.add_argument("--port", type=int, required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--path", default="/v1/chat/completions")
    ap.add_argument("--driver", default="loadgen", choices=["loadgen", "sessions"])
    ap.add_argument("--interval", type=float, default=1.0)
    ap.add_argument("--post-idle", type=float, default=0.0, help="keep sampling after load ends")
    ap.add_argument("lg", nargs=argparse.REMAINDER)
    a = ap.parse_args()
    os.makedirs(os.path.dirname(a.out), exist_ok=True)
    pid = int(open(f"{R}/logs/{a.arm}.pid").read())
    urllib.request.urlopen(urllib.request.Request("http://127.0.0.1:9000/reset", method="POST")).read()
    samples, stop = [], threading.Event()
    t0 = time.time()

    def loop():
        while not stop.is_set():
            c, r, fd = sample(pid)
            samples.append({"t": round(time.time() - t0, 3), "cpu_s": c, "rss": r, "fds": fd})
            stop.wait(a.interval)

    th = threading.Thread(target=loop, daemon=True); th.start()
    lg = [x for x in a.lg if x != "--"]
    cpu0 = sample(pid)[0]
    if a.driver == "sessions":
        cmd = ["taskset", "-c", "1", f"{R}/venv-litellm/bin/python", f"{R}/harness/sessions.py",
               "--url", f"http://127.0.0.1:{a.port}{a.path}", "--out", a.out, *lg]
    else:
        cmd = ["taskset", "-c", "1", f"{R}/harness/bin/loadgen",
               "-url", f"http://127.0.0.1:{a.port}{a.path}", "-out", a.out, *lg]
    p = subprocess.run(cmd, capture_output=True, text=True)
    cpu1 = sample(pid)[0]
    t_load_end = time.time() - t0
    if a.post_idle:
        time.sleep(a.post_idle)
    stop.set(); th.join()
    res = json.loads(p.stdout.strip().splitlines()[-1] if a.driver == "sessions" else p.stdout)
    mock = json.loads(urllib.request.urlopen("http://127.0.0.1:9000/stats").read())
    rss = [s["rss"] for s in samples]
    proc = {"arm": a.arm, "cpu_s_total": cpu1 - cpu0,
            "cpu_ms_per_request": 1000 * (cpu1 - cpu0) / max(res["requests"], 1),
            "rss_start": rss[0], "rss_peak": max(rss), "rss_end_load": [s["rss"] for s in samples if s["t"] <= t_load_end][-1],
            "rss_final": rss[-1], "fds_peak": max(s["fds"] for s in samples),
            "upstream": mock, "samples": samples, "load_end_s": t_load_end}
    json.dump(proc, open(a.out + ".proc.json", "w"), indent=1)
    if a.driver == "sessions":
        print(f"{a.arm} {os.path.basename(a.out)} {json.dumps(res)} cpu_ms/req={proc['cpu_ms_per_request']:.2f} "
              f"rss start/peak/end_load/final={proc['rss_start']>>20}/{proc['rss_peak']>>20}/{proc['rss_end_load']>>20}/{proc['rss_final']>>20}MiB", flush=True)
        return
    lat = res["lat_ms"]
    print(f"{a.arm:28s} {os.path.basename(a.out):28s} ok={res['ok']}/{res['requests']} rps={res['ok_rps']:.1f} "
          f"p50={lat['p50']:.2f} p95={lat['p95']:.2f} p99={lat['p99']:.2f} ttft50={res['ttft_ms']['p50']:.1f} "
          f"cpu_ms/req={proc['cpu_ms_per_request']:.2f} rss_peak={proc['rss_peak']/2**20:.0f}MiB "
          f"att={sum(mock['attempts'].values())} errs={res['errors']}", flush=True)


if __name__ == "__main__":
    main()
