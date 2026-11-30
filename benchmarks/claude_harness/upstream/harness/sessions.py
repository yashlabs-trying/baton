#!/usr/bin/env python3
"""Long-horizon agent-session simulator (CPU-only, deterministic).

S concurrent sessions, each running T turns. Every turn appends an assistant tool call
and a tool result of `--obs` bytes to the history (as a coding agent does), then sends
the whole history again. Records per-request latency, request bytes and status.
Usage: sessions.py --url ... --sessions 20 --turns 100 --obs 4096 --model ok --out prefix
"""
import argparse, asyncio, json, time
import aiohttp


async def session(sid, a, http, rows):
    hist = [{"role": "system", "content": "You are a coding agent. " * 40},
            {"role": "user", "content": f"Task {sid}: fix the failing test."}]
    tools = [{"type": "function", "function": {"name": "run", "parameters": {
        "type": "object", "properties": {"cmd": {"type": "string"}}, "required": ["cmd"]}}}]
    for turn in range(a.turns):
        body = json.dumps({"model": a.model, "messages": hist, "tools": tools, "stream": a.stream}).encode()
        t0 = time.perf_counter()
        status, err = 0, ""
        try:
            async with http.post(a.url, data=body, headers={"content-type": "application/json",
                                                             "authorization": "Bearer sk-bench-1234"}) as r:
                status = r.status
                await r.read()
        except Exception as e:  # noqa: BLE001
            err = type(e).__name__
        rows.append((sid, turn, len(body), status, (time.perf_counter() - t0) * 1000, err, time.time()))
        cid = f"call_{sid}_{turn}"
        hist.append({"role": "assistant", "content": None, "tool_calls": [
            {"id": cid, "type": "function", "function": {"name": "run", "arguments": json.dumps({"cmd": f"pytest -k t{turn}"})}}]})
        hist.append({"role": "tool", "tool_call_id": cid, "content": (f"[turn {turn}] " + "o" * a.obs)})


async def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--url", required=True)
    ap.add_argument("--sessions", type=int, default=20)
    ap.add_argument("--turns", type=int, default=100)
    ap.add_argument("--obs", type=int, default=4096)
    ap.add_argument("--model", default="ok")
    ap.add_argument("--stream", action="store_true")
    ap.add_argument("--out", required=True)
    a = ap.parse_args()
    rows = []
    conn = aiohttp.TCPConnector(limit=0)
    t0 = time.time()
    async with aiohttp.ClientSession(connector=conn, timeout=aiohttp.ClientTimeout(total=120)) as http:
        await asyncio.gather(*(session(i, a, http, rows) for i in range(a.sessions)))
    wall = time.time() - t0
    with open(a.out + ".csv", "w") as f:
        f.write("session,turn,req_bytes,status,latency_ms,err,ts\n")
        for r in rows:
            f.write(",".join(map(str, r)) + "\n")
    ok = [r for r in rows if r[3] == 200]
    by_turn = {}
    for r in ok:
        by_turn.setdefault(r[1] // 10, []).append(r[4])
    summ = {"requests": len(rows), "ok": len(ok), "wall_s": wall, "max_req_bytes": max(r[2] for r in rows),
            "latency_ms_by_turn_decile_p50": {k * 10: sorted(v)[len(v) // 2] for k, v in sorted(by_turn.items())}}
    json.dump(summ, open(a.out + ".json", "w"), indent=1)
    print(json.dumps(summ))


asyncio.run(main())
