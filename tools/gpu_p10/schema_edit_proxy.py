#!/usr/bin/env python3
"""Capture proxy with one controlled schema intervention (Phase 10 causal arms).

Same capture format as tools/gpu_p9/capture_proxy.py, plus --mode:

  none                   forward unchanged (capture only)
  drop_root_ap_false     Condition B: direct backend with ONLY root
                         additionalProperties:false removed from each tool
  restore_root_ap_false  Condition D: put additionalProperties:false back at
                         the root of each tool's parameters (LiteLLM arm),
                         only for tools whose frozen manifest contract had it

Every edited request records the edit and the pre-edit sha256, so the analysis
can prove the arm differs from its control only by this edit. Bodies are
re-serialised compactly with key order preserved; vLLM re-renders tools
through the chat template, so serialisation bytes do not reach the model.
"""
import argparse, hashlib, json, time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import requests

ap = argparse.ArgumentParser()
ap.add_argument("--port", type=int, required=True)
ap.add_argument("--label", required=True)
ap.add_argument("--upstream", required=True)
ap.add_argument("--out", required=True)
ap.add_argument("--mode", choices=["none", "drop_root_ap_false", "restore_root_ap_false"], default="none")
ap.add_argument("--manifest", help="frozen manifest whose tools define where restore applies")
a = ap.parse_args()

RESTORE = set()
if a.mode == "restore_root_ap_false":
    with open(a.manifest, encoding="utf-8") as f:
        for t in json.load(f)["tools"]:
            p = t["function"].get("parameters") or {}
            if p.get("additionalProperties") is False:
                RESTORE.add(t["function"]["name"])


def edit(body):
    try:
        req = json.loads(body)
    except Exception:
        return body, []
    changed = []
    for i, t in enumerate(req.get("tools") or []):
        fn = t.get("function") or {}
        p = fn.get("parameters")
        if not isinstance(p, dict):
            continue
        if a.mode == "drop_root_ap_false" and p.get("additionalProperties") is False:
            del p["additionalProperties"]
            changed.append("tools[%d].function.parameters.additionalProperties:-" % i)
        elif a.mode == "restore_root_ap_false" and fn.get("name") in RESTORE and "additionalProperties" not in p:
            p["additionalProperties"] = False
            changed.append("tools[%d].function.parameters.additionalProperties:+" % i)
    if not changed:
        return body, []
    return json.dumps(req, separators=(",", ":"), ensure_ascii=False).encode(), changed


class H(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.0"

    def do_POST(self):
        n = int(self.headers.get("Content-Length", "0"))
        original = self.rfile.read(n) if n else b""
        body, changed = edit(original) if a.mode != "none" else (original, [])
        h = {k: v for k, v in self.headers.items() if k.lower() not in ("host", "content-length", "connection")}
        rec = {"ts": time.time(), "label": a.label, "mode": a.mode, "path": self.path,
               "original_sha256": hashlib.sha256(original).hexdigest(), "edits": changed,
               "request_bytes": len(body), "request_sha256": hashlib.sha256(body).hexdigest(),
               "request_text": body.decode(errors="replace")[:2000000]}
        try:
            r = requests.post(a.upstream + self.path, headers=h, data=body, timeout=300)
            rec.update(status=r.status_code, response_sha256=hashlib.sha256(r.content).hexdigest(),
                       response_text=r.content.decode(errors="replace")[:2000000])
            self.send_response(r.status_code)
            for k, v in r.headers.items():
                if k.lower() not in ("content-length", "transfer-encoding", "connection"):
                    self.send_header(k, v)
            self.send_header("Content-Length", str(len(r.content)))
            self.end_headers()
            self.wfile.write(r.content)
        except Exception as e:  # noqa: BLE001 - recorded, then 502
            rec["error"] = str(e)[:500]
            self.send_response(502)
            self.end_headers()
        with open(a.out, "a", encoding="utf-8") as f:
            f.write(json.dumps(rec) + "\n")

    def log_message(self, *x):
        pass


ThreadingHTTPServer(("127.0.0.1", a.port), H).serve_forever()
