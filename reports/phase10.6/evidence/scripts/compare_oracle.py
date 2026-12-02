import json
from pathlib import Path

from jsonschema import Draft7Validator, Draft202012Validator

import sys

cases = json.loads(Path(sys.argv[1]).read_text(encoding="utf-8"))["cases"]
baton = {x["name"]: x for x in json.loads(Path(sys.argv[2]).read_text(encoding="utf-8"))["cases"]}
mismatches = []
for case in cases:
    dialect = case["schema"].get("$schema", "")
    validator_cls = Draft7Validator if "draft-07" in dialect else Draft202012Validator
    validator = validator_cls(case["schema"])
    expected = [not list(validator.iter_errors(instance)) for instance in case["instances"]]
    actual = [not (x.get("violations") or []) for x in baton[case["name"]]["instances"]]
    if expected != actual:
        mismatches.append({"name": case["name"], "oracle": expected, "baton": actual, "warnings": baton[case["name"]]["warnings"]})

print(json.dumps({
    "cases": len(cases),
    "instances": sum(len(c["instances"]) for c in cases),
    "mismatches": len(mismatches),
    "examples": mismatches[:5],
}, indent=2))
