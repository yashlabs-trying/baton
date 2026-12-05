#!/usr/bin/env python3
"""Phase H: mixed stress through Baton (transparent, 18002) for DUR seconds at
concurrency C, then graceful shutdown under load and restart."""
import asyncio, json, os, random, signal, subprocess, sys, time
import httpx
sys.path.insert(0, "/workspace/fq/bin/harness"); from qual2_tools import TOOLS
OUT = sys.argv[1]; DUR = float(sys.argv[2]); C = int(sys.argv[3])
URL = "http://127.0.0.1:18002/v1/chat/completions"; H = {"Authorization": "Bearer local"}; M = "qwen2.5-7b-instruct-awq"
LONG = " ".join(f"Clause {j}: the contractor shall maintain records for audit." for j in range(300))
def pid():
    for p in subprocess.run(["pgrep", "-f", "conf/baton_transparent.yaml"], capture_output=True, text=True).stdout.split():
        if open(f"/proc/{p}/comm").read().strip() == "baton": return int(p)
def proc_stats(p):
    if not p: return {}
    st = {l.split(":")[0]: l.split(":")[1].strip() for l in open(f"/proc/{p}/status") if ":" in l}
    return {"rss_mb": int(st["VmRSS"].split()[0]) / 1024, "threads": int(st["Threads"]), "fds": len(os.listdir(f"/proc/{p}/fd"))}
def body(kind, i):
    if kind == "stream": return {"model": M, "stream": True, "max_tokens": 64, "temperature": 0.7, "messages": [{"role": "user", "content": f"Tell a short fact #{i} about oceans."}]}
    if kind == "tools": return {"model": M, "max_tokens": 200, "temperature": 0, "tools": TOOLS, "tool_choice": "auto",
                               "messages": [{"role": "system", "content": "You are a coding agent."}, {"role": "user", "content": f"Create notes/n{i}.py with a function f() that returns {i}."}]}
    return {"model": M, "max_tokens": 32, "temperature": 0, "messages": [{"role": "system", "content": LONG}, {"role": "user", "content": f"Summarize clause {i % 300}."}]}
async def one(cl, kind, i):
    t0 = time.perf_counter(); b = body(kind, i)
    try:
        if b.get("stream"):
            done = False
            async with cl.stream("POST", URL, json=b, headers=H) as r:
                st = r.status_code
                async for line in r.aiter_lines():
                    if line.strip() == "data: [DONE]": done = True
            ok = st == 200 and done
        else:
            r = await cl.post(URL, json=b, headers=H); st = r.status_code; ok = st == 200
            if ok and kind == "tools":
                ok = bool(r.json()["choices"][0]["message"].get("tool_calls") or r.json()["choices"][0]["message"].get("content"))
        return {"kind": kind, "status": st, "ok": ok, "ms": (time.perf_counter() - t0) * 1000, "t": time.time()}
    except Exception as e:
        return {"kind": kind, "status": "EXC:" + type(e).__name__, "ok": False, "ms": (time.perf_counter() - t0) * 1000, "t": time.time(), "err": str(e)[:120]}
async def main():
    rng = random.Random(5); res = []; samples = []; end = time.time() + DUR; ctr = [0]
    async with httpx.AsyncClient(timeout=300, limits=httpx.Limits(max_connections=C)) as cl:
        async def worker():
            while time.time() < end:
                ctr[0] += 1; k = rng.choices(["stream", "tools", "long"], [0.5, 0.3, 0.2])[0]
                res.append(await one(cl, k, ctr[0]))
        async def sampler():
            while time.time() < end:
                samples.append(dict(t=time.time(), **proc_stats(pid()))); await asyncio.sleep(10)
        await asyncio.gather(sampler(), *[worker() for _ in range(C)])
        # graceful shutdown under load: 8 in-flight streams, then SIGTERM
        p = pid(); inflight = [asyncio.create_task(one(cl, "stream", 10_000 + j)) for j in range(8)]
        await asyncio.sleep(0.4); t_term = time.time(); os.kill(p, signal.SIGTERM)
        await asyncio.sleep(0.3)
        late = await one(cl, "stream", 20_000)   # new request after SIGTERM: should be refused, not hang
        drained = await asyncio.gather(*inflight)
        t0 = time.time()
        while True:
            try: os.kill(p, 0); await asyncio.sleep(0.1)
            except ProcessLookupError: break
            if time.time() - t0 > 30: break
        exit_s = time.time() - t_term
    subprocess.Popen("cd /workspace/fq && nohup bin/baton -config conf/baton_transparent.yaml >> logs/baton_transparent.log 2>&1 &", shell=True)
    t_start = time.time(); ready = None
    while time.time() - t_start < 20:
        try:
            if httpx.get("http://127.0.0.1:18002/v1/models", headers=H, timeout=1).status_code == 200: ready = time.time() - t_start; break
        except Exception: pass
        await asyncio.sleep(0.05)
    async with httpx.AsyncClient(timeout=120) as cl: post = await one(cl, "stream", 30_000)
    summ = {"duration_s": DUR, "concurrency": C, "requests": len(res), "ok": sum(r["ok"] for r in res),
            "by_kind": {k: {"n": sum(1 for r in res if r["kind"] == k), "ok": sum(1 for r in res if r["kind"] == k and r["ok"])} for k in ("stream", "tools", "long")},
            "failures": [r for r in res if not r["ok"]][:20], "samples": samples,
            "shutdown": {"inflight_completed": sum(d["ok"] for d in drained), "inflight": len(drained), "drained": drained, "late_request": late, "exit_s": exit_s},
            "restart": {"ready_s": ready, "post_restart_request": post}}
    json.dump({"summary": summ, "requests": res}, open(OUT, "w"))
    print(json.dumps({k: v for k, v in summ.items() if k not in ("samples", "failures")}, default=str)[:3000])
    print("samples", samples[:2], samples[-2:])
asyncio.run(main())
