#!/usr/bin/env python3
"""Phase G: reliability and failure injection on live vLLM."""
import json, random, re, socket, sys, threading, time, urllib.request, urllib.error
import httpx
OUT = sys.argv[1]; BURSTS = int(sys.argv[2]) if len(sys.argv) > 2 else 15
M = "qwen2.5-7b-instruct-awq"; CAN = "tok-CANARY-7f3a9c"
recs = []
def rec(**k): recs.append(k); print(json.dumps(k)[:400], flush=True)
def running():
    t = urllib.request.urlopen("http://127.0.0.1:8000/metrics", timeout=10).read().decode()
    return sum(float(x) for x in re.findall(r"^vllm:num_requests_running(?:\{[^}]*\})? ([0-9.e+-]+)$", t, re.M))
def chat(url, tok, max_tokens=4, stream=False, extra=None, timeout=120):
    b = {"model": M, "messages": [{"role": "user", "content": "Reply with one word."}], "max_tokens": max_tokens, "temperature": 0}
    if extra: b.update(extra)
    r = httpx.post(url + "/v1/chat/completions", json=b, headers={"Authorization": "Bearer " + tok}, timeout=timeout)
    return r
# G1 keep-alive race: bursts separated by ~5 s idle (vLLM/uvicorn keep-alive is 5 s)
def bursts(label, url):
    cl = httpx.Client(timeout=60, limits=httpx.Limits(max_connections=64, max_keepalive_connections=64))
    rng = random.Random(label); out = {"label": label, "requests": 0, "non200": 0, "statuses": {}, "dispatch": {}, "phys_attempts_gt1": 0}
    for b in range(BURSTS):
        res = [None] * 16
        def go(i):
            try:
                r = cl.post(url + "/v1/chat/completions", json={"model": M, "messages": [{"role": "user", "content": f"Say {i}."}], "max_tokens": 4, "temperature": 0},
                            headers={"Authorization": "Bearer local"})
                res[i] = (r.status_code, r.headers.get("x-baton-dispatch"), r.headers.get("x-baton-physical-attempts"))
            except Exception as e:
                res[i] = ("EXC:" + type(e).__name__, None, None)
        ts = [threading.Thread(target=go, args=(i,)) for i in range(16)]; [t.start() for t in ts]; [t.join() for t in ts]
        for st, disp, pa in res:
            out["requests"] += 1; out["statuses"][str(st)] = out["statuses"].get(str(st), 0) + 1
            if st != 200: out["non200"] += 1; out["dispatch"][str(disp)] = out["dispatch"].get(str(disp), 0) + 1
            if pa and pa != "1": out["phys_attempts_gt1"] += 1
        time.sleep(rng.uniform(4.95, 5.08))
    rec(test="G1_keepalive_race", **out)
th = [threading.Thread(target=bursts, args=(l, u)) for l, u in (("baton_idle_default_4s", "http://127.0.0.1:18002"), ("baton_idle_90s_previous", "http://127.0.0.1:18006"), ("direct_httpx_pool", "http://127.0.0.1:8000"))]
[t.start() for t in th]; [t.join() for t in th]
# G2 upstream down (connection refused)
for i in range(5):
    r = chat("http://127.0.0.1:18008", CAN)
    rec(test="G2_upstream_down", status=r.status_code, dispatch=r.headers.get("x-baton-dispatch"), body=r.text[:300], canary_in_body="CANARY" in r.text)
# G3 upstream timeout (backend timeout 3s) on a long generation, then check vLLM abort
r = chat("http://127.0.0.1:18009", CAN, max_tokens=1500, extra={"messages": [{"role": "user", "content": "Write a 2000-word essay on rivers."}]})
time.sleep(1.5)
rec(test="G3_upstream_timeout", status=r.status_code, dispatch=r.headers.get("x-baton-dispatch"), body=r.text[:300], vllm_running_after_1_5s=running())
# G4 client disconnect mid-stream (Baton and Direct): does vLLM abort the request?
for label, url, tok in (("baton", "http://127.0.0.1:18002", "local"), ("direct", "http://127.0.0.1:8000", "none")):
    b = {"model": M, "stream": True, "max_tokens": 1500, "temperature": 0, "messages": [{"role": "user", "content": "Write a 2000-word essay on mountains."}]}
    with httpx.Client(timeout=60) as cl:
        with cl.stream("POST", url + "/v1/chat/completions", json=b, headers={"Authorization": "Bearer " + tok}) as resp:
            n = 0
            for line in resp.iter_lines():
                if line.startswith("data:"): n += 1
                if n >= 5: break
            during = running()
    t0 = time.time(); after = None
    while time.time() - t0 < 5:
        after = running()
        if after == 0: break
        time.sleep(0.2)
    rec(test="G4_client_disconnect", via=label, running_during=during, running_after=after, abort_latency_s=round(time.time() - t0, 2))
# G5 malformed / unauthorized / oversized
cases = [("invalid_json", b"{not json", {"Authorization": "Bearer local"}),
         ("no_auth", json.dumps({"model": M, "messages": [{"role": "user", "content": "x"}]}).encode(), {}),
         ("bad_token", json.dumps({"model": M, "messages": [{"role": "user", "content": "x"}]}).encode(), {"Authorization": "Bearer tok-CANARY-wrong"}),
         ("oversized_17MiB", json.dumps({"model": M, "messages": [{"role": "user", "content": "a" * (17 << 20)}]}).encode(), {"Authorization": "Bearer local"}),
         ("unknown_model", json.dumps({"model": "nope", "messages": [{"role": "user", "content": "x"}]}).encode(), {"Authorization": "Bearer local"}),
         ("bad_tool_schema", json.dumps({"model": M, "messages": [{"role": "user", "content": "x"}], "tools": [{"type": "function", "function": {"name": "f", "parameters": {"type": "nonsense"}}}]}).encode(), {"Authorization": "Bearer local"}),
         ("empty_messages", json.dumps({"model": M, "messages": []}).encode(), {"Authorization": "Bearer local"})]
for name, body, hd in cases:
    hd = dict(hd, **{"Content-Type": "application/json"})
    try:
        r = httpx.post("http://127.0.0.1:18002/v1/chat/completions", content=body, headers=hd, timeout=60)
        rec(test="G5_bad_request", case=name, status=r.status_code, body=r.text[:200], token_echoed=("CANARY" in r.text) or ("Bearer" in r.text))
    except Exception as e:
        rec(test="G5_bad_request", case=name, status="EXC", body=str(e)[:200])
# G6 per-tenant concurrency limit (2) with 8 parallel requests
res = []
def g6(i):
    try:
        r = chat("http://127.0.0.1:18009", CAN, max_tokens=2)  # 3s backend timeout; short generations
        res.append((r.status_code, r.headers.get("retry-after")))
    except Exception as e: res.append(("EXC", str(e)[:80]))
ts = [threading.Thread(target=g6, args=(i,)) for i in range(8)]; [t.start() for t in ts]; [t.join() for t in ts]
rec(test="G6_tenant_concurrency_limit", results=res)
json.dump(recs, open(OUT, "w"), indent=1)
