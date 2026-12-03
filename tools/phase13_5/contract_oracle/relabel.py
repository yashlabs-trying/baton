#!/usr/bin/env python3
"""Re-score contract-oracle instances with ECMA-262/RE2 character classes.

JSON Schema specifies ECMA-262 regular expressions, where \\d and \\w are
ASCII-only; Python's re treats them as Unicode. This re-validates every
instance with a Draft 2020-12 validator whose "pattern" and
"patternProperties" use re.ASCII. Limitation: ECMA \\s also matches Unicode
spaces, which re.ASCII (like Go's RE2) does not.

usage: relabel.py corpus.jsonl instances.jsonl out.jsonl
"""
import json
import os
import re
import sys

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "phase13", "schema_oracle"))
import oracle  # noqa: E402
import jsonschema  # noqa: E402
from jsonschema import _keywords, validators  # noqa: E402


def pattern_ascii(validator, patrn, instance, schema):
    if validator.is_type(instance, "string") and not re.search(patrn, instance, re.ASCII):
        yield jsonschema.ValidationError(f"{instance!r} does not match {patrn!r}")


def pattern_properties_ascii(validator, patternProperties, instance, schema):
    if not validator.is_type(instance, "object"):
        return
    for pattern, subschema in patternProperties.items():
        for k, v in instance.items():
            if re.search(pattern, k, re.ASCII):
                yield from validator.descend(v, subschema, path=k, schema_path=pattern)


ECMA = validators.extend(jsonschema.Draft202012Validator, {"pattern": pattern_ascii, "patternProperties": pattern_properties_ascii})


def main(corpus, inp, outp):
    schemas = {json.loads(l)["slug"]: json.loads(l)["input_parameters"] for l in open(corpus)}
    vals = {}
    changed = 0
    with open(outp, "w") as out:
        for line in open(inp):
            r = json.loads(line)
            s = r["slug"]
            if s not in vals:
                raw = schemas[s]
                vals[s] = (ECMA(raw), ECMA(oracle.back_translate(raw)))
            js, oa = vals[s][0].is_valid(r["instance"]), vals[s][1].is_valid(r["instance"])
            changed += (js != r["json_schema"]) + (oa != r["openapi"])
            r["json_schema"], r["openapi"] = js, oa
            r["regex"] = "ecma_ascii_classes"
            out.write(json.dumps(r) + "\n")
    print(json.dumps({"relabelled_verdicts": changed}))


if __name__ == "__main__":
    main(*sys.argv[1:4])
