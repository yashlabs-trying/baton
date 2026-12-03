#!/usr/bin/env python3
"""Generate a deterministic, independently labeled Hermes tool-call corpus.

Labels come from the generator's construction (name + arguments objects), not
from the gateway parser. Invalid cases are constructed as invalid.
"""
import json
import os
import random

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
OUT = os.path.join(ROOT, "tests", "fixtures", "parser", "generated.jsonl")

SHAPES = [
    ("edit", {"path": "a.go", "line": 1}),
    ("edit", {"path": "src/main.go", "line": 42, "content": "package main\n"}),
    ("edit", {"path": "x", "old": "a", "new": "b"}),
    ("write", {"content": "<tool_call>{fake}</tool_call>"}),
    ("write", {"content": "quotes: \" ' ` and \\ backslash"}),
    ("write", {"content": "emoji ðŸ˜€ hÃ©llo \u4e16\u754c"}),
    ("write", {"content": "line1\nline2\r\nline3\ttabbed"}),
    ("search", {"query": "func main", "glob": "**/*.go"}),
    ("search", {"query": "x", "filters": {"lang": "go", "case": False}}),
    ("search", {"query": "x", "limits": {"max": 10, "offset": 0}}),
    ("noargs", {}),
    ("noargs", {"_": None}),
    ("math", {"a": -1.5, "b": 1e10, "c": 0.0001}),
    ("math", {"a": -0, "b": 1234567890123456789}),
    ("flags", {"a": True, "b": False, "c": None}),
    ("flags", {"arr": [], "obj": {}}),
    ("flags", {"arr": [1, 2, [3, 4], {"k": "v"}]}),
    ("deep", {"a": {"b": {"c": {"d": {"e": 1}}}}}),
    ("nested", {"items": [{"id": 1, "tags": ["a"]}, {"id": 2, "tags": []}]}),
    ("many", {f"k{i}": i for i in range(20)}),
    ("many", {f"k{i}": f"value-{i}" for i in range(8)}),
    ("long", {"content": "x" * 2048}),
    ("long", {"content": ("line %d\n" % 1) * 200}),
    ("tricky", {"arguments": {"name": "fake", "arguments": {"x": 1}}}),
    ("tricky", {"name": "fake", "arguments": "not-really"}),
    ("tricky", {"s": "before </tool_call> after"}),
    ("tricky", {"s": "<tool_call>"}),
    ("tricky", {"s": "\u0000nul? no"}),
    ("tricky", {"s": "escaped \\u0041 and \\n literal"}),
    ("unicode-keys", {"clÃ©": "vÃ l", "æ—¥æœ¬": "èªž"}),
    ("numbers", {"i": 0, "n": -0.0, "e": 1.5e-7, "big": 9007199254740993}),
    ("empty-string", {"s": ""}),
    ("empty-key", {"": ""}),
    ("slashes", {"p": "C:\\Users\\x", "url": "https://example.com/a?b=c#d"}),
    ("controls", {"s": "\b\f\r\t"}),
]

TEXT_VARIANTS = [
    ("", ""),
    ("I will do it. ", ""),
    ("", " done"),
    ("prefix\n", "\nsuffix"),
    ("ðŸ˜€ ", " Ã©"),
]

def compact(obj):
    return json.dumps(obj, ensure_ascii=False, separators=(",", ":"))

def spaced(obj):
    return json.dumps(obj, ensure_ascii=False)

def pretty(obj):
    return json.dumps(obj, ensure_ascii=False, indent=2)

def escaped(obj):
    return json.dumps(obj, ensure_ascii=True)

FORMATS = [compact, spaced, pretty, escaped]

def call_block(name, obj, fmt):
    return "<tool_call>" + fmt({"name": name, "arguments": obj}) + "</tool_call>"

def valid_fixture(fid, source, name, obj, fmt, prefix="", suffix="", blocks=None):
    if blocks is None:
        raw = prefix + call_block(name, obj, fmt) + suffix
    else:
        raw = prefix + blocks + suffix
    calls = [{"name": name, "args": obj}]
    return {
        "id": fid, "source": source, "kind": "valid", "raw": raw,
        "text": prefix + suffix,
        "expect": {"calls": calls, "complete": True},
    }

def invalid_fixture(fid, source, raw, why, text=None):
    return {
        "id": fid, "source": source, "kind": "invalid", "raw": raw,
        "why": why,
        "text": text,
        "expect": {"complete": False},
    }

def main():
    cases = []
    n = 0

    # 1. All shapes x formats x two text variants.
    for si, (name, obj) in enumerate(SHAPES):
        for fi, fmt in enumerate(FORMATS):
            for ti, (pre, suf) in enumerate(TEXT_VARIANTS):
                n += 1
                cases.append(valid_fixture(f"gen-{n:05d}", "shape-format", name, obj, fmt, pre, suf))

    # 1b. Syntactically complete envelope whose arguments are a JSON string
    # (double-encoded). Valid syntax; schema/semantic handling is separate.
    for si, (name, _) in enumerate(SHAPES[:16]):
        n += 1
        cases.append(valid_fixture(f"gen-{n:05d}", "string-args", name, "oops", compact))

    # 2. Multi-call batches (2-3 calls) with formats mixed.    for si, (name, obj) in enumerate(SHAPES):
        j = (si + 7) % len(SHAPES)
        name2, obj2 = SHAPES[j]
        k = (si + 13) % len(SHAPES)
        name3, obj3 = SHAPES[k]
        for count in (2, 3):
            n += 1
            blocks = call_block(name, obj, compact)
            calls = [{"name": name, "args": obj}]
            if count >= 2:
                blocks += " middle " + call_block(name2, obj2, spaced)
                calls.append({"name": name2, "args": obj2})
            if count >= 3:
                blocks += "\n" + call_block(name3, obj3, pretty)
                calls.append({"name": name3, "args": obj3})
            raw = "start " + blocks + " end"
            cases.append({
                "id": f"gen-{n:05d}", "source": "multi", "kind": "valid", "raw": raw,
                "text": "start  middle " + ("\n" if count == 3 else "") + " end",
                "expect": {"calls": calls, "complete": True},
            })

    # 3. Text-heavy cases and marker edge cases.
    extra_valid = [
        ("plain text with no calls", "just text"),
        ("end marker only", "a </tool_call> b"),
        ("angle brackets", "<<<>>>"),
        ("unicode text only", "héllo 😀 世界"),
    ]
    for why, raw in extra_valid:
        n += 1
        cases.append({"id": f"gen-{n:05d}", "source": "text", "kind": "valid", "raw": raw,
                      "text": raw, "expect": {"calls": [], "complete": True}})
    n += 1
    cases.append(invalid_fixture(f"gen-{n:05d}", "text", "a <tool_call> b", "bare-start-marker"))

    # 4. Truncations at deterministic positions. A cut that happens to leave a
    # complete JSON envelope (before the closing tag) is labeled valid by
    # parsing it with Python's json module, not by the gateway parser.
    for si, (name, obj) in enumerate(SHAPES[:20]):
        raw = call_block(name, obj, compact)
        body = raw[len("<tool_call>"):-len("</tool_call>")]
        for pct in (10, 25, 50, 75, 90):
            cut = max(1, int(len(body) * pct / 100))
            piece = body[:cut]
            if len(piece) >= len(body):
                piece = body[:-1]
            try:
                parsed = json.loads(piece)
                ok = isinstance(parsed, dict) and isinstance(parsed.get("name"), str) and "arguments" in parsed
            except Exception:
                ok = False
            n += 1
            if ok:
                cases.append(valid_fixture(f"gen-{n:05d}", "truncation-valid-json",
                                           parsed["name"], parsed["arguments"], compact,
                                           blocks="<tool_call>" + piece))
            else:
                cases.append(invalid_fixture(f"gen-{n:05d}", "truncation",
                                             "<tool_call>" + piece, f"cut@{pct}"))
    # 5. Structural invalids.
    for si, (name, obj) in enumerate(SHAPES[:24]):
        body = compact({"name": name, "arguments": obj})
        trailing = '{"name":' + json.dumps(name) + ',"arguments":' + compact(obj) + ',}'
        variants = [
            ("trailing-comma-envelope", trailing),
            ("single-quotes", body.replace('"name"', "'name'", 1)),
            ("missing-name", compact({"arguments": obj})),
            ("missing-arguments", compact({"name": name})),
            ("extra-envelope-key", body[:-1] + ',"extra":1}'),
            ("duplicate-name", '{"name":' + json.dumps(name) + ',"name":"other","arguments":' + compact(obj) + '}'),
            ("duplicate-arg", '{"name":' + json.dumps(name) + ',"arguments":{"x":1,"x":2}}'),
            ("unquoted-key", '{name:"' + name + '","arguments":' + compact(obj) + '}'),
            ("bad-number", '{"name":"' + name + '","arguments":{"n":01}}'),
            ("nan", '{"name":"' + name + '","arguments":{"n":NaN}}'),
            ("ctrl-char", '{"name":"' + name + '","arguments":{"s":"a\nb"}}'),
            ("unterminated-string", '{"name":"' + name + '","arguments":{"s":"abc}}'),
            ("array-root", "[" + body + "]"),
            ("empty-block", ""),
            ("nested-tag", "<tool_call><tool_call>" + body + "</tool_call>"),
        ]
        for why, envelope in variants:
            n += 1
            cases.append(invalid_fixture(f"gen-{n:05d}", "structure",
                                         "<tool_call>" + envelope + "</tool_call>", why))

    # 6. Missing closing tag with complete JSON is valid (unambiguous).
    for si, (name, obj) in enumerate(SHAPES[:12]):
        n += 1
        raw = "<tool_call>" + compact({"name": name, "arguments": obj})
        cases.append({
            "id": f"gen-{n:05d}", "source": "no-closing-tag", "kind": "valid", "raw": raw,
            "text": "", "closed_tag": False,
            "expect": {"calls": [{"name": name, "args": obj}], "complete": True},
        })

    # 7. Long and deep adversarial cases.
    deep = {}
    cur = deep
    for i in range(30):
        nxt = {}
        cur["k"] = nxt
        cur = nxt
    cur["v"] = 1
    n += 1
    cases.append(valid_fixture(f"gen-{n:05d}", "deep", "deep", deep, compact))
    many = {f"k{i}": [i, f"v{i}"] for i in range(200)}
    n += 1
    cases.append(valid_fixture(f"gen-{n:05d}", "many-keys", "many", many, compact))

    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", encoding="utf-8", newline="\n") as f:
        for c in cases:
            f.write(json.dumps(c, ensure_ascii=False) + "\n")
    print(f"wrote {len(cases)} fixtures to {OUT}")
    assert len(cases) >= 1000, len(cases)

if __name__ == "__main__":
    main()
