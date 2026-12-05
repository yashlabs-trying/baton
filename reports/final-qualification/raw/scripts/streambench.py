#!/usr/bin/env python3
"""Phase D: live streaming benchmark against vLLM, Direct vs gateways.
Per request: TTFT (first content delta), ITL (gaps between content deltas),
e2e, output tokens (stream usage), streaming correctness ([DONE], finish_reason,
no error frame, non-empty text). Arms run in a shuffled order each round.
Gateway CPU seconds and RSS come from /proc; GPU util from nvidia-smi samples."""
import asyncio, json, os, random, subprocess, sys, time
import httpx
OUT = sys.argv[1]; ROUNDS = int(sys.argv[2]); CONC = [int(x) for x in sys.argv[3].split(",")]
MAXTOK = int(sys.argv[4]) if len(sys.argv) > 4 else 96
ONLY = sys.argv[5].split(",") if len(sys.argv) > 5 else None
M = "qwen2.5-7b-instruct-awq"
ARMS = {
  "direct":  ("http://127.0.0.1:8000/v1/chat/completions", "none", M, "vllm serve"),
  "baton":   ("http://127.0.0.1:18002/v1/chat/completions", "local", M, "baton_transparent.yaml"),
  "bifrost": ("http://127.0.0.1:8080/v1/chat/completions", "x", "openai/" + M, "bin/bifrost"),
  "litellm": ("http://127.0.0.1:4000/v1/chat/completions", "local", M, "litellm --config"),
}
if ONLY: ARMS = {k: v for k, v in ARMS.items() if k in ONLY}
TOPICS = ["a lighthouse keeper", "a lost robot", "a desert caravan", "a night market", "an old violin", "a mountain rescue",
          "a submarine crew", "a city garden", "a chess prodigy", "a winter train", "a coral reef", "a bakery at dawn"]
def body(i, arm_model):
    t = TOPICS[i % len(TOPICS)]
    ctx = " ".join(f"Background note {j}: the story is set in a place with its own customs, weather and history." for j in range(20))
    return {"model": arm_model, "stream": True, "stream_options": {"include_usage": True}, "temperature": 0, "seed": i,
            "max_tokens": MAXTOK, "messages": [{"role": "system", "content": ctx},
            {"role": "user", "content": f"Write a detailed 400-word story about {t}. Request {i}."}]}
def pid_of(match):
    for p in subprocess.run(["pgrep", "-f", match], capture_output=True, text=True).stdout.split():
        try:
            if open(f"/proc/{p}/comm").read().strip() not in ("bash", "sh", "python3", "pgrep", "timeout"): return int(p)
        except OSError: pass
def cpu_tree(pid):
    if not pid: return None
    tot = 0.0
    pids = [pid] + [int(c) for c in subprocess.run(["pgrep", "-P", str(pid)], capture_output=True, text=True).stdout.split()]
    for p in pids:
        try:
            f = open(f"/proc/{p}/stat").read().rsplit(")", 1)[1].split(); tot += (int(f[11]) + int(f[12])) / os.sysconf("SC_CLK_TCK")
        except OSError: pass
    return tot
def rss_mb(pid):
    if not pid: return None
    tot = 0
    for p in [pid] + [int(c) for c in subprocess.run(["pgrep", "-P", str(pid)], capture_output=True, text=True).stdout.split()]:
        try:
            for l in open(f"/proc/{p}/status"):
                if l.startswith("VmRSS"): tot += int(l.split()[1])
        except OSError: pass
    return round(tot / 1024, 1)
async def one(cl, url, tok, model, i):
    r = {"i": i, "ok": False}
    t0 = time.perf_counter(); first = None; last = None; gaps = []; text = []; done = False; fin = None; usage = None; err = None; nchunks = 0
    try:
        async with cl.stream("POST", url, json=body(i, model), headers={"Authorization": f"Bearer {tok}"}) as resp:
            r["status"] = resp.status_code
            if resp.status_code != 200:
                r["error"] = (await resp.aread())[:300].decode("utf-8", "replace"); return r
            async for line in resp.aiter_lines():
                if not line.startswith("data:"): continue
                d = line[5:].strip()
                if d == "[DONE]": done = True; break
                ev = json.loads(d)
                if "error" in ev: err = ev["error"]; break
                if ev.get("usage"): usage = ev["usage"]
                for ch in ev.get("choices") or []:
                    c = (ch.get("delta") or {}).get("content")
                    if c:
                        now = time.perf_counter(); nchunks += 1
                        if first is None: first = now
                        else: gaps.append(now - last)
                        last = now; text.append(c)
                    if ch.get("finish_reason"): fin = ch["finish_reason"]
    except Exception as e:
        r["error"] = f"{type(e).__name__}: {e}"[:300]; return r
    t1 = time.perf_counter()
    r.update({"e2e_ms": (t1 - t0) * 1000, "ttft_ms": None if first is None else (first - t0) * 1000,
              "itl_ms": None if not gaps else 1000 * sum(gaps) / len(gaps), "chunks": nchunks,
              "out_tokens": (usage or {}).get("completion_tokens"), "prompt_tokens": (usage or {}).get("prompt_tokens"),
              "done": done, "finish": fin, "stream_error": err, "text": "".join(text)})
    r["ok"] = bool(done and fin and not err and text)
    return r
async def run(arm, c, n):
    url, tok, model, _ = ARMS[arm]
    lim = httpx.Limits(max_connections=c, max_keepalive_connections=c)
    async with httpx.AsyncClient(timeout=600, limits=lim) as cl:
        await one(cl, url, tok, model, 999)  # warm one connection
        q = list(range(n)); res = []
        async def worker():
            while q:
                i = q.pop(0); res.append(await one(cl, url, tok, model, i))
        t0 = time.perf_counter(); await asyncio.gather(*[worker() for _ in range(c)]); wall = time.perf_counter() - t0
    return res, wall
def pct(xs, p):
    xs = sorted(x for x in xs if x is not None)
    if not xs: return None
    k = (len(xs) - 1) * p / 100; f = int(k); return xs[f] + (xs[min(f + 1, len(xs) - 1)] - xs[f]) * (k - f)
gpu = subprocess.Popen(["nvidia-smi", "--query-gpu=timestamp,utilization.gpu,memory.used", "--format=csv,noheader", "-lms", "500"],
                       stdout=open(OUT + ".gpu.csv", "a"))
rng = random.Random(20261205)
try:
  with open(OUT, "a") as f:
    for rnd in range(ROUNDS):
        for c in CONC:
            n = max(12, 3 * c) if c > 1 else 10
            order = list(ARMS); rng.shuffle(order)
            for arm in order:
                pid = pid_of(ARMS[arm][3]); c0 = cpu_tree(pid); ts = time.time()
                res, wall = asyncio.run(run(arm, c, n))
                c1 = cpu_tree(pid); ok = [x for x in res if x["ok"]]
                s = {"arm": arm, "c": c, "round": rnd, "n": n, "ok": len(ok), "failed": n - len(ok), "wall_s": wall, "t0": ts, "t1": time.time(),
                     "rps": len(ok) / wall, "out_tok_s": sum(x["out_tokens"] or 0 for x in ok) / wall,
                     "gw_cpu_s": None if c0 is None or arm == "direct" else round(c1 - c0, 3), "gw_rss_mb": None if arm == "direct" else rss_mb(pid),
                     "max_tokens": MAXTOK}
                for k in ("ttft_ms", "itl_ms", "e2e_ms"):
                    v = [x[k] for x in ok]
                    s.update({f"{k}_p50": pct(v, 50), f"{k}_p95": pct(v, 95), f"{k}_p99": pct(v, 99)})
                s["out_tokens_mean"] = sum(x["out_tokens"] or 0 for x in ok) / max(1, len(ok))
                s["finish"] = sorted({str(x.get("finish")) for x in ok}); s["errors"] = [x.get("error") or x.get("stream_error") for x in res if not x["ok"]][:3]
                s["requests"] = [{k: v for k, v in x.items()} for x in res]
                f.write(json.dumps(s) + "\n"); f.flush()
                print(f"r{rnd} c={c:<2} {arm:<8} ok={len(ok)}/{n} rps={s['rps']:.2f} tok/s={s['out_tok_s']:.0f} ttft50={s['ttft_ms_p50'] and round(s['ttft_ms_p50'])} "
                      f"ttft99={s['ttft_ms_p99'] and round(s['ttft_ms_p99'])} itl50={s['itl_ms_p50'] and round(s['itl_ms_p50'],1)} e2e50={s['e2e_ms_p50'] and round(s['e2e_ms_p50'])} "
                      f"outtok={s['out_tokens_mean']:.0f} cpu={s['gw_cpu_s']} rss={s['gw_rss_mb']} fin={s['finish']} err={s['errors'][:1]}", flush=True)
finally:
    gpu.terminate()
