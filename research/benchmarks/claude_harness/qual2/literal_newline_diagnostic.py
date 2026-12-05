#!/usr/bin/env python3
"""Classify literal backslash-n in tool arguments without mutating them.

Run: python3 literal_newline_diagnostic.py > reports/phase66/fixtures/literal_newline_results.json
"""
import json
import re
import sys

CASES = [
    {"id": "correct_multiline", "arguments": '{"content":"def f():\\n    return 1"}', "expect": "none"},
    {"id": "double_escaped_model_defect", "arguments": '{"content":"def f():\\\\n    return 1"}', "expect": "literal_backslash_n"},
    {"id": "intentional_raw_string", "arguments": '{"content":"r\\"\\\\n\\""}', "expect": "literal_backslash_n"},
    {"id": "regex_escape", "arguments": '{"pattern":"\\\\d+\\\\n"}', "expect": "literal_backslash_n"},
    {"id": "windows_path", "arguments": '{"path":"C:\\\\\\\\tmp\\\\\\\\file.py"}', "expect": "none"},
    {"id": "unicode", "arguments": '{"content":"hÃ©llo ðŸŒ ä½ å¥½"}', "expect": "none"},
    {"id": "json_string_literal", "arguments": '{"content":"{\\"a\\":1}"}', "expect": "none"},
    {"id": "no_backslash_n", "arguments": '{"content":"plain text"}', "expect": "none"},
]


def classify(args):
    try:
        obj = json.loads(args)
    except json.JSONDecodeError:
        return "invalid_json"

    def has_literal(v):
        if isinstance(v, str):
            return "\\n" in v
        if isinstance(v, dict):
            return any(has_literal(x) for x in v.values())
        if isinstance(v, list):
            return any(has_literal(x) for x in v)
        return False

    return "literal_backslash_n" if has_literal(obj) else "none"


def main():
    try:
        sys.stdout.reconfigure(encoding="utf-8", errors="replace")
    except Exception:
        pass
    out = []
    for c in CASES:
        got = classify(c["arguments"])
        out.append({"id": c["id"], "expect": c["expect"], "got": got,
                    "pass": got == c["expect"], "arguments": c["arguments"]})
    text = json.dumps(out, indent=1, ensure_ascii=False)
    if len(sys.argv) > 1:
        open(sys.argv[1], "w", encoding="utf-8").write(text + "\n")
    else:
        print(text)


if __name__ == "__main__":
    main()



