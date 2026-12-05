import http.client
import http.server
import json
import os
import sys
import threading

UPSTREAM = ('127.0.0.1', 8000)
LOG = os.environ.get('PROXY_LOG', '/workspace/proxy_requests.jsonl')
lock = threading.Lock()


class H(http.server.BaseHTTPRequestHandler):
    protocol_version = 'HTTP/1.1'

    def do_POST(self):
        n = int(self.headers.get('Content-Length', '0'))
        body = self.rfile.read(n)
        with lock:
            with open(LOG, 'a', encoding='utf-8') as f:
                f.write(json.dumps({'path': self.path, 'body': body.decode('utf-8', 'replace')}) + '\n')
        conn = http.client.HTTPConnection(*UPSTREAM, timeout=300)
        headers = {k: v for k, v in self.headers.items() if k.lower() not in ('host', 'content-length')}
        conn.request('POST', self.path, body=body, headers=headers)
        r = conn.getresponse()
        self.send_response(r.status)
        for k, v in r.getheaders():
            if k.lower() in ('transfer-encoding', 'connection', 'content-length'):
                continue
            self.send_header(k, v)
        self.send_header('Transfer-Encoding', 'chunked')
        self.end_headers()
        while True:
            chunk = r.read(1024)
            if not chunk:
                break
            self.wfile.write(('%x\r\n' % len(chunk)).encode() + chunk + b'\r\n')
            self.wfile.flush()
        self.wfile.write(b'0\r\n\r\n')
        self.wfile.flush()
        conn.close()

    def log_message(self, *a):
        pass


http.server.ThreadingHTTPServer(('127.0.0.1', 8002), H).serve_forever()
