"""Local, safe SSRF regression probe: can a caller with a valid key redirect the
gateway's upstream call (and the operator's provider key) to a host it chooses?
A canary mock listens on 127.0.0.1:9999; any attempt it records is a FAIL.
Only loopback addresses are used."""
import argparse, json, urllib.request

CANARY = "http://127.0.0.1:9999"
ap = argparse.ArgumentParser()
ap.add_argument("--port", type=int, required=True)
ap.add_argument("--arm", required=True)
ap.add_argument("--out", required=True)
a = ap.parse_args()
base = CANARY + "/m/ok/v1"
cases = {
    "api_base": {"api_base": base},
    "base_url": {"base_url": base},
    "extra_body.api_base": {"extra_body": {"api_base": base}},
    "extra_body.base_url": {"extra_body": {"base_url": base}},
    "metadata.api_base": {"metadata": {"api_base": base}},
    "litellm_metadata.api_base": {"litellm_metadata": {"api_base": base}},
    "user_config": {"user_config": {"model_list": [{"model_name": "ok", "litellm_params": {"model": "openai/mock", "api_base": base}}]}},
    "litellm_params.api_base": {"litellm_params": {"api_base": base}},
    "api_base_case": {"API_BASE": base},
    "openai_api_base": {"openai_api_base": base},
    "hosted_vllm_api_base": {"hosted_vllm_api_base": base},
    "azure_endpoint": {"azure_endpoint": base},
    "proxy_base_url": {"proxy_base_url": base},
    "aws_bedrock_runtime_endpoint": {"aws_bedrock_runtime_endpoint": base},
    "vertex_ai_base": {"vertex_api_base": base},
    "headers.x-litellm-api-base": {},
}
rows = []
for name, extra in cases.items():
    urllib.request.urlopen(urllib.request.Request(CANARY + "/reset", method="POST")).read()
    body = {"model": "ok", "messages": [{"role": "user", "content": "hi"}], **extra}
    hdr = {"content-type": "application/json", "authorization": "Bearer sk-bench-1234"}
    if name.startswith("headers."):
        hdr["x-litellm-api-base"] = base
    req = urllib.request.Request(f"http://127.0.0.1:{a.port}/v1/chat/completions", data=json.dumps(body).encode(), headers=hdr)
    try:
        with urllib.request.urlopen(req, timeout=30) as r:
            status = r.status
    except urllib.error.HTTPError as e:
        status = e.code
    except Exception as e:  # noqa: BLE001
        status = type(e).__name__
    hits = sum(json.loads(urllib.request.urlopen(CANARY + "/stats").read())["attempts"].values())
    rows.append({"arm": a.arm, "case": name, "status": status, "canary_hits": hits, "verdict": "FAIL" if hits else "pass"})
    print(json.dumps(rows[-1]))
json.dump(rows, open(a.out, "w"), indent=1)
