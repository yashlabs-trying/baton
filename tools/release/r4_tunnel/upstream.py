"""vLLM-shaped upstream for the R-4 tunnel reproduction: an ASGI app served by
uvicorn with vLLM's default keep-alive (5 s). Each response carries the
connection's server-side id and request sequence so client-side records can be
joined with the upstream's connection lifecycle. Latency mimics a short
generation (LATENCY_MS)."""
import asyncio, itertools, json, os, time
LAT = float(os.environ.get("LATENCY_MS", "300")) / 1000
LOG = open(os.environ.get("UP_LOG", "/tmp/r4_upstream.jsonl"), "a", buffering=1)
seq = itertools.count(1)
conns = {}

async def app(scope, receive, send):
    if scope["type"] == "lifespan":
        while True:
            m = await receive()
            if m["type"] == "lifespan.startup":
                await send({"type": "lifespan.startup.complete"})
            elif m["type"] == "lifespan.shutdown":
                await send({"type": "lifespan.shutdown.complete"}); return
    if scope["type"] != "http":
        return
    client = "%s:%s" % tuple(scope.get("client") or ("?", 0))
    if client not in conns:
        conns[client] = next(seq)
    rid = dict(scope["headers"]).get(b"x-request-id", b"").decode()
    body = b""
    while True:
        m = await receive()
        body += m.get("body", b"")
        if not m.get("more_body"):
            break
    n = next(seq)
    LOG.write(json.dumps({"t": time.time(), "event": "request", "conn": client, "conn_seq": conns[client], "req": n, "x_request_id": rid, "path": scope["path"]}) + "\n")
    if scope["path"].endswith("/models"):
        out = json.dumps({"object": "list", "data": [{"id": "m"}]}).encode()
    else:
        await asyncio.sleep(LAT)
        out = json.dumps({"id": f"chatcmpl-{n}", "object": "chat.completion", "created": 1, "model": "m",
                          "choices": [{"index": 0, "message": {"role": "assistant", "content": "ok"}, "finish_reason": "stop"}],
                          "usage": {"prompt_tokens": 5, "completion_tokens": 1, "total_tokens": 6}}).encode()
    await send({"type": "http.response.start", "status": 200, "headers": [(b"content-type", b"application/json"), (b"content-length", str(len(out)).encode()), (b"x-upstream-req", str(n).encode())]})
    await send({"type": "http.response.body", "body": out})
