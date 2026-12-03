"""Minimal HTTP/SSE client with per-thread keep-alive connections.

BatonBench measures gateway overhead, so the client must not open a new TCP
connection for every request. Each worker thread keeps one pooled connection
per endpoint; failures discard the connection.
"""

from __future__ import annotations

import http.client
import json
import threading
import time
import urllib.parse

DEFAULT_TIMEOUT = 60.0
_local = threading.local()


class Result:
    def __init__(self, status, body, headers, elapsed_ms, ttft_ms=None, error=None):
        self.status = status
        self.body = body
        self.headers = headers
        self.elapsed_ms = elapsed_ms
        self.ttft_ms = ttft_ms
        self.error = error

    @property
    def text(self):
        return self.body.decode("utf-8", "replace")

    def json(self):
        return json.loads(self.body or b"{}")


def _pool():
    pool = getattr(_local, "conns", None)
    if pool is None:
        pool = {}
        _local.conns = pool
    return pool


def _connection(url, timeout):
    parts = urllib.parse.urlsplit(url)
    key = (parts.scheme, parts.netloc, timeout)
    pool = _pool()
    conn = pool.get(key)
    if conn is None:
        cls = http.client.HTTPSConnection if parts.scheme == "https" else http.client.HTTPConnection
        conn = cls(parts.netloc, timeout=timeout)
        pool[key] = conn
    return conn, (parts.path or "/") + (("?" + parts.query) if parts.query else "")


def _drop(url, timeout):
    parts = urllib.parse.urlsplit(url)
    key = (parts.scheme, parts.netloc, timeout)
    conn = _pool().pop(key, None)
    if conn:
        try:
            conn.close()
        except Exception:  # noqa: BLE001
            pass


def _post(url, body, headers, timeout, attempt=0):
    data = None
    if body is not None:
        data = json.dumps(body).encode() if not isinstance(body, bytes) else body
    hdrs = {"Content-Type": "application/json"}
    for k, v in (headers or {}).items():
        hdrs[k] = v
    conn, path = _connection(url, timeout)
    started = time.perf_counter()
    try:
        conn.request("POST", path, body=data, headers=hdrs)
        resp = conn.getresponse()
        elapsed = (time.perf_counter() - started) * 1000.0
        if resp.status >= 400:
            raw = resp.read()
            _drop(url, timeout)
            return Result(resp.status, raw, dict(resp.getheaders()), elapsed,
                          error="http_%d" % resp.status), started
        return (resp, started, conn, url, timeout)
    except Exception as exc:  # noqa: BLE001
        _drop(url, timeout)
        if attempt == 0:
            # A pooled keep-alive connection can be closed by the peer between
            # requests. Reconnect and retry once, as a real client would.
            return _post(url, body, headers, timeout, attempt=1)
        elapsed = (time.perf_counter() - started) * 1000.0
        return Result(0, b"", {}, elapsed, error=str(exc)), started


def post_json(url, body, headers=None, timeout=DEFAULT_TIMEOUT):
    out = _post(url, body, headers, timeout)
    if isinstance(out, tuple) and len(out) == 2 and isinstance(out[0], Result):
        return out[0]
    resp, started, conn, base, tmo = out
    try:
        raw = resp.read()
    except Exception as exc:  # noqa: BLE001
        _drop(base, tmo)
        return Result(0, b"", {}, (time.perf_counter() - started) * 1000.0, error=str(exc))
    if resp.will_close:
        _drop(base, tmo)
    return Result(resp.status, raw, dict(resp.getheaders()), (time.perf_counter() - started) * 1000.0)


def post_stream(url, body, headers=None, timeout=DEFAULT_TIMEOUT):
    out = _post(url, body, headers, timeout)
    if isinstance(out, tuple) and len(out) == 2 and isinstance(out[0], Result):
        return out[0]
    resp, started, conn, base, tmo = out
    content, reasoning = [], []
    calls, order = {}, []
    finish = usage = None
    error_events = []
    done = False
    ttft = None
    try:
        while True:
            raw_line = resp.readline()
            if not raw_line:
                break
            line = raw_line.decode("utf-8", "replace").strip()
            if not line or line.startswith(":"):
                continue
            if not line.startswith("data:"):
                continue
            payload = line[5:].strip()
            if payload == "[DONE]":
                done = True
                break
            try:
                obj = json.loads(payload)
            except json.JSONDecodeError:
                error_events.append({"code": "bad_sse_json", "message": "invalid JSON in SSE event"})
                continue
            event = obj.get("type")
            if event and event != "chat.completion.chunk":
                if "delta" in obj and isinstance(obj["delta"], dict):
                    delta = obj["delta"]
                    if delta.get("type") == "text_delta":
                        content.append(delta.get("text", ""))
                    if delta.get("type") == "input_json_delta":
                        idx = obj.get("index", 0)
                        calls.setdefault(idx, {"index": idx, "id": "", "name": "", "arguments": ""})
                        calls[idx]["arguments"] += delta.get("partial_json", "")
                if event == "content_block_start":
                    block = obj.get("content_block") or {}
                    if block.get("type") == "tool_use":
                        idx = obj.get("index", 0)
                        calls.setdefault(idx, {"index": idx, "id": "", "name": "", "arguments": ""})
                        calls[idx]["id"] = block.get("id", "")
                        calls[idx]["name"] = block.get("name", "")
                        if idx not in order:
                            order.append(idx)
                if event == "message_delta":
                    finish = (obj.get("delta") or {}).get("stop_reason") or finish
                if event == "message_start":
                    usage = ((obj.get("message") or {}).get("usage")) or usage
                if event == "error":
                    err = obj.get("error") or {}
                    error_events.append({"code": err.get("type", "error"), "message": err.get("message", "")})
                continue
            if "error" in obj:
                err = obj.get("error") or {}
                error_events.append({"code": err.get("code", "error"), "message": err.get("message", "")})
                continue
            if obj.get("usage"):
                usage = obj["usage"]
            for choice in obj.get("choices") or []:
                delta = choice.get("delta") or {}
                if delta.get("content"):
                    content.append(delta["content"])
                    if ttft is None:
                        ttft = (time.perf_counter() - started) * 1000.0
                if delta.get("reasoning_content"):
                    reasoning.append(delta["reasoning_content"])
                for tc in delta.get("tool_calls") or []:
                    idx = tc.get("index", 0)
                    if idx not in calls:
                        calls[idx] = {"index": idx, "id": tc.get("id", ""), "name": "", "arguments": ""}
                        order.append(idx)
                    fn = tc.get("function") or {}
                    if tc.get("id"):
                        calls[idx]["id"] = tc["id"]
                    if fn.get("name"):
                        calls[idx]["name"] = fn["name"]
                    if fn.get("arguments"):
                        calls[idx]["arguments"] += fn["arguments"]
                if choice.get("finish_reason"):
                    finish = choice["finish_reason"]
    except Exception as exc:  # noqa: BLE001
        _drop(base, tmo)
        error_events.append({"code": "transport", "message": str(exc)})
    if done:
        # Consume the chunked terminator so the pooled connection stays in
        # sync for the next request.
        try:
            resp.read()
        except Exception:  # noqa: BLE001
            _drop(base, tmo)
    if resp.will_close:
        _drop(base, tmo)
    elif done or finish is not None:
        # Fully consumed; the pooled connection can be reused.
        pass
    else:
        _drop(base, tmo)
    canonical = {
        "content": "".join(content),
        "reasoning": "".join(reasoning),
        "tool_calls": [calls[i] for i in order],
        "finish": finish,
        "usage": usage,
        "error_events": error_events,
        "done": done,
    }
    return Result(resp.status, json.dumps(canonical).encode(), dict(resp.getheaders()),
                  (time.perf_counter() - started) * 1000.0, ttft_ms=ttft)


def get(url, headers=None, timeout=5.0):
    parts = urllib.parse.urlsplit(url)
    conn, path = _connection(url, timeout)
    started = time.perf_counter()
    try:
        conn.request("GET", path, headers=headers or {})
        resp = conn.getresponse()
        raw = resp.read()
        if resp.will_close:
            _drop(url, timeout)
        return Result(resp.status, raw, dict(resp.getheaders()), (time.perf_counter() - started) * 1000.0)
    except Exception as exc:  # noqa: BLE001
        _drop(url, timeout)
        return Result(0, b"", {}, (time.perf_counter() - started) * 1000.0, error=str(exc))
