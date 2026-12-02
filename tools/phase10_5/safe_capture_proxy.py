#!/usr/bin/env python3
"""Benchmark-only corrected capture proxy for Phase 10.5.

Fixes in this copy relative to tools/gpu_p10/schema_edit_proxy.py:
  * full request/response bytes are retained as base64, not only 2 MB text;
  * restore replaces the whole parameters object from the frozen manifest, so
    member order and values match the original contract exactly;
  * drop only applies to a root object with a boolean false member, matching
    the MASI structural gate; it records an abstention otherwise;
  * JSONL writes are locked for concurrent requests.

It still buffers responses and is NOT suitable for streaming latency tests.
"""
import argparse
import base64
import hashlib
import json
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import requests

ap = argparse.ArgumentParser()
ap.add_argument("--port", type=int, required=True)
ap.add_argument("--label", required=True)
ap.add_argument("--upstream", required=True)
ap.add_argument("--out", required=True)
ap.add_argument("--mode", choices=["none", "drop_root_ap_false", "restore_root_ap_false"], default="none")
ap.add_argument("--manifest", help="frozen manifest with original tool schemas")
a = ap.parse_args()

RESTORE = {}
if a.mode == "restore_root_ap_false":
    with open(a.manifest, encoding="utf-8") as f:
        for t in json.load(f)["tools"]:
            fn = t.get("function") or {}
            params = fn.get("parameters")
            if isinstance(params, dict) and params.get("additionalProperties") is False:
                RESTORE[fn.get("name")] = params

write_lock = threading.Lock()


def parse_json(body):
    try:
        return json.loads(body), body
    except Exception:
        return None, body


def edit(body):
    req, _ = parse_json(body)
    if req is None:
        return body, [], "parse"
    changed = []
    abstained = []
    for i, t in enumerate(req.get("tools") or []):
        fn = t.get("function") or {}
        params = fn.get("parameters")
        if not isinstance(params, dict):
            continue
        if a.mode == "drop_root_ap_false":
            if params.get("additionalProperties") is False:
                if params.get("type") == "object" and "$ref" not in params:
                    del params["additionalProperties"]
                    changed.append("tools[%d].function.parameters.additionalProperties:-" % i)
                else:
                    abstained.append("tools[%d].function.parameters:root_not_eligible" % i)
        elif a.mode == "restore_root_ap_false":
            name = fn.get("name")
            original = RESTORE.get(name)
            if original is None:
                continue
            current = dict(params)
            expected = {k: v for k, v in original.items() if k != "additionalProperties"}
            if current == expected and "additionalProperties" not in current:
                fn["parameters"] = json.loads(json.dumps(original))
                changed.append("tools[%d].function.parameters:restored" % i)
            else:
                abstained.append("tools[%d].function.parameters:not_manifest_minus_ap" % i)
    if changed:
        return json.dumps(req, separators=(",", ":"), ensure_ascii=False).encode(), changed, "applied"
    return body, [], "abstained" if abstained else "no_change"


class H(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.0"

    def do_POST(self):
        n = int(self.headers.get("Content-Length", "0"))
        original = self.rfile.read(n) if n else b""
        body, changed, decision = edit(original) if a.mode != "none" else (original, [], "none")
        headers = {k: v for k, v in self.headers.items() if k.lower() not in ("host", "content-length", "connection")}
        rec = {
            "ts": time.time(), "label": a.label, "mode": a.mode, "path": self.path,
            "original_sha256": hashlib.sha256(original).hexdigest(),
            "request_sha256": hashlib.sha256(body).hexdigest(),
            "edits": changed, "decision": decision,
            "request_b64": base64.b64encode(body).decode("ascii"),
        }
        try:
            r = requests.post(a.upstream + self.path, headers=headers, data=body, timeout=300)
            rec.update(status=r.status_code, response_sha256=hashlib.sha256(r.content).hexdigest(),
                       response_b64=base64.b64encode(r.content).decode("ascii"))
            self.send_response(r.status_code)
            for k, v in r.headers.items():
                if k.lower() not in ("content-length", "transfer-encoding", "connection"):
                    self.send_header(k, v)
            self.send_header("Content-Length", str(len(r.content)))
            self.end_headers()
            self.wfile.write(r.content)
        except Exception as e:
            rec["error"] = str(e)[:500]
            self.send_response(502)
            self.end_headers()
        with write_lock, open(a.out, "a", encoding="utf-8") as f:
            f.write(json.dumps(rec) + "\n")

    def log_message(self, *args):
        pass


ThreadingHTTPServer(("127.0.0.1", a.port), H).serve_forever()
