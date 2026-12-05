#!/usr/bin/env python3
"""Local qualification smoke harness for the integrated Baton binary.

No paid resources: every arm talks to a recording mock upstream on 127.0.0.1.
The product under test is the real `baton` binary (built from this tree);
Python only orchestrates, mocks the backend and checks evidence.

Arms (paper section 86):
  A  direct            client -> mock
  C  baton_transparent client -> baton (all intelligence off) -> mock
  D  baton_tools       tool_catalog experimental
  E  baton_generation  response_format validation enforce, runtime vllm-0.10
  F  baton_combined    D + E (each request is eligible for one mechanism)
  G  direct_equivalent client applies the equivalent intervention itself
     (sends response_format directly; sends the full catalog for tool arms)
  B  LiteLLM is not run here (needs a pinned litellm install); see 08.

Usage:
  python3 -I tools/apex/qualsmoke/qualsmoke.py --baton ./bin/baton --out smoke.jsonl
  python3 -I tools/apex/qualsmoke/qualsmoke.py --direct-only --out smoke.jsonl

Exit status is non-zero if any executed check fails.
"""
import argparse
import http.client
import http.server
import json
import os
import socket
import subprocess
import sys
import tempfile
import threading
import time

ROOT = os.path.normpath(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", ".."))
MODEL = "qwen2.5-0.5b-instruct"
SCHEMA = {"type": "object", "properties": {"name": {"type": "string"}, "port": {"type": "integer", "minimum": 1},
                                            "tags": {"type": "array", "items": {"type": "string"}}},
          "required": ["name", "port", "tags"], "additionalProperties": False}
TOKEN = "smoke-token-" + "x" * 24


def free_port():
    s = socket.socket()
    s.bind(("127.0.0.1", 0))
    p = s.getsockname()[1]
    s.close()
    return p


class Recorder:
    """Recording mock upstream: one record per physical request."""

    def __init__(self):
        self.lock = threading.Lock()
        self.requests = []
        self.bad_structured = False

    def handler(rec):
        class H(http.server.BaseHTTPRequestHandler):
            def log_message(self, *a):
                pass

            def do_GET(self):
                if self.path == "/__requests":
                    with rec.lock:
                        b = json.dumps(rec.requests).encode()
                    self.send_response(200)
                    self.send_header("Content-Type", "application/json")
                    self.end_headers()
                    self.wfile.write(b)
                    return
                if self.path == "/__bad_structured":
                    rec.bad_structured = True
                elif self.path == "/__good_structured":
                    rec.bad_structured = False
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.end_headers()
                self.wfile.write(b'{"status":"ok","object":"list","data":[{"id":"%s"}]}' % MODEL.encode())

            def do_POST(self):
                body = json.loads(self.rfile.read(int(self.headers.get("Content-Length", 0))) or b"{}")
                with rec.lock:
                    rec.requests.append(body)
                tools = body.get("tools") or []
                msg = {"role": "assistant", "content": "plain answer"}
                finish = "stop"
                if body.get("response_format"):
                    obj = {"name": "api", "port": 0 if rec.bad_structured else 8080, "tags": ["a"]}
                    msg = {"role": "assistant", "content": json.dumps(obj)}
                elif tools:
                    name = tools[-1]["function"]["name"]
                    msg = {"role": "assistant", "content": None, "tool_calls": [
                        {"id": "call_1", "type": "function", "function": {"name": name, "arguments": "{\"id\":\"7\"}"}}]}
                    finish = "tool_calls"
                usage = {"prompt_tokens": 10 + 50 * len(tools), "completion_tokens": 5, "total_tokens": 15 + 50 * len(tools)}
                if body.get("stream"):
                    self.send_response(200)
                    self.send_header("Content-Type", "text/event-stream")
                    self.end_headers()
                    delta = {"role": "assistant"}
                    if msg.get("content"):
                        delta["content"] = msg["content"]
                    if msg.get("tool_calls"):
                        delta["tool_calls"] = [dict(msg["tool_calls"][0], index=0)]
                    for ch in ({"choices": [{"index": 0, "delta": delta}]},
                               {"choices": [{"index": 0, "delta": {}, "finish_reason": finish}], "usage": usage}):
                        ch.update(id="m", object="chat.completion.chunk", created=1, model=MODEL)
                        self.wfile.write(b"data: " + json.dumps(ch).encode() + b"\n\n")
                    self.wfile.write(b"data: [DONE]\n\n")
                    return
                out = {"id": "m", "object": "chat.completion", "created": 1, "model": MODEL,
                       "choices": [{"index": 0, "message": msg, "finish_reason": finish}], "usage": usage}
                b = json.dumps(out).encode()
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(b)))
                self.end_headers()
                self.wfile.write(b)
        return H


def catalog(n):
    tools = []
    for i in range(n):
        name, desc = "svc_%02d" % i, "generic helper %d" % i
        if i == 0:
            name = "read_file"
        if i == 1:
            name = "write_file"
        if i == 7:
            desc = "settle an overdue invoice for a customer"
        tools.append({"type": "function", "function": {"name": name, "description": desc, "parameters": {
            "type": "object", "properties": {"id": {"type": "string"}}, "required": ["id"], "additionalProperties": False}}})
    return tools


def workload():
    """(case id, body, expectations) — each request targets one mechanism."""
    user = [{"role": "user", "content": "settle the overdue invoice"}]
    yield "plain", {"model": MODEL, "messages": [{"role": "user", "content": "hello"}]}, {}
    yield "plain_stream", {"model": MODEL, "stream": True, "messages": [{"role": "user", "content": "hello"}]}, {}
    yield "catalog_30", {"model": MODEL, "messages": user, "tools": catalog(30)}, {"tools": True}
    yield "catalog_19", {"model": MODEL, "messages": user, "tools": catalog(19)}, {"tools_below_min": True}
    hist = user + [{"role": "assistant", "content": None, "tool_calls": [{"id": "c1", "type": "function", "function": {"name": "svc_25", "arguments": "{\"id\":\"1\"}"}}]},
                   {"role": "tool", "tool_call_id": "c1", "content": "ok"}]
    yield "catalog_restore", {"model": MODEL, "messages": hist, "tools": catalog(30)}, {"restore": True}
    rf = {"type": "json_schema", "json_schema": {"name": "cfg", "schema": SCHEMA}}
    yield "structured", {"model": MODEL, "messages": [{"role": "user", "content": "config"}], "response_format": rf}, {"structured": True}
    yield "structured_stream", {"model": MODEL, "stream": True, "messages": [{"role": "user", "content": "config"}], "response_format": rf}, {"structured": True}
    unenf = dict(SCHEMA, dependentRequired={"name": ["port"]})
    yield "structured_unenforceable", {"model": MODEL, "messages": [{"role": "user", "content": "config"}],
                                       "response_format": {"type": "json_schema", "json_schema": {"name": "cfg", "schema": unenf}}}, {"unenforceable": True}
    yield "structured_with_tools", {"model": MODEL, "messages": user, "response_format": rf, "tools": catalog(3)}, {"structured_tools": True}


def post(port, body, auth):
    c = http.client.HTTPConnection("127.0.0.1", port, timeout=30)
    hdr = {"Content-Type": "application/json"}
    if auth:
        hdr["Authorization"] = "Bearer " + TOKEN
    c.request("POST", "/v1/chat/completions", json.dumps(body), hdr)
    r = c.getresponse()
    data = r.read()
    h = {k.lower(): v for k, v in r.getheaders()}
    c.close()
    return r.status, h, data


def baton_config(mock_port, port, arm, prof_dir):
    gen = "  runtime: \"\"\n  response_format_validation: observe\n"
    cat = "  mode: off\n"
    if arm in ("E", "F"):
        gen = "  runtime: vllm-0.10\n  response_format_validation: enforce\n"
    if arm in ("D", "F"):
        cat = "  mode: experimental\n  min_tools: 20\n  k: 8\n  core: [read_file, write_file]\n"
    return f"""server:
  addr: "127.0.0.1:{port}"
  profiles_dir: "{prof_dir}"
auth:
  required: true
  tokens:
    - token_env: BATON_SMOKE_TOKEN
      id: smoke
      tenant: smoke
model:
  id: {MODEL}
  execution: native
backend:
  name: vllm
  type: openai
  base_url: "http://127.0.0.1:{mock_port}"
  model: {MODEL}
  timeout: 30s
  max_retries: 0
security:
  rate_limit_rps: 0
  allowed_backend_hosts: [127.0.0.1]
sessions:
  enabled: false
generation:
{gen}tool_catalog:
{cat}"""


def wait_ready(port, proc, timeout=20):
    end = time.time() + timeout
    while time.time() < end:
        if proc.poll() is not None:
            return False
        try:
            c = http.client.HTTPConnection("127.0.0.1", port, timeout=1)
            c.request("GET", "/healthz")
            if c.getresponse().status < 500:
                return True
        except OSError:
            time.sleep(0.2)
    return False


def check(arm, case, exp, status, hdr, data, ups, n_before):
    """Return list of failed check names for one request."""
    phys = len(ups) - n_before
    last = ups[-1] if ups else {}
    fails = []
    baton = arm in "CDEF"
    if exp.get("unenforceable"):
        if arm in "EF":
            if status != 422 or phys != 0 or b"unenforceable_schema" not in data:
                fails.append("enforce_refuses_unenforceable_before_dispatch")
            return fails, phys
        if arm in "CD" and hdr.get("x-baton-response-validation") != "partially_verified":
            fails.append("observe_reports_partially_verified")
        if status != 200 or phys != 1:
            fails.append("observe_forwards_once")
        return fails, phys
    if exp.get("structured_tools") and arm in "EF":
        if status != 422 or phys != 0:
            fails.append("vllm_rule_refuses_before_dispatch")
        return fails, phys
    if status != 200:
        fails.append("status_200")
    if phys != 1:
        fails.append("exactly_one_physical_call")
    n_up = len(last.get("tools") or [])
    if exp.get("tools"):
        pruned = arm in "DF"
        if pruned and not (n_up < 30 and hdr.get("x-baton-tool-catalog")):
            fails.append("catalog_pruned_and_reported")
        if not pruned and n_up != 30:
            fails.append("catalog_unchanged_when_off")
    if exp.get("tools_below_min") and n_up != 19:
        fails.append("below_min_unchanged")
    if exp.get("restore") and arm in "DF":
        if n_up != 30 or hdr.get("x-baton-tool-catalog-restored") != "true":
            fails.append("restore_full_catalog")
    if exp.get("structured"):
        if not last.get("response_format"):
            fails.append("response_format_forwarded")
        if baton and case.endswith("_stream") and arm in "CD":
            # Observe mode does not hold streamed bytes back, so it cannot
            # report a result in headers (stream.go); claiming one would be
            # false. Corrected after the first executable run.
            if "x-baton-response-validation" in hdr:
                fails.append("observe_stream_reports_no_result")
        elif baton and hdr.get("x-baton-response-validation") not in ("valid",):
            fails.append("validated_valid")
    if not exp and baton and "x-baton-response-validation" in hdr:
        fails.append("no_validation_on_plain")
    return fails, phys


def run_arm(arm, rec, mock_port, baton, prof_dir, out):
    proc, port, tmp = None, mock_port, None
    if arm in "CDEF":
        port = free_port()
        tmp = tempfile.mkdtemp(prefix="qualsmoke-")
        cfgp = os.path.join(tmp, "baton.yaml")
        with open(cfgp, "w") as f:
            f.write(baton_config(mock_port, port, arm, prof_dir))
        env = dict(os.environ, BATON_SMOKE_TOKEN=TOKEN)
        log = open(os.path.join(tmp, "baton.log"), "w")
        proc = subprocess.Popen([baton, "-config", cfgp], stdout=log, stderr=log, env=env, cwd=ROOT)
        if not wait_ready(port, proc):
            proc.kill()
            out.write(json.dumps({"arm": arm, "case": "startup", "pass": False, "detail": open(log.name).read()[-800:]}) + "\n")
            return False
    ok = True
    try:
        for case, body, exp in workload():
            if arm == "G" and exp.get("structured_tools"):
                continue
            n0 = len(rec.requests)
            status, hdr, data = post(port, body, auth=arm in "CDEF")
            fails, phys = check(arm, case, exp, status, hdr, data, rec.requests, n0)
            ok &= not fails
            evidence = {k: v for k, v in hdr.items() if k.startswith("x-baton")}
            out.write(json.dumps({"arm": arm, "case": case, "status": status, "physical_calls": phys,
                                  "upstream_tools": len((rec.requests[-1] if phys else {}).get("tools") or []),
                                  "upstream_response_format": bool((rec.requests[-1] if phys else {}).get("response_format")),
                                  "baton_headers": evidence, "failed_checks": fails, "pass": not fails}) + "\n")
        if arm in "EF":  # enforce: a non-conforming backend answer must not reach the client
            rec.bad_structured = True
            n0 = len(rec.requests)
            status, hdr, data = post(port, next(b for c, b, e in workload() if c == "structured"), auth=True)
            rec.bad_structured = False
            good = status == 422 and b"response_format_violation" in data and len(rec.requests) - n0 == 1
            ok &= good
            out.write(json.dumps({"arm": arm, "case": "structured_violation_enforced", "status": status,
                                  "physical_calls": len(rec.requests) - n0, "pass": good}) + "\n")
    finally:
        if proc:
            proc.terminate()
            try:
                proc.wait(10)
            except subprocess.TimeoutExpired:
                proc.kill()
    return ok


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--baton", help="path to the built baton binary")
    ap.add_argument("--direct-only", action="store_true")
    ap.add_argument("--profiles", default=os.path.join(ROOT, "profiles", "models"))
    ap.add_argument("--out", default="qualification_smoke_results.jsonl")
    ap.add_argument("--mock-only", type=int, metavar="PORT",
                    help="only serve the recording mock upstream on PORT (for container smoke); "
                         "GET /__requests returns the recorded upstream requests")
    a = ap.parse_args()
    rec = Recorder()
    if a.mock_only:
        srv = http.server.ThreadingHTTPServer(("127.0.0.1", a.mock_only), rec.handler())
        print("mock upstream on 127.0.0.1:%d" % a.mock_only, flush=True)
        srv.serve_forever()
        return
    mock_port = free_port()
    srv = http.server.ThreadingHTTPServer(("127.0.0.1", mock_port), rec.handler())
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    arms = "AG" if a.direct_only else "ACDEFG"
    if not a.direct_only and not (a.baton and os.access(a.baton, os.X_OK)):
        sys.exit("--baton must point to an executable baton binary (or use --direct-only)")
    all_ok = True
    with open(a.out, "w") as out:
        for arm in arms:
            all_ok &= run_arm(arm, rec, mock_port, a.baton, a.profiles, out)
    srv.shutdown()
    print(("PASS" if all_ok else "FAIL") + " arms=" + arms + " out=" + a.out)
    sys.exit(0 if all_ok else 1)


if __name__ == "__main__":
    main()
