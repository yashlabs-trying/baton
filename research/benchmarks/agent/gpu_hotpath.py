#!/usr/bin/env python3
"""Controlled GPU hot-path measurement: direct vLLM vs Baton gateway."""
import json
import os
import statistics
import sys
import time
import urllib.request

DIRECT = os.environ.get("DIRECT", "http://127.0.0.1:8000/v1")
GATEWAY = os.environ.get("GATEWAY", "http://127.0.0.1:8080/v1")
TOKEN = os.environ.get("BATON_TOKEN", "gputest")
MODEL = os.environ.get("MODEL", "qwen2.5-7b-instruct-awq")
N = int(os.environ.get("N", "300"))
OUT = os.environ.get("OUT", "reports/phase1/GPU_HOTPATH.json")

TOOLS = [{"type": "function", "function": {
    "name": "edit", "description": "Edit a line",
    "parameters": {"type": "object", "properties": {"path": {"type": "string"}, "line": {"type": "integer"}},
                   "required": ["path", "line"], "additionalProperties": False}}}]

def payload(stream, tools):
    b = {"model": MODEL,
         "messages": [{"role": "user", "content": "Reply with the single word ok."}],
         "max_tokens": 1, "temperature": 0, "stream": stream}
    if tools:
        b["tools"] = TOOLS
        b["tool_choice"] = "auto"
    return json.dumps(b).encode()

def one(url, stream, tools):
    headers = {"Content-Type": "application/json"}
    if "8080" in url:
        headers["Authorization"] = "Bearer " + TOKEN
    req = urllib.request.Request(url.rstrip("/") + "/chat/completions",
                                 data=payload(stream, tools), headers=headers)
    t0 = time.perf_counter()
    with urllib.request.urlopen(req, timeout=120) as r:
        if not stream:
            r.read()
            return (time.perf_counter() - t0) * 1000
        first = None
        while True:
            line = r.readline()
            if not line:
                break
            if line.startswith(b"data: ") and first is None:
                first = (time.perf_counter() - t0) * 1000
        return first if first is not None else (time.perf_counter() - t0) * 1000

def pct(v, p):
    v = sorted(v)
    return v[min(len(v) - 1, int(p / 100 * len(v)))]

def summarize(v):
    return {"n": len(v), "mean": statistics.mean(v), "p50": pct(v, 50),
            "p95": pct(v, 95), "p99": pct(v, 99), "max": max(v), "min": min(v)}

result = {}
for stream, tools, tag in [(False, False, "nonstream_notools"),
                           (False, True, "nonstream_tools"),
                           (True, False, "stream_ttft_notools"),
                           (True, True, "stream_ttft_tools")]:
    d, g = [], []
    for _ in range(20):
        one(DIRECT, stream, tools)
        one(GATEWAY, stream, tools)
    for _ in range(N):
        d.append(one(DIRECT, stream, tools))
        g.append(one(GATEWAY, stream, tools))
    ds, gs = summarize(d), summarize(g)
    result[tag] = {
        "direct": ds, "gateway": gs,
        "p50_delta_ms": gs["p50"] - ds["p50"],
        "p95_delta_ms": gs["p95"] - ds["p95"],
        "mean_delta_ms": gs["mean"] - ds["mean"],
    }
    print(tag, json.dumps(result[tag]), flush=True)

os.makedirs(os.path.dirname(OUT), exist_ok=True)
with open(OUT, "w", encoding="utf-8") as f:
    json.dump({"model": MODEL, "n": N, "results": result}, f, indent=2)
    f.write("\n")
