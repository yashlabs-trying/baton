#!/usr/bin/env python3
"""Sequential agent-loop client: one request, an idle gap, the next request.

Matches the Phase 13.6 runner's transport settings exactly (OpenAI SDK,
max_retries=0, one client for the whole run) so client-visible failures are
not hidden by SDK retries. Idle gaps are drawn from a seeded distribution.
Each request records outcome, latency, error class and Baton's
X-Baton-Physical-Attempts header. Upstream trusted counters are read from
--stats-url before and after the run.
"""
import argparse
import json
import random
import time
import urllib.request

from openai import OpenAI


def stats(url):
    if not url:
        return None
    with urllib.request.urlopen(url, timeout=10) as r:
        return json.loads(r.read())


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--base-url", required=True)
    ap.add_argument("--model", default="qwen2.5-7b-instruct-awq")
    ap.add_argument("--token", default="local")
    ap.add_argument("--n", type=int, default=200)
    ap.add_argument("--gap-min", type=float, default=0.0)
    ap.add_argument("--gap-max", type=float, default=0.0)
    ap.add_argument("--seed", type=int, default=137)
    ap.add_argument("--stream", action="store_true")
    ap.add_argument("--stats-url", default="")
    ap.add_argument("--arm", required=True)
    ap.add_argument("--out", required=True)
    a = ap.parse_args()
    rng = random.Random(a.seed)
    client = OpenAI(base_url=a.base_url, api_key=a.token, max_retries=0, timeout=60)
    before = stats(a.stats_url)
    rows = []
    msgs = [{"role": "user", "content": "read solution.py"}]
    tools = [{"type": "function", "function": {"name": "read_file", "description": "Read a file.",
              "parameters": {"type": "object", "properties": {"path": {"type": "string"}},
                             "required": ["path"], "additionalProperties": False}}}]
    for i in range(a.n):
        gap = rng.uniform(a.gap_min, a.gap_max) if a.gap_max > 0 else 0.0
        if i and gap:
            time.sleep(gap)
        t0 = time.monotonic()
        row = {"arm": a.arm, "i": i, "gap_s": round(gap, 4)}
        try:
            if a.stream:
                raw = client.chat.completions.with_raw_response.create(
                    model=a.model, messages=msgs, tools=tools, temperature=0, seed=136, stream=True)
                n = 0
                for _ in raw.parse():
                    n += 1
                row["chunks"] = n
            else:
                raw = client.chat.completions.with_raw_response.create(
                    model=a.model, messages=msgs, tools=tools, temperature=0, seed=136)
                raw.parse()
            row["ok"] = True
            row["physical"] = raw.headers.get("x-baton-physical-attempts")
        except Exception as exc:  # noqa: BLE001
            row["ok"] = False
            row["error"] = type(exc).__name__
            row["message"] = str(exc)[:240]
        row["ms"] = round((time.monotonic() - t0) * 1000, 2)
        rows.append(row)
    after = stats(a.stats_url)
    errs = [r for r in rows if not r["ok"]]
    summary = {"arm": a.arm, "n": len(rows), "ok": len(rows) - len(errs), "errors": len(errs),
               "error_kinds": sorted({r.get("error", "") + ": " + r.get("message", "")[:90] for r in errs}),
               "client_requests": len(rows),
               "upstream_chat_before": before and before.get("chat"),
               "upstream_chat_after": after and after.get("chat"),
               "upstream_chat_delta": (after["chat"] - before["chat"]) if before and after else None,
               "gap_min": a.gap_min, "gap_max": a.gap_max, "seed": a.seed, "stream": a.stream}
    with open(a.out, "w", encoding="utf-8") as f:
        for r in rows:
            f.write(json.dumps(r) + "\n")
        f.write(json.dumps({"summary": summary}) + "\n")
    print(json.dumps(summary))


if __name__ == "__main__":
    main()
