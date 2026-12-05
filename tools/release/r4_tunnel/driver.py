#!/usr/bin/env python3
"""R-4 driver: bursts of C concurrent requests separated by idle gaps that
straddle the upstream's 5 s keep-alive, interleaving per burst between
direct-over-tunnel and Baton-over-tunnel arms (order shuffled per burst).
The direct arm uses one long-lived pooled client (keep-alive expiry 90 s, the
behaviour of a Go/Java client or a gateway with the old default) and records
transport exceptions; Baton arms record status and dispatch headers.
usage: driver.py out.jsonl bursts concurrency arm=url[,token] ..."""
import json, random, sys, threading, time
import httpx
OUT, BURSTS, C = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
ARMS = {}
for a in sys.argv[4:]:
    name, spec = a.split("=", 1)
    url, _, tok = spec.partition(",")
    ARMS[name] = (url, tok)
clients = {n: httpx.Client(timeout=30, limits=httpx.Limits(max_connections=64, max_keepalive_connections=64, keepalive_expiry=90)) for n in ARMS}
rng = random.Random(20261205)
out = open(OUT, "w", buffering=1)
body = {"model": "qwen2.5-0.5b-instruct", "messages": [{"role": "user", "content": "x" * 1000}], "max_tokens": 4}
def burst(b, arm):
        url, tok = ARMS[arm]
        res = [None] * C
        def go(i):
            rid = f"r4-{arm}-{b}-{i}"
            t0 = time.time()
            try:
                r = clients[arm].post(url + "/v1/chat/completions", json=body, headers={"Authorization": f"Bearer {tok or 'x'}", "X-Request-ID": rid})
                res[i] = {"status": r.status_code, "dispatch": r.headers.get("x-baton-dispatch"), "upstream_req": r.headers.get("x-upstream-req"),
                          "code": (r.json().get("error") or {}).get("code") if r.status_code != 200 else None}
            except Exception as e:
                res[i] = {"status": "EXC", "exc": type(e).__name__, "msg": str(e)[:120]}
            res[i].update({"arm": arm, "burst": b, "i": i, "request_id": rid, "t0": t0, "ms": (time.time() - t0) * 1000})
        ts = [threading.Thread(target=go, args=(i,)) for i in range(C)]
        [t.start() for t in ts]; [t.join() for t in ts]
        for r in res:
            out.write(json.dumps(r) + "\n")
        bad = [r for r in res if r["status"] != 200]
        print(f"burst {b} {arm}: {C - len(bad)}/{C} ok {[(r.get('status'), r.get('code') or r.get('exc')) for r in bad][:3]}", flush=True)
# All arms fire together each burst (interleaved in time, same idle gap for
# every pool); the gap straddles the upstream's 5 s keep-alive.
for b in range(BURSTS):
    th = [threading.Thread(target=burst, args=(b, a)) for a in ARMS]
    [t.start() for t in th]; [t.join() for t in th]
    time.sleep(rng.uniform(4.85, 5.15))
