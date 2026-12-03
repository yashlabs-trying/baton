#!/usr/bin/env python3
"""Independent oracle for Phase 13 Gemini schema translations.

Input: JSONL rows {"slug", "original", "translated", "changes"} written by
internal/compat TestP13GeminiCorpus. For each row this script:

  1. back-translates the Gemini-dialect schema to JSON Schema with its own,
     independent code (OpenAPI `nullable: true` -> type union with "null");
  2. generates instances with hypothesis-jsonschema from BOTH the original
     and the back-translated schema, plus structural mutations of those
     instances and a fixed set of generic values;
  3. validates every instance with python-jsonschema (a different
     implementation from Baton's validator) under Draft 7 and Draft 2020-12
     for the original, and Draft 2020-12 for the back-translation.

An exact translation must agree on every instance under every draft (the
translator only claims draft-independent equivalences unless the original
declares its $schema, in which case only that draft is used).

Output: oracle_validation_results.jsonl (one row per schema) and a summary.
No network access, no model calls.
"""
import copy
import importlib.metadata
import json
import random
import sys
import warnings

import jsonschema
from hypothesis import HealthCheck, given, settings
from hypothesis.errors import NonInteractiveExampleWarning
from hypothesis_jsonschema import from_schema

warnings.filterwarnings("ignore", category=NonInteractiveExampleWarning)

GENERIC = [None, {}, [], "", "x", 0, -1, 1, 1.5, True, False, {"a": None}, [None], {"": 1}]


def back_translate(node):
    """Gemini/OpenAPI-dialect -> JSON Schema. Only `nullable` differs."""
    if isinstance(node, list):
        return [back_translate(n) for n in node]
    if not isinstance(node, dict):
        return node
    out = {}
    for k, v in node.items():
        if k in ("properties", "$defs", "definitions", "patternProperties", "dependentSchemas"):
            out[k] = {pk: back_translate(pv) for pk, pv in v.items()} if isinstance(v, dict) else v
        elif k in ("items", "additionalProperties", "not", "if", "then", "else", "contains", "propertyNames"):
            out[k] = back_translate(v)
        elif k in ("anyOf", "oneOf", "allOf", "prefixItems"):
            out[k] = [back_translate(x) for x in v] if isinstance(v, list) else v
        elif k == "nullable":
            continue
        else:
            out[k] = v
    if node.get("nullable") is True:
        t = out.get("type")
        if isinstance(t, str):
            out["type"] = [t, "null"]
        elif isinstance(t, list):
            if "null" not in t:
                out["type"] = t + ["null"]
        else:
            out = {"anyOf": [out, {"type": "null"}]}
    return out


def collect(schema, n, seed):
    found = []
    try:
        @settings(max_examples=n, deadline=None, database=None, derandomize=True,
                  suppress_health_check=list(HealthCheck))
        @given(from_schema(schema))
        def gen(x):
            found.append(x)
        gen()
    except Exception as e:  # generation is best-effort; mutations still run
        return found, f"{type(e).__name__}: {str(e)[:160]}"
    return found, None


def mutate(inst, rng):
    out = []
    if isinstance(inst, dict):
        for k in list(inst.keys())[:6]:
            d = copy.deepcopy(inst); del d[k]; out.append(d)
            d = copy.deepcopy(inst); d[k] = None; out.append(d)
            d = copy.deepcopy(inst); d[k] = "mutated"; out.append(d)
            d = copy.deepcopy(inst); d[k] = 12345; out.append(d)
            if isinstance(inst[k], (dict, list)):
                for m in mutate(inst[k], rng)[:6]:
                    d = copy.deepcopy(inst); d[k] = m; out.append(d)
        d = copy.deepcopy(inst); d["__extra__"] = 1; out.append(d)
    elif isinstance(inst, list):
        out.append([])
        if inst:
            out.append(inst[:-1])
            out.append(inst + [None])
            for m in mutate(inst[0], rng)[:6]:
                out.append([m] + inst[1:])
    else:
        out.extend([None, "s", 0, 2.5, True, [inst], {"v": inst}])
    return out


BOUNDARY = ["", "a" * 10001, " ", "\u0000", 0, -1, 1, 2**53, -(2**53), 1e308, -1e308, 0.5, -0.5,
            10**6, 10001, 1001, 101, True, None, [], {}, ["x"] * 201]


def leaf_paths(x, path=()):
    """Yield every position in an instance (container positions included)."""
    yield path
    if isinstance(x, dict):
        for k, v in x.items():
            yield from leaf_paths(v, path + (k,))
    elif isinstance(x, list):
        for i, v in enumerate(x[:4]):
            yield from leaf_paths(v, path + (i,))


def set_at(x, path, val):
    if not path:
        return val
    y = copy.deepcopy(x)
    cur = y
    for p in path[:-1]:
        cur = cur[p]
    cur[path[-1]] = val
    return y


def boundary_mutations(inst, limit):
    out = []
    for path in leaf_paths(inst):
        for b in BOUNDARY:
            out.append(set_at(inst, path, copy.deepcopy(b)))
            if len(out) >= limit:
                return out
    return out


def validators_for(original):
    declared = original.get("$schema", "") if isinstance(original, dict) else ""
    if "draft-07" in declared or "draft-06" in declared or "draft-04" in declared:
        return {"draft7": jsonschema.Draft7Validator}
    if "2020-12" in declared or "2019-09" in declared:
        return {"draft2020": jsonschema.Draft202012Validator}
    return {"draft7": jsonschema.Draft7Validator, "draft2020": jsonschema.Draft202012Validator}


def main(inp, outp, per_schema=40):
    rows, summary = [], {"schemas": 0, "agree": 0, "disagree": 0, "instances": 0, "generation_warnings": 0,
                         "exact_schemas": 0, "relaxed_schemas": 0, "relaxed_widened_schemas": 0,
                         "originals_mixing_openapi_nullable": 0}
    for line in open(inp):
        rec = json.loads(line)
        orig_raw, trans = rec["original"], rec["translated"]
        # Interpret BOTH sides in the Gemini (OpenAPI) dialect: some originals
        # already carry OpenAPI `nullable`, which JSON Schema ignores. Mixing
        # dialects is reported separately and is not a translation error.
        dialect_mixed = '"nullable"' in json.dumps(orig_raw)
        # Phase 13.5 rows carry the authoritative nullable dialect. Under
        # json_schema the original's "nullable" is an annotation (raw JSON
        # Schema semantics); under openapi (and for untagged Phase 13 rows)
        # it admits null.
        dialect = rec.get("dialect")
        orig = orig_raw if dialect == "json_schema" else back_translate(orig_raw)
        back = back_translate(trans)
        rng = random.Random(rec["slug"])
        insts, warn1 = collect(orig_raw, per_schema // 2, 3)
        more0, _ = collect(orig, per_schema, 1)
        insts += more0
        more, warn2 = collect(back, per_schema // 2, 2)
        insts += more
        base = list(insts)
        for i in base[:12]:
            insts += mutate(i, rng)
        for i in base[:6]:
            insts += boundary_mutations(i, 400)
        insts += GENERIC
        vals = {name: cls(orig) for name, cls in validators_for(orig_raw).items()}
        vback = jsonschema.Draft202012Validator(back)
        mode = rec.get("mode", "exact")
        mism = []
        n_valid = 0
        widened = 0
        for x in insts:
            b = vback.is_valid(x)
            n_valid += b
            for name, v in vals.items():
                o = v.is_valid(x)
                if mode == "exact" and o != b:
                    mism.append({"draft": name, "instance": x, "original_valid": o, "translated_valid": b})
                    break
                if mode == "relaxed":
                    if o and not b:  # a relaxation must never reject a valid call
                        mism.append({"draft": name, "instance": x, "original_valid": o, "translated_valid": b})
                        break
                    widened += (b and not o)
            if len(mism) >= 5:
                break
        ok = not mism
        summary["schemas"] += 1
        summary["agree" if ok else "disagree"] += 1
        summary["instances"] += len(insts)
        summary["generation_warnings"] += bool(warn1 or warn2)
        summary[mode + "_schemas"] += 1
        summary["originals_mixing_openapi_nullable"] += dialect_mixed
        if mode == "relaxed" and widened:
            summary["relaxed_widened_schemas"] += 1
        rows.append({"slug": rec["slug"], "mode": mode, "dialect": dialect, "policy": rec.get("policy"), "agree": ok, "widened_instances": widened,
                     "original_mixes_openapi_nullable": dialect_mixed, "instances": len(insts), "valid_instances": n_valid,
                     "drafts": sorted(vals), "change_kinds": sorted({c["kind"] for c in rec["changes"]}),
                     "mismatches": mism[:5], "generation_warning": warn1 or warn2,
                     "oracle": "python-jsonschema " + importlib.metadata.version("jsonschema") + " + hypothesis-jsonschema " + importlib.metadata.version("hypothesis-jsonschema")})
    with open(outp, "w") as f:
        for r in rows:
            f.write(json.dumps(r, default=str) + "\n")
    print(json.dumps(summary, indent=1))
    return 0 if summary["disagree"] == 0 else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1], sys.argv[2], int(sys.argv[3]) if len(sys.argv) > 3 else 40))
