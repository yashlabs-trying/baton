#!/usr/bin/env python3
"""Exact Qwen2.5 prompt-token accounting without model weights.

Tokenizer: Qwen's byte-level BPE (qwen.tiktoken, 151,643 merges, shipped in
the dashscope PyPI wheel; Qwen2/Qwen2.5 use the same vocabulary) with the
pre-tokenizer regex from Qwen's tokenizer and the three ChatML specials.
Template: the Baton profile's chat_template.jinja rendered with jinja2 and
HF-compatible filters. Validated against vLLM-reported prompt_tokens in
validate() (Phase 13.6 recordings).
"""
import json
import os
import sys

import jinja2
import tiktoken

HERE = os.path.dirname(os.path.abspath(__file__))
PAT = r"""(?i:'s|'t|'re|'ve|'m|'ll|'d)|[^\r\n\p{L}\p{N}]?\p{L}+|\p{N}| ?[^\s\p{L}\p{N}]+[\r\n]*|\s*[\r\n]+|\s+(?!\S)|\s+"""


def _ranks(path):
    import base64
    out = {}
    for line in open(path, "rb"):
        tok, rank = line.split()
        out[base64.b64decode(tok)] = int(rank)
    return out


# Qwen2.5 added tokens (tokenizer_config.json added_tokens_decoder). <tool_call> and
# </tool_call> are single tokens; omitting them over-counts by 3 per occurrence, which
# was the systematic +9 / +5-per-round residual found by calibrate_captures.py.
SPECIALS = {"<|endoftext|>": 151643, "<|im_start|>": 151644, "<|im_end|>": 151645,
            "<|object_ref_start|>": 151646, "<|object_ref_end|>": 151647, "<|box_start|>": 151648,
            "<|box_end|>": 151649, "<|quad_start|>": 151650, "<|quad_end|>": 151651,
            "<|vision_start|>": 151652, "<|vision_end|>": 151653, "<|vision_pad|>": 151654,
            "<|image_pad|>": 151655, "<|video_pad|>": 151656, "<tool_call>": 151657,
            "</tool_call>": 151658, "<|fim_prefix|>": 151659, "<|fim_middle|>": 151660,
            "<|fim_suffix|>": 151661, "<|fim_pad|>": 151662, "<|repo_name|>": 151663,
            "<|file_sep|>": 151664}
ENC = tiktoken.Encoding("qwen", pat_str=PAT, mergeable_ranks=_ranks(os.path.join(HERE, "data", "qwen.tiktoken")),
                        special_tokens=SPECIALS)


def _tojson(x, ensure_ascii=False, indent=None, separators=None, sort_keys=False):
    return json.dumps(x, ensure_ascii=ensure_ascii, indent=indent, separators=separators, sort_keys=sort_keys)


def template(path):
    env = jinja2.Environment(trim_blocks=True, lstrip_blocks=True, extensions=["jinja2.ext.loopcontrols"])
    env.filters["tojson"] = _tojson
    return env.from_string(open(path).read())


TEMPLATE = template(os.path.join(HERE, "..", "..", "profiles", "models", "qwen2.5-7b-instruct-awq", "chat_template.jinja"))


def render(messages, tools, add_generation_prompt=True):
    msgs = []
    for m in messages:
        m = dict(m)
        if m.get("tool_calls"):
            tcs = []
            for tc in m["tool_calls"]:
                f = dict(tc["function"])
                if isinstance(f.get("arguments"), str):
                    try:
                        f["arguments"] = json.loads(f["arguments"])  # vLLM parses arguments for templates
                    except ValueError:
                        pass
                tcs.append({**tc, "function": f})
            m["tool_calls"] = tcs
        if m.get("content") is None:
            m["content"] = ""
        msgs.append(m)
    return TEMPLATE.render(messages=msgs, tools=tools or None, add_generation_prompt=add_generation_prompt)


def count(text):
    return len(ENC.encode(text, allowed_special="all"))


def prompt_tokens(messages, tools):
    return count(render(messages, tools))


def validate(ev_dir, manifest, arms=("direct", "baton_off", "baton_masi")):
    """Rebuild every recorded call's prompt and compare the per-task sum with
    vLLM's usage. Only trajectories whose recorded tool outputs were not
    truncated (<1000 chars) are comparable."""
    sys.path.insert(0, os.path.join(HERE, "..", "..", "benchmarks", "phase13_7"))
    m = json.load(open(manifest))
    tasks = {t["id"]: t for t in m["tasks"] if t.get("execution_block")}
    base_tools = m.get("tools")
    from runner import TOOLS, drop_root_ap_false  # noqa
    sysmsg = "You are a careful problem-solving agent. Use tools to inspect and change the workspace. Verification is external; do not merely claim success."
    rows = []
    for arm in arms:
        for line in open(os.path.join(ev_dir, "agent_%s.jsonl" % arm)):
            r = json.loads(line)
            if r["errors"] or any(len(e["output"]) >= 1000 for e in r["events"]):
                continue
            t = tasks[r["task_id"]]
            tools = t["tools"] or TOOLS
            if arm == "baton_masi":
                tools = drop_root_ap_false(tools)
            msgs = [{"role": "system", "content": sysmsg}, {"role": "user", "content": t["instruction"]}]
            total = 0
            turns = sorted({e["turn"] for e in r["events"]})
            for i in range(r["turns"]):
                total += prompt_tokens(msgs, tools)
                if i < len(turns):
                    evs = [e for e in r["events"] if e["turn"] == turns[i]]
                    msgs.append({"role": "assistant", "content": None, "tool_calls": [
                        {"id": "x", "type": "function", "function": {"name": e["tool"], "arguments": json.dumps(e["arguments"])}} for e in evs]})
                    for e in evs:
                        msgs.append({"role": "tool", "content": e["output"]})
            rows.append({"arm": arm, "task_id": r["task_id"], "recorded": r["usage"]["prompt_tokens"], "reconstructed": total})
    return rows


if __name__ == "__main__":
    rows = validate(sys.argv[1], sys.argv[2])
    exact = sum(1 for r in rows if r["recorded"] == r["reconstructed"])
    print("comparable trajectories", len(rows), "exact", exact)
    for r in rows:
        if r["recorded"] != r["reconstructed"]:
            print(r)
