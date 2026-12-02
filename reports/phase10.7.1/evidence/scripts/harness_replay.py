import json
import pathlib
import subprocess
import sys
import tempfile
import threading
from http.server import BaseHTTPRequestHandler, HTTPServer

COUNT = {"n": 0}


class Mock(BaseHTTPRequestHandler):
    def do_POST(self):
        n = int(self.headers.get("content-length", "0"))
        self.rfile.read(n)
        COUNT["n"] += 1
        if COUNT["n"] == 1:
            message = {
                "role": "assistant",
                "content": None,
                "tool_calls": [{
                    "id": "call_1",
                    "type": "function",
                    "function": {
                        "name": "write_file",
                        "arguments": json.dumps({"path": "a.py", "content": "def f():\n    return 1\n"}),
                    },
                }],
            }
            finish = "tool_calls"
        else:
            message = {"role": "assistant", "content": "done", "tool_calls": []}
            finish = "stop"
        payload = json.dumps({
            "id": "chatcmpl-mock",
            "object": "chat.completion",
            "created": 1,
            "model": "mock",
            "choices": [{"index": 0, "message": message, "finish_reason": finish}],
            "usage": {"prompt_tokens": 10, "completion_tokens": 10, "total_tokens": 20},
        }).encode()
        self.send_response(200)
        self.send_header("content-type", "application/json")
        self.send_header("content-length", str(len(payload)))
        self.end_headers()
        self.wfile.write(payload)

    def log_message(self, *args):
        pass


def main():
    server = HTTPServer(("127.0.0.1", 0), Mock)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    manifest = {
        "version": "harness-smoke",
        "tools": [],
        "tasks": [{
            "id": "smoke_001", "domain": "coding", "difficulty": "easy",
            "initial_files": {}, "instruction": "Create a.py with f returning 1.",
            "tools": ["write_file"], "allowed_actions": ["write_file"],
            "execution_budget": {"max_turns": 3, "max_tokens": 128},
            "verifier": {"kind": "file_function", "path": "a.py", "functions": {"f": 1}},
            "success_criteria": "file_function", "timeout_seconds": 30,
            "reset": "fresh temporary workspace",
        }],
    }
    temp = pathlib.Path(tempfile.mkdtemp(prefix="harness-smoke-"))
    mpath = temp / "manifest.json"
    mpath.write_text(json.dumps(manifest), encoding="utf-8")
    out = temp / "out.jsonl"
    cmd = [
        sys.executable, str(pathlib.Path("benchmarks/claude_harness/qual2/agent_runner.py")),
        "--base-url", "http://127.0.0.1:%d/v1" % server.server_port,
        "--model", "mock", "--token", "local", "--manifest", str(mpath),
        "--out", str(out), "--condition", "mock", "--limit", "1",
    ]
    p = subprocess.run(cmd, cwd=pathlib.Path("."), text=True, capture_output=True, timeout=90)
    row = json.loads(out.read_text().splitlines()[0]) if out.exists() else {}
    server.shutdown()
    print(json.dumps({"returncode": p.returncode, "stdout": p.stdout[-1000:], "stderr": p.stderr[-1000:], "row": {k: row.get(k) for k in ("success", "reason", "sandbox_status", "turns", "tool_calls")}}, indent=2))


if __name__ == "__main__":
    main()
