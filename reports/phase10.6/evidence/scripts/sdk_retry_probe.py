import json
import threading
from http.server import BaseHTTPRequestHandler, HTTPServer

from openai import OpenAI

attempts = []


class Handler(BaseHTTPRequestHandler):
    should_retry = None

    def do_POST(self):
        length = int(self.headers.get("content-length", "0"))
        self.rfile.read(length)
        attempts.append(1)
        payload = json.dumps({
            "error": {
                "message": "model produced an invalid tool call",
                "type": "gateway_error",
                "code": "schema_invalid",
            }
        }).encode()
        self.send_response(502)
        self.send_header("content-type", "application/json")
        if self.should_retry is not None:
            self.send_header("x-should-retry", self.should_retry)
        self.send_header("content-length", str(len(payload)))
        self.end_headers()
        self.wfile.write(payload)

    def log_message(self, *args):
        pass


def run(max_retries, should_retry):
    global attempts
    attempts = []
    handler = type("H", (Handler,), {"should_retry": should_retry})
    server = HTTPServer(("127.0.0.1", 0), handler)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    client = OpenAI(api_key="test", base_url=f"http://127.0.0.1:{server.server_port}/v1", max_retries=max_retries)
    error = None
    try:
        client.chat.completions.create(model="x", messages=[{"role": "user", "content": "x"}])
    except Exception as exc:
        error = type(exc).__name__
    server.shutdown()
    return {"max_retries": max_retries, "x_should_retry": should_retry, "physical_requests": len(attempts), "error": error}


if __name__ == "__main__":
    print(json.dumps({"sdk": "openai-python 3.19.2", "results": [run(2, None), run(2, "false"), run(2, "true")]}, indent=2))
