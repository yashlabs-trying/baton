#!/usr/bin/env python3
"""Experiment A: native vLLM guided_json vs ordinary JSON instructions.

Research-only. 8 development JA tasks, same notes and model. No agent tools;
the required artifact is the assistant's JSON object.
"""
import json
import sys
from pathlib import Path

from openai import OpenAI

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "tools/intelligence_lab"))
from lab import tasks_gen  # noqa: E402

OUT = ROOT / "reports/intelligence-lab-live-round1/evidence/json_constrained.jsonl"
client = OpenAI(base_url="http://127.0.0.1:18000/v1", api_key="local", max_retries=0, timeout=120)
tasks = [t for t, _ in tasks_gen.build_partition("S", tasks_gen.SEEDS["S"], 4)] + [t for t, _ in tasks_gen.build_partition("R", tasks_gen.SEEDS["R"], 4)]
# Keep JA only; use the expected object as the generation schema.
tasks = [t for t in tasks if t["family"] == "ja"]

SCHEMA = {
    "type": "object",
    "properties": {
        "name": {"type": "string"},
        "port": {"type": "integer"},
        "tags": {"type": "array", "items": {"type": "string"}},
    },
    "required": ["name", "port", "tags"],
    "additionalProperties": False,
}


def parse(s):
    s = (s or "").strip()
    if s.startswith("```"):
        s = s.split("\n", 1)[-1].rsplit("```", 1)[0].strip()
    return json.loads(s)


rows = []
for t in tasks:
    notes = t["initial_files"]["notes.txt"]
    prompt = notes + "\n" + t["instruction"] + "\nReturn only the JSON object, no prose or markdown."
    for condition in ["ordinary", "guided_json"]:
        kwargs = {"model": "qwen2.5-7b-instruct-awq", "messages": [{"role": "user", "content": prompt}],
                  "temperature": 0, "max_tokens": 220, "seed": 136}
        if condition == "guided_json":
            kwargs["extra_body"] = {"guided_json": SCHEMA}
        try:
            r = client.chat.completions.create(**kwargs)
            text = r.choices[0].message.content
            usage = r.usage.model_dump() if r.usage else {}
            try:
                got = parse(text)
                valid = True
            except Exception:
                got, valid = None, False
            semantic = valid and got == t["verifier"]["expected"]
            rows.append({"task_id": t["id"], "condition": condition, "valid_json": valid, "semantic_correct": semantic,
                         "observed": got, "expected": t["verifier"]["expected"], "usage": usage,
                         "finish_reason": r.choices[0].finish_reason, "text": (text or "")[:1000]})
        except Exception as exc:
            rows.append({"task_id": t["id"], "condition": condition, "error": type(exc).__name__ + ": " + str(exc)[:300]})
OUT.parent.mkdir(parents=True, exist_ok=True)
OUT.write_text("\n".join(json.dumps(r, sort_keys=True) for r in rows) + "\n", encoding="utf-8")
summary = {}
for c in ["ordinary", "guided_json"]:
    rr = [r for r in rows if r.get("condition") == c]
    summary[c] = {"n": len(rr), "valid_json": sum(1 for r in rr if r.get("valid_json")),
                  "semantic_correct": sum(1 for r in rr if r.get("semantic_correct")),
                  "tokens": sum((r.get("usage") or {}).get("total_tokens", 0) for r in rr),
                  "errors": sum(1 for r in rr if "error" in r)}
(ROOT / "reports/intelligence-lab-live-round1/evidence/json_constrained_summary.json").write_text(json.dumps(summary, indent=1), encoding="utf-8")
print(json.dumps(summary, indent=1))
