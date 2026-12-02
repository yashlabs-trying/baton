import base64
import json
import subprocess
import sys
import tempfile
import threading
import time
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path

import requests

ROOT = Path(r"C:\Users\yashs\baton-qual6-masi-live")
PROXY = ROOT / "tools/phase10_5/safe_capture_proxy.py"

received = []


class Upstream(BaseHTTPRequestHandler):
    def do_POST(self):
        n = int(self.headers.get("content-length", "0"))
        received.append(self.rfile.read(n))
        payload = b'{"ok":true}'
        self.send_response(200)
        self.send_header("content-type", "application/json")
        self.send_header("content-length", str(len(payload)))
        self.end_headers()
        self.wfile.write(payload)

    def log_message(self, *args):
        pass


def wait_port(port):
    for _ in range(100):
        try:
            requests.get(f"http://127.0.0.1:{port}/health", timeout=0.2)
            return
        except Exception:
            time.sleep(0.05)
    raise RuntimeError(f"proxy {port} did not start")


def run_proxy(mode, manifest=None):
    out = tempfile.NamedTemporaryFile(delete=False, suffix=".jsonl").name
    args = [sys.executable, str(PROXY), "--port", "18181", "--label", "selftest", "--mode", mode,
            "--upstream", "http://127.0.0.1:18180", "--out", out]
    if manifest:
        args += ["--manifest", manifest]
    p = subprocess.Popen(args)
    wait_port(18181)
    return p, out


def main():
    global received
    upstream = HTTPServer(("127.0.0.1", 18180), Upstream)
    threading.Thread(target=upstream.serve_forever, daemon=True).start()
    results = {}
    schema = {"type": "object", "properties": {}, "additionalProperties": False}
    manifest = tempfile.NamedTemporaryFile(delete=False, suffix=".json", mode="w", encoding="utf-8")
    json.dump({"tools": [{"type": "function", "function": {"name": "f", "parameters": schema}}]}, manifest)
    manifest.close()

    body = json.dumps({"model": "m", "messages": [], "tools": [{"type": "function", "function": {"name": "f", "parameters": schema}}]}).encode()
    for mode in ["none", "drop_root_ap_false"]:
        received = []
        p, out = run_proxy(mode)
        try:
            r = requests.post("http://127.0.0.1:18181/v1/chat/completions", data=body, headers={"content-type": "application/json"}, timeout=10)
            rec = json.loads(Path(out).read_text(encoding="utf-8").splitlines()[-1])
            results[mode] = {
                "status": r.status_code,
                "upstream_body": base64.b64decode(rec["request_b64"]).decode(),
                "capture_exact": base64.b64decode(rec["request_b64"]) == received[-1],
                "decision": rec["decision"],
            }
        finally:
            p.terminate()
            p.wait(timeout=5)

    # Restore must use the manifest's exact object, not append a key.
    original = {"additionalProperties": False, "type": "object", "properties": {"a": {"type": "string"}}}
    manifest2 = tempfile.NamedTemporaryFile(delete=False, suffix=".json", mode="w", encoding="utf-8")
    json.dump({"tools": [{"type": "function", "function": {"name": "f", "parameters": original}}]}, manifest2)
    manifest2.close()
    stripped = {"type": "object", "properties": {"a": {"type": "string"}}}
    body2 = json.dumps({"model": "m", "messages": [], "tools": [{"type": "function", "function": {"name": "f", "parameters": stripped}}]}).encode()
    received = []
    p, out = run_proxy("restore_root_ap_false", manifest2.name)
    try:
        requests.post("http://127.0.0.1:18181/v1/chat/completions", data=body2, headers={"content-type": "application/json"}, timeout=10)
        rec = json.loads(Path(out).read_text(encoding="utf-8").splitlines()[-1])
        got = json.loads(received[-1])["tools"][0]["function"]["parameters"]
        results["restore"] = {"restored_equals_manifest": got == original, "key_order": list(got.keys()), "decision": rec["decision"]}
    finally:
        p.terminate()
        p.wait(timeout=5)

    # Large capture: the corrected proxy retains full bytes.
    large = json.dumps({"model": "m", "messages": [{"role": "user", "content": "x" * 2_100_000}]}).encode()
    received = []
    p, out = run_proxy("none")
    try:
        requests.post("http://127.0.0.1:18181/v1/chat/completions", data=large, headers={"content-type": "application/json"}, timeout=30)
        time.sleep(0.3)
        rec = json.loads(Path(out).read_text(encoding="utf-8").splitlines()[-1])
        results["large"] = {"request_bytes": len(large), "captured_b64_bytes": len(rec["request_b64"]), "exact": base64.b64decode(rec["request_b64"]) == received[-1]}
    finally:
        p.terminate()
        p.wait(timeout=5)

    upstream.shutdown()
    print(json.dumps(results, indent=2))


if __name__ == "__main__":
    main()


