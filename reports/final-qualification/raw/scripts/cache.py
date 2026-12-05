#!/usr/bin/env python3
"""Phase F: cache causality. n pairs per arm; each pair = cold request on a unique
~2k-token prefix, then a warm request with identical bytes. vLLM /metrics
prefix-cache hit/query deltas bracket every request (sequential, no other load).
Arm order shuffled per pair. Also: tenant isolation (same prefix, other tenant)
through Baton without and with backend.cache_isolation=tenant, and output
equality cold vs warm at temperature 0."""
import json, random, re, sys, time, uuid, urllib.request
OUT = sys.argv[1]; N = int(sys.argv[2])
M = "qwen2.5-7b-instruct-awq"
ARMS = {"direct": ("http://127.0.0.1:8000", "none", M), "baton": ("http://127.0.0.1:18002", "local", M),
        "litellm": ("http://127.0.0.1:4000", "local", M), "bifrost": ("http://127.0.0.1:8080", "x", "openai/" + M)}
def metrics():
    t = urllib.request.urlopen("http://127.0.0.1:8000/metrics", timeout=10).read().decode()
    g = lambda n: sum(float(x) for x in re.findall(r"^%s(?:\{[^}]*\})? ([0-9.e+-]+)$" % re.escape(n), t, re.M))
    return {"hits": g("vllm:prefix_cache_hits_total"), "queries": g("vllm:prefix_cache_queries_total")}
def req(arm, prefix, q, tok=None, url=None):
    u, t, m = ARMS[arm] if arm in ARMS else (url, tok, M)
    body = {"model": m, "stream": True, "stream_options": {"include_usage": True}, "temperature": 0, "max_tokens": 24, "seed": 7,
            "messages": [{"role": "system", "content": prefix}, {"role": "user", "content": q}]}
    r = urllib.request.Request(u + "/v1/chat/completions", data=json.dumps(body).encode(),
                               headers={"Content-Type": "application/json", "Authorization": "Bearer " + (tok or t)})
    m0 = metrics(); t0 = time.perf_counter(); ttft = None; text = []; usage = None
    with urllib.request.urlopen(r, timeout=120) as resp:
        for line in resp:
            line = line.decode().strip()
            if not line.startswith("data:"): continue
            d = line[5:].strip()
            if d == "[DONE]": break
            ev = json.loads(d)
            if ev.get("usage"): usage = ev["usage"]
            for ch in ev.get("choices") or []:
                c = (ch.get("delta") or {}).get("content")
                if c:
                    if ttft is None: ttft = (time.perf_counter() - t0) * 1000
                    text.append(c)
    e2e = (time.perf_counter() - t0) * 1000; time.sleep(0.3); m1 = metrics()
    return {"ttft_ms": ttft, "e2e_ms": e2e, "hit_tokens": m1["hits"] - m0["hits"], "query_tokens": m1["queries"] - m0["queries"],
            "prompt_tokens": (usage or {}).get("prompt_tokens"), "cached_tokens_field": ((usage or {}).get("prompt_tokens_details") or {}).get("cached_tokens"),
            "text": "".join(text)}
FILL = " ".join(f"Rule {j}: answer precisely, cite the relevant section, and keep a neutral tone in every reply." for j in range(110))
rng = random.Random(20261205)
with open(OUT, "w") as f:
    for i in range(N):
        order = list(ARMS); rng.shuffle(order)
        for arm in order:
            prefix = f"Session {uuid.uuid4()}. " + FILL
            cold = req(arm, prefix, "Summarize rule 3 in one sentence.")
            warm = req(arm, prefix, "Summarize rule 3 in one sentence.")
            rec = {"kind": "pair", "i": i, "arm": arm, "cold": cold, "warm": warm, "same_text": cold["text"] == warm["text"]}
            f.write(json.dumps(rec) + "\n"); f.flush()
            print(i, arm, "cold", round(cold["ttft_ms"]), cold["hit_tokens"], "/", cold["query_tokens"], "warm", round(warm["ttft_ms"]), warm["hit_tokens"], "/", warm["query_tokens"], rec["same_text"], flush=True)
    # tenant isolation: tenant q primes a prefix, tenant t2 sends the same prefix
    for label, url in (("baton_no_isolation", "http://127.0.0.1:18002"), ("baton_cache_isolation_tenant", "http://127.0.0.1:18007")):
        for i in range(10):
            prefix = f"Tenant secret context {uuid.uuid4()}. " + FILL
            a = req(None, prefix, "What is rule 5?", tok="local", url=url)
            b = req(None, prefix, "What is rule 5?", tok="tenant2", url=url)
            c = req(None, prefix, "What is rule 5?", tok="local", url=url)
            rec = {"kind": "tenant", "config": label, "i": i, "owner_cold": a, "other_tenant": b, "owner_warm": c}
            f.write(json.dumps(rec) + "\n"); f.flush()
            print(label, i, "owner", a["hit_tokens"], "other", b["hit_tokens"], "/", b["query_tokens"], "owner-again", c["hit_tokens"], flush=True)
