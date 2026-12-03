#!/usr/bin/env python3
"""Deterministic OpenAI-compatible upstream served by real uvicorn (h11).

vLLM's OpenAI server is FastAPI on uvicorn with a 5 s keep-alive default
(VLLM_HTTP_TIMEOUT_KEEP_ALIVE). This fixture reproduces that HTTP stack so
connection-lifecycle experiments exercise the same server close behaviour.
It counts every request body it fully receives (the trusted physical-attempt
counter) and exposes the counters at GET /__stats.

Fault modes (--fault, applied to /v1/chat/completions):
  none            normal response
  close_before_headers:P  with probability P read the full request, then
                  drop the connection without a response (hypothesis D)
  close_after_headers:P   send headers and part of the body, then drop (E)
  sse_cut:P       stream some SSE events, then drop (F)
"""
import argparse
import asyncio
import json
import random
import sys

import uvicorn

STATS = {"requests": 0, "chat": 0, "bytes": 0, "faults": 0, "streams": 0}


def completion(stream_id: int) -> bytes:
    return json.dumps({
        "id": "cmpl-%d" % stream_id, "object": "chat.completion", "created": 0,
        "model": "qwen2.5-7b-instruct-awq",
        "choices": [{"index": 0, "finish_reason": "tool_calls", "message": {
            "role": "assistant", "content": None,
            "tool_calls": [{"id": "call_%d" % stream_id, "type": "function", "function": {
                "name": "read_file", "arguments": "{\"path\": \"solution.py\"}"}}]}}],
        "usage": {"prompt_tokens": 100, "completion_tokens": 12, "total_tokens": 112},
    }).encode()


def make_app(args):
    rng = random.Random(args.seed)
    fault, _, prob = args.fault.partition(":")
    prob = float(prob or 0)

    async def app(scope, receive, send):
        if scope["type"] == "lifespan":
            while True:
                msg = await receive()
                if msg["type"] == "lifespan.startup":
                    await send({"type": "lifespan.startup.complete"})
                elif msg["type"] == "lifespan.shutdown":
                    await send({"type": "lifespan.shutdown.complete"})
                    return
        if scope["type"] != "http":
            return
        body = b""
        while True:
            msg = await receive()
            body += msg.get("body", b"")
            if not msg.get("more_body"):
                break
        path = scope["path"]
        if path == "/__stats":
            data = json.dumps(STATS).encode()
            await send({"type": "http.response.start", "status": 200, "headers": [(b"content-type", b"application/json")]})
            await send({"type": "http.response.body", "body": data})
            return
        if path in ("/v1/models", "/health"):
            data = json.dumps({"object": "list", "data": [{"id": "qwen2.5-7b-instruct-awq", "object": "model"}]}).encode()
            await send({"type": "http.response.start", "status": 200, "headers": [(b"content-type", b"application/json")]})
            await send({"type": "http.response.body", "body": data})
            return
        STATS["requests"] += 1
        STATS["bytes"] += len(body)
        if path != "/v1/chat/completions":
            await send({"type": "http.response.start", "status": 404, "headers": []})
            await send({"type": "http.response.body", "body": b"{}"})
            return
        STATS["chat"] += 1
        n = STATS["chat"]
        try:
            req = json.loads(body or b"{}")
        except ValueError:
            req = {}
        if args.gen_ms:
            await asyncio.sleep(args.gen_ms / 1000.0)
        hit = fault != "none" and rng.random() < prob
        if hit and fault == "close_before_headers":
            STATS["faults"] += 1
            raise ConnectionAbortedError("fixture: drop before headers")
        if req.get("stream"):
            STATS["streams"] += 1
            await send({"type": "http.response.start", "status": 200, "headers": [(b"content-type", b"text/event-stream")]})
            chunks = [
                {"choices": [{"index": 0, "delta": {"role": "assistant", "content": "he"}}]},
                {"choices": [{"index": 0, "delta": {"content": "llo"}}]},
                {"choices": [{"index": 0, "delta": {}, "finish_reason": "stop"}],
                 "usage": {"prompt_tokens": 100, "completion_tokens": 2, "total_tokens": 102}},
            ]
            for i, c in enumerate(chunks):
                if hit and fault == "sse_cut" and i == 1:
                    STATS["faults"] += 1
                    raise ConnectionAbortedError("fixture: cut SSE")
                await send({"type": "http.response.body", "body": b"data: " + json.dumps(c).encode() + b"\n\n", "more_body": True})
            await send({"type": "http.response.body", "body": b"data: [DONE]\n\n"})
            return
        data = completion(n)
        await send({"type": "http.response.start", "status": 200, "headers": [
            (b"content-type", b"application/json"), (b"content-length", str(len(data)).encode())]})
        if hit and fault == "close_after_headers":
            STATS["faults"] += 1
            await send({"type": "http.response.body", "body": data[: len(data) // 2], "more_body": True})
            raise ConnectionAbortedError("fixture: cut body")
        await send({"type": "http.response.body", "body": data})

    return app


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--port", type=int, required=True)
    ap.add_argument("--keepalive", type=float, default=5.0, help="uvicorn timeout_keep_alive (vLLM default 5)")
    ap.add_argument("--gen-ms", type=float, default=0.0)
    ap.add_argument("--fault", default="none")
    ap.add_argument("--seed", type=int, default=137)
    args = ap.parse_args()
    uvicorn.run(make_app(args), host="127.0.0.1", port=args.port, http="h11", loop="asyncio",
                timeout_keep_alive=args.keepalive, log_level="error", access_log=False, lifespan="on")


if __name__ == "__main__":
    sys.exit(main())
