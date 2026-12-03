#!/usr/bin/env python3
"""Targeted adversarial structured-generation screen: ordinary vs vLLM guided_json."""
import json
from pathlib import Path
from openai import OpenAI

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "reports/intelligence-lab-live-round2/structured_adversarial.jsonl"
c = OpenAI(base_url="http://127.0.0.1:18000/v1", api_key="local", max_retries=0, timeout=120)
CASES = [
    ("nested", "Return a JSON object for user id 7 with tags a and b and active true.",
     {"type": "object", "properties": {"user": {"type": "object", "properties": {"id": {"type": "integer"}, "tags": {"type": "array", "items": {"type": "string"}}}, "required": ["id", "tags"], "additionalProperties": False}, "active": {"type": "boolean"}}, "required": ["user", "active"], "additionalProperties": False},
     {"user": {"id": 7, "tags": ["a", "b"]}, "active": True}),
    ("array_objects", "Return JSON with items: sku A qty 2, sku B qty 0.",
     {"type": "object", "properties": {"items": {"type": "array", "items": {"type": "object", "properties": {"sku": {"type": "string"}, "qty": {"type": "integer"}}, "required": ["sku", "qty"], "additionalProperties": False}}}, "required": ["items"], "additionalProperties": False},
     {"items": [{"sku": "A", "qty": 2}, {"sku": "B", "qty": 0}]}),
    ("escaped_code", "Return JSON with code equal to the three-line Python function f that returns 1, and language python.",
     {"type": "object", "properties": {"code": {"type": "string"}, "language": {"type": "string"}}, "required": ["code", "language"], "additionalProperties": False},
     {"code": "def f():\n    return 1", "language": "python"}),
    ("nullable", "Return JSON with middle null and last Doe.",
     {"type": "object", "properties": {"middle": {"type": ["string", "null"]}, "last": {"type": "string"}}, "required": ["middle", "last"], "additionalProperties": False},
     {"middle": None, "last": "Doe"}),
    ("enum", "Return JSON with status open.",
     {"type": "object", "properties": {"status": {"type": "string", "enum": ["open", "closed"]}}, "required": ["status"], "additionalProperties": False},
     {"status": "open"}),
    ("similar_names", "Return JSON with start_date 2026-01-02 and end_date 2026-01-04.",
     {"type": "object", "properties": {"start_date": {"type": "string", "pattern": "^[0-9-]+$"}, "end_date": {"type": "string", "pattern": "^[0-9-]+$"}}, "required": ["start_date", "end_date"], "additionalProperties": False},
     {"start_date": "2026-01-02", "end_date": "2026-01-04"}),
    ("embedded_json", "Return JSON with payload as the JSON document string for a=1.",
     {"type": "object", "properties": {"payload": {"type": "string"}}, "required": ["payload"], "additionalProperties": False},
     {"payload": "{\"a\":1}"}),
    ("long_array", "Return JSON with ids 1 through 10 inclusive.",
     {"type": "object", "properties": {"ids": {"type": "array", "items": {"type": "integer"}, "minItems": 10, "maxItems": 10}}, "required": ["ids"], "additionalProperties": False},
     {"ids": list(range(1, 11))}),
]
rows = []
for name, prompt, schema, expected in CASES:
    for condition in ["ordinary", "guided_json"]:
        kw = {"model": "qwen2.5-7b-instruct-awq", "messages": [{"role": "user", "content": prompt + " Return only JSON."}], "temperature": 0, "max_tokens": 300, "seed": 137}
        if condition == "guided_json":
            kw["extra_body"] = {"guided_json": schema}
        try:
            r = c.chat.completions.create(**kw)
            text = r.choices[0].message.content or ""
            try:
                got = json.loads(text)
                valid = True
            except Exception:
                got, valid = None, False
            rows.append({"case": name, "condition": condition, "valid_json": valid, "semantic": got == expected, "expected": expected, "observed": got, "usage": r.usage.model_dump() if r.usage else {}, "text": text[:800]})
        except Exception as e:
            rows.append({"case": name, "condition": condition, "error": type(e).__name__ + ": " + str(e)[:300]})
OUT.write_text("\n".join(json.dumps(r, sort_keys=True) for r in rows) + "\n", encoding="utf-8")
summary = {}
for cond in ["ordinary", "guided_json"]:
    rr = [r for r in rows if r.get("condition") == cond]
    summary[cond] = {"n": len(rr), "valid": sum(r.get("valid_json", False) for r in rr), "semantic": sum(r.get("semantic", False) for r in rr), "tokens": sum((r.get("usage") or {}).get("total_tokens", 0) for r in rr), "errors": sum("error" in r for r in rr)}
(ROOT / "reports/intelligence-lab-live-round2/structured_adversarial_summary.json").write_text(json.dumps(summary, indent=1), encoding="utf-8")
print(json.dumps(summary, indent=1))
