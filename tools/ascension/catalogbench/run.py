#!/usr/bin/env python3
"""Send catalogbench requests through Baton (tool_catalog experimental) to a
capture upstream and record what the model would have seen.

For every request: tools forwarded upstream, whether all BFCL-required tools
survived, tool-block tokens before/after (Qwen2.5 tokenizer over the JSON
tool definitions), Baton decision headers, and gateway time.
"""
import argparse, json, sys, threading, time, urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import tiktoken, base64

LAST = {}
class Cap(BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def do_GET(self):
        b = b'{"object":"list","data":[{"id":"m"}]}'
        self.send_response(200); self.send_header("Content-Length", str(len(b))); self.end_headers(); self.wfile.write(b)
    def do_POST(self):
        n = int(self.headers.get("Content-Length", 0)); req = json.loads(self.rfile.read(n))
        LAST["tools"] = [t["function"]["name"] for t in req.get("tools") or []]
        LAST["tool_defs"] = req.get("tools") or []
        b = json.dumps({"id": "x", "object": "chat.completion", "created": 1, "model": "m",
                        "choices": [{"index": 0, "message": {"role": "assistant", "content": "ok"}, "finish_reason": "stop"}],
                        "usage": {"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2}}).encode()
        self.send_response(200); self.send_header("Content-Type", "application/json"); self.send_header("Content-Length", str(len(b))); self.end_headers(); self.wfile.write(b)

def qwen_encoder(path):
    ranks = {}
    for line in open(path, "rb"):
        tok, rank = line.split(); ranks[base64.b64decode(tok)] = int(rank)
    pat = r"""(?i:'s|'t|'re|'ve|'m|'ll|'d)|[^\r\n\p{L}\p{N}]?\p{L}+|\p{N}| ?[^\s\p{L}\p{N}]+[\r\n]*|\s*[\r\n]+|\s+(?!\S)|\s+"""
    return tiktoken.Encoding("qwen", pat_str=pat, mergeable_ranks=ranks, special_tokens={})

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--specs", required=True); ap.add_argument("--pool", required=True)
    ap.add_argument("--baton", required=True); ap.add_argument("--cap-port", type=int, default=18700)
    ap.add_argument("--out", required=True); ap.add_argument("--tokenizer", required=True)
    ap.add_argument("--limit", type=int, default=0); ap.add_argument("--stride", type=int, default=1)
    a = ap.parse_args()
    threading.Thread(target=ThreadingHTTPServer(("127.0.0.1", a.cap_port), Cap).serve_forever, daemon=True).start()
    enc = qwen_encoder(a.tokenizer)
    pool = json.load(open(a.pool))
    toks = lambda defs: len(enc.encode("\n".join(json.dumps(t, ensure_ascii=False) for t in defs), disallowed_special=()))
    with open(a.out, "w") as out:
        for i, line in enumerate(open(a.specs)):
            if i % a.stride:
                continue
            if a.limit and i // a.stride >= a.limit:
                break
            s = json.loads(line)
            defs = [s["cand_defs"].get(n) or pool[n] for n in s["tools"]]
            body = json.dumps({"model": "qwen2.5-7b-instruct-awq", "messages": [{"role": "user", "content": s["user"]}],
                               "tools": defs, "tool_choice": "auto", "max_tokens": 16}).encode()
            LAST.clear()
            r = urllib.request.Request(a.baton + "/v1/chat/completions", data=body, headers={"Content-Type": "application/json", "Authorization": "Bearer local"})
            t0 = time.perf_counter()
            try:
                with urllib.request.urlopen(r, timeout=60) as resp:
                    resp.read(); st = resp.status; hd = dict(resp.headers)
            except urllib.error.HTTPError as e:
                st = e.code; hd = dict(e.headers); e.read()
            ms = (time.perf_counter() - t0) * 1000
            fwd = LAST.get("tools", [])
            rec = {"id": s["id"], "set": s["set"], "size": s["size"], "status": st, "required": s["required"],
                   "forwarded": len(fwd), "all_required_kept": set(s["required"]) <= set(fwd) if fwd else None,
                   "required_kept": sum(1 for x in s["required"] if x in fwd),
                   "selected_hdr": hd.get("X-Baton-Tool-Catalog-Selected"), "restored": hd.get("X-Baton-Tool-Catalog-Restored"),
                   "tool_tokens_full": toks(defs), "tool_tokens_forwarded": toks(LAST.get("tool_defs", [])) if fwd else None,
                   "client_ms": round(ms, 3)}
            out.write(json.dumps(rec) + "\n")
main()
