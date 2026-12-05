#!/usr/bin/env python3
"""Warm-cache latency protocol (Phase 13.7, replaces the n=1 Phase 13.6 cell).

For each of N iterations and for every arm in a rotated order, send a request
with a fresh ~1.2k-token prefix (cold) and immediately repeat it (warm), both
streaming, recording time to first byte, time to first content token, full
latency, prompt/completion/cached tokens and vLLM prefix-cache counter
deltas. Arms are interleaved so slow drift (tunnel, GPU clocks) affects all
arms equally. Output: one JSON row per request.

usage: warm_latency.py --metrics http://127.0.0.1:18000/metrics --n 30 --out f.jsonl NAME=URL=MODEL ...
"""
import argparse
import json
import re
import time
import urllib.request
import uuid

from openai import OpenAI


def counters(url):
    try:
        t = urllib.request.urlopen(url, timeout=10).read().decode()
    except Exception:  # noqa: BLE001  (metrics are optional evidence)
        return None, None
    q = re.search(r"vllm:prefix_cache_queries_total\{[^}]*\}\s+([0-9.e+]+)", t)
    h = re.search(r"vllm:prefix_cache_hits_total\{[^}]*\}\s+([0-9.e+]+)", t)
    return (float(q.group(1)) if q else None, float(h.group(1)) if h else None)


def one(client, model, prompt, metrics_url):
    q0, h0 = counters(metrics_url)
    t0 = time.perf_counter()
    first_byte = first_content = None
    usage = None
    text = ""
    stream = client.chat.completions.create(model=model, messages=[{"role": "user", "content": prompt}], temperature=0,
                                            max_tokens=8, seed=136, stream=True, stream_options={"include_usage": True})
    for ev in stream:
        now = time.perf_counter()
        if first_byte is None:
            first_byte = now
        if ev.choices and ev.choices[0].delta and ev.choices[0].delta.content:
            if first_content is None:
                first_content = now
            text += ev.choices[0].delta.content
        if getattr(ev, "usage", None):
            usage = ev.usage
    end = time.perf_counter()
    q1, h1 = counters(metrics_url)
    det = getattr(usage, "prompt_tokens_details", None) if usage else None
    return {"ttfb_ms": round((first_byte - t0) * 1000, 2) if first_byte else None,
            "ttft_ms": round((first_content - t0) * 1000, 2) if first_content else None,
            "total_ms": round((end - t0) * 1000, 2), "text": text,
            "prompt_tokens": usage.prompt_tokens if usage else None, "completion_tokens": usage.completion_tokens if usage else None,
            "usage_cached_tokens": (getattr(det, "cached_tokens", None) if det else None),
            "prefix_queries_delta": (q1 - q0) if q0 is not None else None, "prefix_hits_delta": (h1 - h0) if h0 is not None else None}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--metrics", required=True)
    ap.add_argument("--n", type=int, default=30)
    ap.add_argument("--out", required=True)
    ap.add_argument("arms", nargs="+", help="NAME=BASE_URL=MODEL")
    a = ap.parse_args()
    arms = [x.split("=", 2) for x in a.arms]
    clients = {n: (OpenAI(base_url=u, api_key="local", max_retries=0, timeout=120), m) for n, u, m in arms}
    filler = "Stable prefix sentinel for warm-cache qualification. " * 150
    with open(a.out, "w") as f:
        for i in range(a.n):
            order = [arms[(i + k) % len(arms)][0] for k in range(len(arms))]
            for name in order:
                c, m = clients[name]
                prompt = "WARM-%s-%d-%s\n%s\nReply OK." % (name, i, uuid.uuid4().hex, filler)
                for phase in ("cold", "warm"):
                    row = {"arm": name, "iteration": i, "phase": phase}
                    try:
                        row.update(one(c, m, prompt, a.metrics))
                    except Exception as exc:  # noqa: BLE001
                        row["error"] = "%s: %s" % (type(exc).__name__, str(exc)[:200])
                    f.write(json.dumps(row) + "\n")
                    f.flush()


if __name__ == "__main__":
    main()
