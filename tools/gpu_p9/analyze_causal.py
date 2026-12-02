import json, pathlib
base = pathlib.Path(r"reports/phase9/evidence/gpu_causal")
conds = ["direct","litellm","c30n","p8n"]
out = {"environment": {"gpu":"NVIDIA RTX 4000 Ada Generation 20475 MiB", "vllm":"0.10.2", "torch":"2.8.0+cu129", "transformers":"4.56.2", "model":"Qwen2.5-7B-Instruct-AWQ", "served_model":"qwen2.5-7b-instruct-awq", "max_model_len":16384, "tool_parser":"hermes", "gpu_memory_utilization":0.85}, "conditions":{}, "sample_task":"q2_create_001"}
for c in conds:
    resf = {"direct":"direct_native","litellm":"litellm_native","c30n":"c30_native","p8n":"p8_native"}[c]
    rows = [json.loads(l) for l in open(base / (resf + ".jsonl"), encoding="utf-8")]
    caps = [json.loads(l) for l in open(base / (c + ".jsonl"), encoding="utf-8")]
    successes = sum(bool(r["success"]) for r in rows)
    reasons = {}
    for r in rows:
        key = "literal_backslash_n" if "unexpected character after line continuation" in r["reason"] else r["reason"].split("\n")[0][:120]
        reasons[key] = reasons.get(key, 0) + 1
    sample = None
    for cap in caps:
        req = json.loads(cap["request_text"])
        if "q2_create_001" not in json.dumps(req):
            continue
        resp = json.loads(cap["response_text"])
        args = resp["choices"][0]["message"]["tool_calls"][0]["function"]["arguments"]
        inner = json.loads(args)
        sample = {"request_sha256": cap["request_sha256"], "request_bytes": cap["request_bytes"], "response_sha256": cap["response_sha256"], "has_additionalProperties_false": "additionalProperties" in cap["request_text"], "raw_arguments": args, "decoded_content": inner["content"]}
        break
    out["conditions"][c] = {"tasks": len(rows), "success": successes, "success_rate": successes/len(rows), "failure_classes": reasons, "captured_requests": len(caps), "sample": sample}
with open(base / "causal_finding.json", "w", encoding="utf-8") as f:
    json.dump(out, f, indent=2)
print(json.dumps(out, indent=2)[:4000])
