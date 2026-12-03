import json
import os
from transformers import AutoTokenizer

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
MODEL = os.path.join(ROOT, "profiles", "models", "qwen2.5-0.5b-instruct")
OUT = os.path.join(ROOT, "tests", "fixtures", "template", "cases.json")

tok = AutoTokenizer.from_pretrained(MODEL)

def tool(name, desc, params, strict=False):
    fn = {"name": name}
    if desc:
        fn["description"] = desc
    fn["parameters"] = params
    if strict:
        fn["strict"] = True
    return {"type": "function", "function": fn}

path_schema = {
    "type": "object",
    "properties": {
        "path": {"type": "string", "description": "file path"},
        "line": {"type": "integer", "minimum": 1},
    },
    "required": ["path", "line"],
    "additionalProperties": False,
}

unicode_schema = {
    "type": "object",
    "properties": {
        "text": {"type": "string", "description": "héllo 😀 \"quoted\""},
        "flags": {"type": "array", "items": {"type": "string"}},
        "ratio": {"type": "number"},
        "nested": {"type": "object", "properties": {"ok": {"type": "boolean"}}},
    },
}

cases = []
def add(name, messages, tools=None, gen=True):
    cases.append({"name": name, "messages": messages, "tools": tools or [], "add_generation_prompt": gen})

add("no_tools_system", [
    {"role": "system", "content": "S"},
    {"role": "user", "content": "U"},
])
add("no_tools_no_system", [{"role": "user", "content": "U"}])
add("no_tools_multiturn", [
    {"role": "user", "content": "U1"},
    {"role": "assistant", "content": "A1"},
    {"role": "user", "content": "U2"},
])
add("tools_system", [
    {"role": "system", "content": "You are a coding agent."},
    {"role": "user", "content": "Read a.go"},
], [tool("read_file", "Read a file", path_schema)])
add("tools_no_system", [
    {"role": "user", "content": "Read a.go"},
], [tool("read_file", "Read a file", path_schema)])
add("tools_two", [
    {"role": "system", "content": "S"},
    {"role": "user", "content": "U"},
], [tool("read_file", "Read a file", path_schema), tool("write_file", "Write", unicode_schema, strict=True)])

add("assistant_tool_call", [
    {"role": "system", "content": "S"},
    {"role": "user", "content": "U"},
    {"role": "assistant", "content": None, "tool_calls": [
        {"type": "function", "function": {"name": "read_file", "arguments": {"path": "a.go", "line": 1}}},
    ]},
    {"role": "tool", "content": "package main", "tool_call_id": "c1"},
    {"role": "user", "content": "now fix"},
], [tool("read_file", "Read a file", path_schema)])

add("assistant_tool_call_with_content", [
    {"role": "user", "content": "U"},
    {"role": "assistant", "content": "Let me read.", "tool_calls": [
        {"type": "function", "function": {"name": "read_file", "arguments": {"path": "a.go", "line": 1}}},
    ]},
    {"role": "tool", "content": "x", "tool_call_id": "c1"},
], [tool("read_file", "Read a file", path_schema)])

add("parallel_tool_results", [
    {"role": "user", "content": "U"},
    {"role": "assistant", "content": "", "tool_calls": [
        {"type": "function", "function": {"name": "read_file", "arguments": {"path": "a.go", "line": 1}}},
        {"type": "function", "function": {"name": "read_file", "arguments": {"path": "b.go", "line": 2}}},
    ]},
    {"role": "tool", "content": "A", "tool_call_id": "c1"},
    {"role": "tool", "content": "B", "tool_call_id": "c2"},
    {"role": "user", "content": "next"},
], [tool("read_file", "Read a file", path_schema)])

add("unicode", [
    {"role": "system", "content": "Système 😀"},
    {"role": "user", "content": "héllo\nworld\t\"quoted\""},
    {"role": "assistant", "content": "ok"},
    {"role": "user", "content": "done"},
], [tool("write_file", "écrire 😀", unicode_schema)])

add("float_args", [
    {"role": "user", "content": "U"},
    {"role": "assistant", "content": None, "tool_calls": [
        {"type": "function", "function": {"name": "write_file", "arguments": {"text": "x", "ratio": 1.5, "flags": ["a", "b"]}}},
    ]},
], [tool("write_file", "Write", unicode_schema)])

add("no_gen_prompt", [
    {"role": "user", "content": "U"},
], None, gen=False)

failures = 0
for c in cases:
    try:
        expected = tok.apply_chat_template(
            c["messages"], tools=c["tools"] or None, tokenize=False,
            add_generation_prompt=c["add_generation_prompt"],
        )
        c["expected"] = expected
    except Exception as e:  # noqa
        c["expected"] = None
        c["error"] = str(e)
        failures += 1

os.makedirs(os.path.dirname(OUT), exist_ok=True)
with open(OUT, "w", encoding="utf-8", newline="\n") as f:
    json.dump({"model": "Qwen/Qwen2.5-0.5B-Instruct", "tokenizer": "transformers", "cases": cases}, f,
              ensure_ascii=False, indent=1)
    f.write("\n")
print(f"wrote {len(cases)} cases to {OUT}, errors={failures}")
