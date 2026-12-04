#!/usr/bin/env python3
"""Matched local gateway benchmark: Direct, Baton, Bifrost, LiteLLM against
the same perfmock upstream. Gateways are pinned to CPU 0; the mock and the
load generator to CPU 1. Arms run in a freshly shuffled order every round.
Per run: apex loadgen JSON (validated successes only), gateway CPU seconds
(from /proc utime+stime) per successful request, and RSS after the run."""
import json, os, random, subprocess, sys, time
ARMS = json.load(open(sys.argv[1]))   # {arm: {"url":..., "model":..., "pid_match":..., "headers":[...]}}
SCEN = json.load(open(sys.argv[2]))   # [{"name","body","c","stream","tools"}]
ROUNDS = int(sys.argv[3]); OUT = sys.argv[4]; DUR = sys.argv[5] if len(sys.argv) > 5 else "10s"
def pid_of(match):
    if not match: return None
    out = subprocess.run(["pgrep", "-f", match], capture_output=True, text=True).stdout.split()
    for p in out:  # skip shells and harness processes whose command line merely mentions the match
        try:
            comm = open(f"/proc/{p}/comm").read().strip()
        except OSError:
            continue
        if comm not in ("bash", "sh", "python3", "timeout", "taskset", "nohup", "pgrep"):
            return int(p)
    return None
def cpu_s(pid):
    if not pid: return None
    f = open(f"/proc/{pid}/stat").read().rsplit(")", 1)[1].split()
    return (int(f[11]) + int(f[12])) / os.sysconf("SC_CLK_TCK")
def children_cpu(pid):  # LiteLLM may fork; include direct children
    tot = cpu_s(pid) or 0
    for c in subprocess.run(["pgrep", "-P", str(pid)], capture_output=True, text=True).stdout.split():
        try: tot += cpu_s(int(c))
        except Exception: pass
    return tot
def rss_kb(pid):
    if not pid: return None
    for l in open(f"/proc/{pid}/status"):
        if l.startswith("VmRSS"): return int(l.split()[1])
rng = random.Random(20261204)
with open(OUT, "a") as out:
    for sc in SCEN:
        base = json.load(open(sc["body"]))
        for rnd in range(ROUNDS):
            order = list(ARMS); rng.shuffle(order)
            for arm in order:
                a = ARMS[arm]; b = dict(base); b["model"] = a["model"]
                if sc.get("stream"): b["stream"] = True
                if sc.get("tools"): b["tools"] = sc["tools"]; b["tool_choice"] = "auto"
                bf = f"/tmp/bench/body_{arm}_{sc['name']}.json"; json.dump(b, open(bf, "w"))
                pid = pid_of(a.get("pid_match")); c0 = children_cpu(pid) if pid else None
                cmd = ["taskset", "-c", "1", "/tmp/loadgen", "-url", a["url"], "-body", bf, "-c", str(sc["c"]), "-d", DUR, "-warmup", "2s", "-label", f"{arm}:{sc['name']}:r{rnd}"]
                for h in a.get("headers", []): cmd += ["-H", h]
                r = subprocess.run(cmd, capture_output=True, text=True)
                try: res = json.loads(r.stdout.strip().splitlines()[-1])
                except Exception: res = {"error": r.stdout[-300:] + r.stderr[-300:]}
                c1 = children_cpu(pid) if pid else None
                res.update({"arm": arm, "scenario": sc["name"], "round": rnd, "gateway_cpu_s": None if c0 is None else round(c1 - c0, 3),
                            "gateway_rss_kb": rss_kb(pid)})
                if res.get("ok") and c0 is not None:
                    # loadgen counts only measured successes; warmup requests also consumed CPU, so this is an upper bound
                    res["gateway_cpu_ms_per_ok_upper"] = round(1000 * (c1 - c0) / res["ok"], 4)
                out.write(json.dumps(res) + "\n"); out.flush()
                print(arm, sc["name"], rnd, res.get("ok"), res.get("failed"), round(res.get("rps", 0), 1), res.get("p50_ms"), res.get("p99_ms"), res.get("gateway_cpu_ms_per_ok_upper"), flush=True)
