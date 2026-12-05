#!/usr/bin/env python3
"""Differential harness: pinned upstream vLLM Hermes parser vs Baton parser.

The upstream parser module is executed from the pinned vLLM checkout with
minimal framework stubs (no torch, no GPU). Both parsers receive identical raw
model bytes. Expected labels come from the corpus generator, not from either
parser.

Usage (from the repo root; --vllm defaults to $VLLM_ROOT or ~/vllm, a vLLM source checkout):
  python3 benchmarks/differential/run_differential.py \
    --vllm ~/vllm \
    --fixtures tests/fixtures/parser/generated.jsonl \
    --batonctl /tmp/batonctl \
    --out reports/phase0
"""
import argparse
import json
import os
import subprocess
import sys
import types

# --------------------------------------------------------------------------
# Minimal stubs for vLLM framework types used by the Hermes parser.
# --------------------------------------------------------------------------

def _install_stubs(vllm_root: str):
    new_path = os.path.join(vllm_root, "vllm", "entrypoints", "openai",
                            "tool_parsers", "hermes_tool_parser.py")
    if os.path.exists(new_path):
        from vllm.entrypoints.openai.tool_parsers.hermes_tool_parser import (
            Hermes2ProToolParser,
        )
        return Hermes2ProToolParser, new_path

    class Obj:
        def __init__(self, **kw):
            self.__dict__.update(kw)
        def model_dump(self, exclude_none=False):
            out = {}
            for k, v in self.__dict__.items():
                if exclude_none and v is None:
                    continue
                out[k] = v
            return out

    class DeltaFunctionCall(Obj):
        pass

    class DeltaToolCall(Obj):
        def __init__(self, index=None, type=None, id=None, function=None, **kw):
            super().__init__(index=index, type=type, id=id, function=function, **kw)

    class DeltaMessage(Obj):
        def __init__(self, content=None, tool_calls=None, reasoning=None, **kw):
            super().__init__(content=content, tool_calls=tool_calls, reasoning=reasoning, **kw)

    class ToolCall(Obj):
        pass

    class FunctionCall(Obj):
        pass

    class ExtractedToolCallInformation(Obj):
        pass

    class ToolParser:
        def __init__(self, tokenizer=None, tools=None):
            self.model_tokenizer = tokenizer
            self.tools = tools
            self.prev_tool_call_arr = []
            self.streamed_args_for_tool = []
            self.current_tool_id = -1
        def adjust_request(self, request):
            return request

    counter = {"n": 0}
    def make_tool_call_id():
        counter["n"] += 1
        return f"call_{counter['n']}"

    def init_logger(name):
        import logging
        return logging.getLogger(name)

    def is_complete_json(s):
        try:
            json.loads(s)
            return True
        except Exception:
            return False

    def partial_tag_overlap(text, tag):
        max_check = min(len(tag) - 1, len(text))
        for k in range(max_check, 0, -1):
            if text.endswith(tag[:k]):
                return k
        return 0

    def mod(name, **attrs):
        m = types.ModuleType(name)
        m.__path__ = []
        for k, v in attrs.items():
            setattr(m, k, v)
        sys.modules[name] = m
        return m

    mod("vllm")
    mod("vllm.entrypoints")
    mod("vllm.entrypoints.chat_utils", make_tool_call_id=make_tool_call_id)
    mod("vllm.renderers")
    mod("vllm.renderers.chat_utils", make_tool_call_id=make_tool_call_id)
    mod("vllm.entrypoints.generate")
    mod("vllm.entrypoints.generate.base")
    mod("vllm.entrypoints.generate.base.protocol",
        DeltaFunctionCall=DeltaFunctionCall, DeltaMessage=DeltaMessage,
        DeltaToolCall=DeltaToolCall, ExtractedToolCallInformation=ExtractedToolCallInformation,
        FunctionCall=FunctionCall, ToolCall=ToolCall)
    mod("vllm.entrypoints.openai")
    mod("vllm.entrypoints.openai.chat_completion")
    mod("vllm.entrypoints.openai.chat_completion.protocol", ChatCompletionRequest=object)
    mod("vllm.entrypoints.openai.responses")
    mod("vllm.entrypoints.openai.responses.protocol", ResponsesRequest=object)
    mod("vllm.logger", init_logger=init_logger)
    mod("vllm.tokenizers", TokenizerLike=object)
    mod("vllm.tool_parsers")
    mod("vllm.tool_parsers.abstract_tool_parser", Tool=object, ToolParser=ToolParser)
    mod("vllm.tool_parsers.utils", is_complete_json=is_complete_json,
        partial_tag_overlap=partial_tag_overlap)
    mod("vllm.utils")
    mod("vllm.utils.mistral", is_mistral_tokenizer=lambda _t: False)

    path = os.path.join(vllm_root, "vllm", "tool_parsers", "hermes_tool_parser.py")
    import importlib.util
    spec = importlib.util.spec_from_file_location("upstream_hermes_tool_parser", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module.Hermes2ProToolParser, path


def run_upstream(parser_cls, raw: str, chunk: int):
    parser = parser_cls(tokenizer=object(), tools=None)
    calls = {}
    content = ""
    prev = ""
    step = chunk if chunk and chunk > 0 else max(1, len(raw))
    for i in range(0, len(raw), step):
        delta = raw[i:i + step]
        cur = prev + delta
        try:
            msg = parser.extract_tool_calls_streaming(prev, cur, delta, [], [], [], None)
        except Exception as exc:  # upstream swallows most, but be safe
            return content, [], f"exception:{type(exc).__name__}:{exc}"
        prev = cur
        if not msg:
            continue
        if getattr(msg, "content", None):
            content += msg.content
        for tc in getattr(msg, "tool_calls", None) or []:
            idx = tc.index if getattr(tc, "index", None) is not None else 0
            slot = calls.setdefault(idx, {"name": "", "args": ""})
            fn = getattr(tc, "function", None) or {}
            if isinstance(fn, dict):
                name = fn.get("name")
                args = fn.get("arguments")
            else:
                name = getattr(fn, "name", None)
                args = getattr(fn, "arguments", None)
            if name:
                slot["name"] = name
            if args:
                slot["args"] += args
    out = []
    for idx in sorted(calls):
        c = calls[idx]
        complete = False
        parsed = None
        try:
            parsed = json.loads(c["args"])
            complete = True
        except Exception:
            parsed = None
        out.append({"name": c["name"], "arguments": parsed, "args_raw": c["args"], "complete": complete})
    return content, out, None


def collect_baton(batonctl, fixtures, chunk, out_path):
    cmd = [batonctl, "parse", "-fixtures", fixtures, "-chunk", str(chunk), "-out", out_path]
    subprocess.run(cmd, check=True)
    result = {}
    with open(out_path, encoding="utf-8") as f:
        for line in f:
            if line.strip():
                rec = json.loads(line)
                result[rec["id"]] = rec
    return result


def normalize_calls(calls):
    out = []
    for c in calls:
        out.append({"name": c.get("name", ""), "arguments": c.get("arguments")})
    return out


def matches(expected_calls, actual_calls):
    if len(expected_calls) != len(actual_calls):
        return False
    for e, a in zip(expected_calls, actual_calls):
        if e["name"] != a["name"]:
            return False
        if e["args"] != a["arguments"]:
            return False
    return True


def evaluate(label_kind, expected, actual, complete, emitted_any, errored=False):
    """Return one of: correct, false_valid, missed, wrong_calls."""
    if label_kind == "valid":
        if not expected["calls"]:
            return "correct" if not actual else "wrong_calls"
        if complete and matches(expected["calls"], actual):
            return "correct"
        return "missed"
    # invalid label
    if complete:
        return "false_valid"
    return "correct"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--vllm", default=os.environ.get("VLLM_ROOT", os.path.expanduser("~/vllm")))
    ap.add_argument("--fixtures", default="tests/fixtures/parser/generated.jsonl")
    ap.add_argument("--batonctl", default="/tmp/batonctl")
    ap.add_argument("--out", default="reports/phase0")
    args = ap.parse_args()

    sys.path.insert(0, args.vllm)
    parser_cls, upstream_path = _install_stubs(args.vllm)

    fixtures = []
    with open(args.fixtures, encoding="utf-8") as f:
        for line in f:
            if line.strip():
                fixtures.append(json.loads(line))

    os.makedirs(args.out, exist_ok=True)
    report = {
        "fixtures": args.fixtures,
        "fixture_count": len(fixtures),
        "upstream_source": upstream_path,
        "chunks": {},
    }
    for chunk in (0, 1):
        tag = "whole" if chunk == 0 else "byte_by_byte"
        baton = collect_baton(args.batonctl, args.fixtures, chunk, os.path.join(args.out, f"baton_{tag}.jsonl"))
        stats = {
            "baton": {"correct": 0, "false_valid": 0, "missed": 0, "wrong_calls": 0},
            "upstream": {"correct": 0, "false_valid": 0, "missed": 0, "wrong_calls": 0},
            "upstream_errors": 0,
            "baton_errors": 0,
            "disagreements": [],
            "by_source": {},
        }
        for fx in fixtures:
            b = baton.get(fx["id"], {})
            b_calls = normalize_calls(b.get("calls", []))
            b_complete = bool(b.get("calls")) and all(c.get("complete") for c in b.get("calls", []))
            _, u_calls, u_err = run_upstream(parser_cls, fx["raw"], chunk)
            u_complete = bool(u_calls) and all(c["complete"] for c in u_calls)
            u_norm = normalize_calls(u_calls)
            bv = evaluate(fx["kind"], fx["expect"], b_calls, b_complete, bool(b_calls))
            uv = evaluate(fx["kind"], fx["expect"], u_norm, u_complete, bool(u_calls))
            stats["baton"][bv] += 1
            stats["upstream"][uv] += 1
            if u_err:
                stats["upstream_errors"] += 1
            if b.get("errors"):
                stats["baton_errors"] += 1
            src = fx.get("source", "?")
            bs = stats["by_source"].setdefault(src, {"total": 0, "baton_correct": 0, "upstream_correct": 0})
            bs["total"] += 1
            if bv == "correct":
                bs["baton_correct"] += 1
            if uv == "correct":
                bs["upstream_correct"] += 1
            if bv != uv and len(stats["disagreements"]) < 200:
                stats["disagreements"].append({
                    "id": fx["id"], "source": src, "kind": fx["kind"],
                    "baton": bv, "upstream": uv,
                    "baton_args": [c.get("arguments") for c in b_calls],
                    "upstream_args": [c.get("arguments") for c in u_calls],
                    "upstream_raw": [c.get("args_raw") for c in u_calls],
                })
        report["chunks"][tag] = stats

    with open(os.path.join(args.out, "DIFFERENTIAL_RESULTS.json"), "w", encoding="utf-8") as f:
        json.dump(report, f, ensure_ascii=False, indent=2)
    print(json.dumps({k: {"baton": v["baton"], "upstream": v["upstream"],
                          "upstream_errors": v["upstream_errors"],
                          "baton_errors": v["baton_errors"]}
                      for k, v in report["chunks"].items()}, indent=2))


if __name__ == "__main__":
    main()
