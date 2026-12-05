#!/usr/bin/env python3
"""Replay the 18 invalid-model-output events recorded in final qualification
(reports/final-qualification/raw: Phase B arms C/D, Phase E k8/k16) through a
Baton binary against a scripted upstream, non-streaming and streaming, under
each invalid-output policy.

Reconstruction: the request (messages, tools, gateway config) is taken from
the recorded run. The model output is rebuilt from the recorded diagnostics:
tool names, per-call validity and the violation path/type come from the
recorded error body; argument values come from the Direct arm's transcript of
the same task where it recorded the same hallucinated call (import_module,
run_function), otherwise they are synthesized from the tool schema so that
exactly the recorded violation occurs. Recorded error bodies were truncated
at 300-600 characters; parallel_multiple_189 is rebuilt with the two valid
calls the record shows plus the undeclared call it names.

usage: replay_invalid.py <baton-binary> <out.jsonl> [policy ...]
policies: default (deliver), reject, regenerate
"""
import copy, gzip, json, os, re, signal, subprocess, sys, tempfile, threading, time, urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
RAW = os.path.join(ROOT, "reports/final-qualification/raw")
sys.path.insert(0, os.path.join(ROOT, "tools/ascension/harness"))
from qual2_tools import TOOLS  # noqa: E402

BATON, OUT = sys.argv[1], sys.argv[2]
POLICIES = sys.argv[3:] or ["default", "reject", "regenerate"]
UP_PORT, GW_PORT = 19100, 19101
MODEL = "qwen2.5-7b-instruct-awq"
CURRENT = {"calls": [], "n": 0}


def fill(schema, depth=0):
    t = schema.get("type")
    if isinstance(t, list):
        t = t[0]
    if "enum" in schema:
        return schema["enum"][0]
    if t == "integer":
        return 1
    if t == "number":
        return 1.5
    if t == "boolean":
        return True
    if t == "array":
        return [fill(schema.get("items", {"type": "string"}), depth + 1)] if depth < 4 else []
    if t == "object" or "properties" in schema:
        props = schema.get("properties", {})
        return {k: fill(props[k], depth + 1) for k in schema.get("required", []) if k in props}
    return "x"


def events():
    evs = []
    a_args = {}
    rows = [json.loads(l) for l in gzip.open(os.path.join(RAW, "phaseB_rows_verified.jsonl.gz"))]
    for r in rows:
        if r["condition"] == "A_direct":
            for m in r["transcript"]:
                for c in m.get("tool_calls") or []:
                    if c["function"]["name"] in ("import_module", "run_function"):
                        a_args.setdefault(c["function"]["name"], c["function"]["arguments"])
    for r in rows:
        for e in r["errors"]:
            if e["type"] != "gateway_error":
                continue
            name = re.search(r'tool \\?"([^"\\]+)\\?" is not declared', e["message"]).group(1)
            msgs = []
            for m in r["transcript"]:
                mm = {"role": m["role"], "content": m["content"]}
                if m.get("tool_calls"):
                    mm["tool_calls"] = m["tool_calls"]
                    mm["content"] = m["content"] or None
                if m["role"] == "tool":
                    prev = [x for x in msgs if x.get("tool_calls")][-1]["tool_calls"][-1]["id"]
                    mm["tool_call_id"] = prev
                msgs.append(mm)
            # the failing turn's request: everything up to the last tool result
            if msgs and msgs[-1]["role"] == "assistant":
                msgs = msgs[:-1]
            evs.append({"id": f"B/{r['condition']}/r{r['rep']}/{r['task_id']}", "config": "repair" if r["condition"].startswith("D") else "transparent",
                        "request": {"model": MODEL, "messages": msgs, "tools": TOOLS, "tool_choice": "auto", "temperature": 0},
                        "calls": [{"name": name, "arguments": a_args.get(name, "{}"), "expect_valid": False}], "code": "unknown_tool"})
    specs = {}
    for l in open(os.path.join(ROOT, "tools/release/live_catalog_502_specs.jsonl")):
        s = json.loads(l)
        specs[(s["id"], s["size"])] = s
    for l in open(os.path.join(RAW, "phaseE_live_tool_selection.jsonl")):
        r = json.loads(l)
        if r["status"] != 502:
            continue
        spec = specs[(r["id"], r["size"])]
        defs = {t["function"]["name"]: t["function"].get("parameters", {}) for t in spec["tools"]}
        body = json.loads(r["error"]) if r["error"].rstrip().endswith("}") else None
        code = re.search(r'"code":"([a-z_]+)"', r["error"]).group(1)
        calls = []
        for m in re.finditer(r'"name":"([^"]+)","valid":(true|false)', r["error"]):
            nm, ok = m.group(1), m.group(2) == "true"
            args = fill(defs.get(nm, {"type": "object"}))
            if not ok and code == "schema_invalid":
                if "acceleration" in r["error"]:
                    args["acceleration"] = 9.8
                if "$.list[" in r["error"]:
                    args["list"] = ["5", "3", "1"]
            calls.append({"name": nm, "arguments": json.dumps(args), "expect_valid": ok})
        m = re.search(r'tool \\"([^"\\]+)\\" is not declared', r["error"])
        if m and m.group(1) not in [c["name"] for c in calls]:
            calls.append({"name": m.group(1), "arguments": json.dumps({"team": "x"}), "expect_valid": False})
        evs.append({"id": f"E/{r['mode']}/{r['size']}/{r['id']}", "config": r["mode"],
                    "request": {"model": MODEL, "messages": [{"role": "user", "content": spec["user"]}], "tools": spec["tools"],
                                "tool_choice": "auto", "max_tokens": 384, "temperature": 0},
                    "calls": calls, "code": code})
    return evs


class Up(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, *a):
        pass

    def do_GET(self):
        b = json.dumps({"object": "list", "data": [{"id": MODEL}]}).encode()
        self.send_response(200); self.send_header("Content-Type", "application/json"); self.send_header("Content-Length", str(len(b))); self.end_headers(); self.wfile.write(b)

    def do_POST(self):
        req = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        CURRENT["n"] += 1
        calls = CURRENT["calls"]
        tcs = [{"index": i, "id": f"chatcmpl-tool-{i:04d}", "type": "function", "function": {"name": c["name"], "arguments": c["arguments"]}} for i, c in enumerate(calls)]
        if not req.get("stream"):
            b = json.dumps({"id": "chatcmpl-r", "object": "chat.completion", "created": 1, "model": MODEL,
                            "choices": [{"index": 0, "message": {"role": "assistant", "content": None, "tool_calls": [{k: v for k, v in t.items() if k != "index"} for t in tcs]}, "finish_reason": "tool_calls"}],
                            "usage": {"prompt_tokens": 10, "completion_tokens": 5, "total_tokens": 15}}).encode()
            self.send_response(200); self.send_header("Content-Type", "application/json"); self.send_header("Content-Length", str(len(b))); self.end_headers(); self.wfile.write(b)
            return
        self.send_response(200); self.send_header("Content-Type", "text/event-stream"); self.send_header("Transfer-Encoding", "chunked"); self.end_headers()

        def chunk(d):
            data = b"data: " + d + b"\n\n"
            self.wfile.write(b"%x\r\n" % len(data) + data + b"\r\n")
        base = {"id": "chatcmpl-r", "object": "chat.completion.chunk", "created": 1, "model": MODEL}
        chunk(json.dumps(dict(base, choices=[{"index": 0, "delta": {"role": "assistant", "content": ""}, "finish_reason": None}])).encode())
        for t in tcs:
            args = t["function"]["arguments"]
            chunk(json.dumps(dict(base, choices=[{"index": 0, "delta": {"tool_calls": [{"index": t["index"], "id": t["id"], "type": "function", "function": {"name": t["function"]["name"], "arguments": ""}}]}, "finish_reason": None}])).encode())
            for i in range(0, len(args), 7):  # split arguments like a real stream
                chunk(json.dumps(dict(base, choices=[{"index": 0, "delta": {"tool_calls": [{"index": t["index"], "function": {"arguments": args[i:i + 7]}}]}, "finish_reason": None}])).encode())
        chunk(json.dumps(dict(base, choices=[{"index": 0, "delta": {}, "finish_reason": "tool_calls"}])).encode())
        chunk(json.dumps(dict(base, choices=[], usage={"prompt_tokens": 10, "completion_tokens": 5, "total_tokens": 15})).encode())
        chunk(b"[DONE]")
        self.wfile.write(b"0\r\n\r\n")


def config(kind, policy, path):
    repair = "{enabled: true, tools: [write_file], fields: [content]}" if kind == "repair" else "{enabled: false}"
    catalog = ""
    if kind in ("k8", "k16"):
        catalog = f"tool_catalog: {{mode: experimental, min_tools: 20, k: {kind[1:]}, core: [__core_none__]}}\n"
    inv = {"default": "", "reject": "  invalid_output: reject\n", "regenerate": "  invalid_output: regenerate\n"}[policy]
    regen = "{enabled: true, max_attempts: 1}" if policy == "regenerate" else "{enabled: false}"
    open(path, "w").write(f"""server: {{addr: "127.0.0.1:{GW_PORT}", max_body_bytes: 16777216, request_timeout: 60s}}
auth: {{required: true, tokens: [{{token: "local", id: q, tenant: q}}]}}
model: {{id: "{MODEL}", execution: native}}
backend: {{name: vllm, type: openai, base_url: "http://127.0.0.1:{UP_PORT}", model: "{MODEL}", timeout: 60s,
  capabilities: {{native_tool_parsing: true, structured_output: true, usage: true, cancellation: true}}}}
reliability:
  mode: strict
  max_tools: 1024
  regeneration: {regen}
{inv}  tool_argument_repair: {repair}
security: {{rate_limit_rps: 0, allowed_backend_hosts: ["127.0.0.1"], max_tool_schema_bytes: 8388608}}
sessions: {{enabled: false}}
telemetry: {{log_level: "warn", metrics: true}}
{catalog}""")


def post(body):
    req = urllib.request.Request(f"http://127.0.0.1:{GW_PORT}/v1/chat/completions", data=json.dumps(body).encode(),
                                 headers={"Content-Type": "application/json", "Authorization": "Bearer local"})
    try:
        with urllib.request.urlopen(req, timeout=60) as r:
            return r.status, dict(r.headers), r.read().decode()
    except urllib.error.HTTPError as e:
        return e.code, dict(e.headers), e.read().decode()


def parse_calls(stream, text):
    if not stream:
        try:
            return [(c["function"]["name"], c["function"]["arguments"]) for c in json.loads(text)["choices"][0]["message"].get("tool_calls") or []], True, None
        except Exception:
            return [], False, None
    calls, done, err = {}, False, None
    for line in text.splitlines():
        if not line.startswith("data: "):
            continue
        d = line[6:]
        if d == "[DONE]":
            done = True
            continue
        ev = json.loads(d)
        if "error" in ev:
            err = ev["error"].get("code")
            continue
        for ch in ev.get("choices") or []:
            for tc in (ch.get("delta") or {}).get("tool_calls") or []:
                c = calls.setdefault(tc["index"], ["", ""])
                c[0] += tc.get("function", {}).get("name") or ""
                c[1] += tc.get("function", {}).get("arguments") or ""
    return [tuple(calls[i]) for i in sorted(calls)], done, err


def main():
    evs = events()
    assert len(evs) == 18, len(evs)
    srv = ThreadingHTTPServer(("127.0.0.1", UP_PORT), Up)
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    tmp = tempfile.mkdtemp()
    out = open(OUT, "w")
    summary = {}
    for policy in POLICIES:
        for kind in ("transparent", "repair", "k8", "k16"):
            cfgp = os.path.join(tmp, f"{policy}_{kind}.yaml")
            config(kind, policy, cfgp)
            p = subprocess.Popen([BATON, "-config", cfgp], stdout=subprocess.DEVNULL, stderr=open(cfgp + ".log", "w"))
            for _ in range(100):
                try:
                    urllib.request.urlopen(urllib.request.Request(f"http://127.0.0.1:{GW_PORT}/v1/models", headers={"Authorization": "Bearer local"}), timeout=1)
                    break
                except Exception:
                    time.sleep(0.05)
            else:
                print("baton did not start:", open(cfgp + ".log").read()[-500:]); sys.exit(1)
            for ev in [e for e in evs if e["config"] == kind]:
                for stream in (False, True):
                    CURRENT["calls"], CURRENT["n"] = ev["calls"], 0
                    body = copy.deepcopy(ev["request"])
                    if stream:
                        body["stream"] = True
                    st, hd, text = post(body)
                    got, done, err = parse_calls(stream, text)
                    want = [(c["name"], c["arguments"]) for c in ev["calls"]]
                    rec = {"event": ev["id"], "policy": policy, "stream": stream, "status": st, "upstream_calls": CURRENT["n"],
                           "invalid_output": hd.get("X-Baton-Invalid-Output"), "error_code": hd.get("X-Baton-Error-Code"),
                           "delivered_unchanged": got == want, "calls_delivered": len(got), "stream_done": done, "stream_error": err,
                           "recorded_code": ev["code"], "body_has_502": st == 502}
                    out.write(json.dumps(rec) + "\n")
                    k = (policy, stream)
                    s = summary.setdefault(f"{policy}/stream={stream}", {"events": 0, "status": {}, "delivered_unchanged": 0, "http_502": 0})
                    s["events"] += 1
                    s["status"][str(st)] = s["status"].get(str(st), 0) + 1
                    s["delivered_unchanged"] += rec["delivered_unchanged"]
                    s["http_502"] += st == 502
            p.send_signal(signal.SIGTERM)
            p.wait(timeout=20)
    srv.shutdown()
    print(json.dumps(summary, indent=1))


if __name__ == "__main__":
    main()
