"""Render the pinned Qwen template with assistant content null vs missing.
Uses the frozen template; no model, no network."""
import hashlib
import json
from pathlib import Path
from jinja2 import Environment

ROOT = Path(__file__).resolve().parents[2]
tmpl = (ROOT / "profiles/models/qwen2.5-0.5b-instruct/chat_template.jinja").read_text(encoding="utf-8")
env = Environment(trim_blocks=True, lstrip_blocks=True)
t = env.from_string(tmpl)
tools = [{"type": "function", "function": {"name": "write_file", "description": "write",
          "parameters": {"type": "object", "properties": {"path": {"type": "string"}, "content": {"type": "string"}},
                         "required": ["path", "content"]}}}]
base = [
    {"role": "system", "content": "You are a coding agent."},
    {"role": "user", "content": "write it"},
    {"role": "assistant", "content": None, "tool_calls": [
        {"id": "call_1", "type": "function", "function": {
            "name": "write_file", "arguments": '{"path":"a.py","content":"def f():\\\\n    return 1"}'}}]},
    {"role": "tool", "tool_call_id": "call_1", "content": "OK"},
]
missing = json.loads(json.dumps(base))
missing[2].pop("content")
out = {}
for name, msgs in (("null_content", base), ("missing_content", missing)):
    # The template uses attribute access; Jinja renders dicts with dot access.
    prompt = t.render(messages=msgs, tools=tools, add_generation_prompt=True)
    out[name] = {"sha256": hashlib.sha256(prompt.encode()).hexdigest(), "length": len(prompt), "prompt": prompt}
print(json.dumps({k: {"sha256": v["sha256"], "length": v["length"]} for k, v in out.items()}, indent=1))
print("identical", out["null_content"]["sha256"] == out["missing_content"]["sha256"])
path = ROOT / "tools/qual3/qwen_null_render.json"
path.write_text(json.dumps(out, indent=1), encoding="utf-8")
print("wrote", path)
