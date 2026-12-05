#!/usr/bin/env python3
"""Phase E live: the same BFCL query with the full catalog (Direct vLLM), Baton k8
and Baton k16. Records status, prompt tokens, latency, tools the model called,
correctness (called names == required names), Baton selection headers."""
import json, sys, time, concurrent.futures as cf, urllib.request, urllib.error
SPEC = sys.argv[1]; OUT = sys.argv[2]; CONC = int(sys.argv[3]) if len(sys.argv) > 3 else 4
MODES = {"full": ("http://127.0.0.1:8000", "none"), "k8": ("http://127.0.0.1:18004", "local"), "k16": ("http://127.0.0.1:18005", "local")}
def call(spec, mode):
    url, tok = MODES[mode]
    body = json.dumps({"model": "qwen2.5-7b-instruct-awq", "messages": [{"role": "user", "content": spec["user"]}],
                       "tools": spec["tools"], "tool_choice": "auto", "max_tokens": 384, "temperature": 0, "seed": 1}).encode()
    r = urllib.request.Request(url + "/v1/chat/completions", data=body, headers={"Content-Type": "application/json", "Authorization": "Bearer " + tok})
    t0 = time.perf_counter(); hd = {}
    try:
        with urllib.request.urlopen(r, timeout=300) as resp:
            st = resp.status; hd = dict(resp.headers); d = json.loads(resp.read())
    except urllib.error.HTTPError as e:
        st = e.code; hd = dict(e.headers); d = {"error": e.read()[:400].decode("utf-8", "replace")}
    except Exception as e:
        st = 0; d = {"error": f"{type(e).__name__}: {e}"[:300]}
    ms = (time.perf_counter() - t0) * 1000
    called = []
    if st == 200:
        for c in d["choices"][0]["message"].get("tool_calls") or []:
            called.append(c["function"]["name"])
    req = spec["required"]
    return {"id": spec["id"], "set": spec["set"], "size": spec["size"], "mode": mode, "status": st, "ms": round(ms, 1),
            "prompt_tokens": (d.get("usage") or {}).get("prompt_tokens"), "called": called, "required": req,
            "correct": st == 200 and sorted(set(called)) == sorted(set(req)),
            "required_called": st == 200 and set(req) <= set(called),
            "selected_hdr": hd.get("X-Baton-Tool-Catalog-Selected"), "restored_hdr": hd.get("X-Baton-Tool-Catalog-Restored"),
            "error": d.get("error") if st != 200 else None}
specs = [json.loads(l) for l in open(SPEC)]
jobs = [(s, m) for s in specs for m in MODES]
with open(OUT, "w") as f, cf.ThreadPoolExecutor(CONC) as ex:
    for r in ex.map(lambda j: call(*j), jobs):
        f.write(json.dumps(r) + "\n"); f.flush()
        print(r["size"], r["mode"], r["id"], r["status"], r["correct"], r["prompt_tokens"], r["ms"], flush=True)
