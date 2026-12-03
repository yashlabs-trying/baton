#!/usr/bin/env python3
"""Targeted propertyNames witnesses (Phase 13.7).

The Phase 13.5 oracle never produced an instance whose verdict depended on
propertyNames (the keyword was unenforced in Baton then; Phase 13.6 fixed
it). For every corpus schema that uses propertyNames, this places keys that
satisfy and keys that violate the propertyNames subschema into objects at
every location where it applies, starting from instances the oracle already
labelled valid, plus minimal objects. Verdicts come from python-jsonschema
(Draft 2020-12, ECMA ASCII regex classes), never from Baton. The output has
the TestP135ContractOracle instance format.

usage: propnames_witnesses.py corpus.jsonl oracle_instances.jsonl[.gz] out.jsonl
"""
import copy
import gzip
import json
import os
import random
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, "..", "..", "phase13_5", "contract_oracle"))
sys.path.insert(0, os.path.join(HERE, "..", "..", "phase13", "schema_oracle"))
import oracle  # noqa: E402
import relabel  # noqa: E402
from hypothesis import strategies as st, HealthCheck, settings, given  # noqa: E402


def locations(schema, path=()):
    """Yield (instance path, propertyNames subschema, object schema) for
    object locations reachable through properties / items / root."""
    if not isinstance(schema, dict):
        return
    if "propertyNames" in schema:
        yield path, schema["propertyNames"], schema
    for k, sub in (schema.get("properties") or {}).items():
        yield from locations(sub, path + (k,))
    if isinstance(schema.get("items"), dict):
        yield from locations(schema["items"], path + (0,))
    for kw in ("anyOf", "oneOf", "allOf"):
        for sub in schema.get(kw) or []:
            yield from locations(sub, path)
    if isinstance(schema.get("additionalProperties"), dict):
        yield from locations(schema["additionalProperties"], path + ("*",))


def sample_regex(pattern, n=3):
    out = []

    @settings(max_examples=n * 4, suppress_health_check=list(HealthCheck), deadline=None, derandomize=True)
    @given(st.from_regex(pattern, fullmatch=True))
    def f(s):
        if len(out) < n and s not in out:
            out.append(s)
    try:
        f()
    except Exception:
        pass
    return out


def candidate_keys(pn):
    keys = ["", "a", "b", "Z", "x", "xy", "xyz", "xyzw", "only", "forbidden", "key_1", "k12", "k1", "k123", "m_1", "n_1", "s_1", "with space",
            "UPPER", "x" * 300, "dash-key", "dot.key", "1numeric", "é", "éé", "user@example.com", "Fixed", "ok"]
    if pn is False:
        return keys
    if not isinstance(pn, dict):
        return keys
    if "pattern" in pn:
        keys += sample_regex(pn["pattern"])
    for e in pn.get("enum") or []:
        if isinstance(e, str):
            keys.append(e)
    if isinstance(pn.get("const"), str):
        keys.append(pn["const"])
    for kw in ("maxLength", "minLength"):
        if isinstance(pn.get(kw), int):
            m = pn[kw]
            keys += ["k" * max(0, m - 1), "k" * m, "k" * (m + 1)]
    return keys


def value_for(obj_schema):
    ap = obj_schema.get("additionalProperties") if isinstance(obj_schema, dict) else None
    if isinstance(ap, dict):
        t = ap.get("type")
        return {"string": "v", "integer": 1, "number": 1.5, "boolean": True, "array": [], "object": {}}.get(t if isinstance(t, str) else "string", "v")
    return "v"


def get_at(x, path):
    for p in path:
        if p == "*":
            if not isinstance(x, dict) or not x:
                return None
            x = next(iter(x.values()))
        elif isinstance(p, int):
            if not isinstance(x, list) or not x:
                return None
            x = x[0]
        else:
            if not isinstance(x, dict) or p not in x:
                return None
            x = x[p]
    return x


def ensure_at(x, path):
    """Return the object at path, creating dicts/lists along the way."""
    for p in path:
        if p == "*":
            if not isinstance(x, dict):
                return None
            if not x:
                x["w"] = {}
            x = next(iter(x.values()))
        elif isinstance(p, int):
            if not isinstance(x, list):
                return None
            if not x:
                x.append({})
            x = x[0]
        else:
            if not isinstance(x, dict):
                return None
            if not isinstance(x.get(p), (dict, list)):
                x[p] = {}
            x = x[p]
    return x if isinstance(x, dict) else None


SYNTHETIC = {
    "SYN_PN_PATTERN": {"type": "object", "propertyNames": {"pattern": "^[a-z_]+$"}},
    "SYN_PN_PATTERN_DIGIT": {"type": "object", "propertyNames": {"pattern": "^k\\d{2}$"}},
    "SYN_PN_MAXLEN": {"type": "object", "propertyNames": {"maxLength": 3}},
    "SYN_PN_MINLEN": {"type": "object", "propertyNames": {"minLength": 2}},
    "SYN_PN_ENUM": {"type": "object", "propertyNames": {"enum": ["a", "b"]}},
    "SYN_PN_CONST": {"type": "object", "propertyNames": {"const": "only"}},
    "SYN_PN_FALSE": {"type": "object", "propertyNames": False},
    "SYN_PN_TRUE": {"type": "object", "propertyNames": True},
    "SYN_PN_TYPE_STRING": {"type": "object", "propertyNames": {"type": "string"}},
    "SYN_PN_FORMAT": {"type": "object", "propertyNames": {"format": "email"}},
    "SYN_PN_NOT": {"type": "object", "propertyNames": {"not": {"const": "forbidden"}}},
    "SYN_PN_ANYOF": {"type": "object", "propertyNames": {"anyOf": [{"pattern": "^x"}, {"maxLength": 1}]}},
    "SYN_PN_ALLOF": {"type": "object", "propertyNames": {"allOf": [{"pattern": "^x"}, {"maxLength": 3}]}},
    "SYN_PN_REF": {"type": "object", "$defs": {"k": {"pattern": "^[A-Z]+$"}}, "propertyNames": {"$ref": "#/$defs/k"}},
    "SYN_PN_NESTED": {"type": "object", "properties": {"m": {"type": "object", "propertyNames": {"pattern": "^m_"}}}},
    "SYN_PN_ITEMS": {"type": "object", "properties": {"l": {"type": "array", "items": {"type": "object", "propertyNames": {"maxLength": 2}}}}},
    "SYN_PN_WITH_PROPERTIES": {"type": "object", "properties": {"Fixed": {"type": "string"}}, "propertyNames": {"pattern": "^[a-z]"}},
    "SYN_PN_WITH_AP_FALSE": {"type": "object", "properties": {"ok": {}}, "additionalProperties": False, "propertyNames": {"maxLength": 2}},
    "SYN_PN_WITH_PATTERNPROPS": {"type": "object", "patternProperties": {"^n_": {"type": "integer"}}, "propertyNames": {"pattern": "^(n_|s_)"}},
    "SYN_PN_UNICODE_LEN": {"type": "object", "propertyNames": {"maxLength": 1}},
    "SYN_PN_MIN_MAX_PROPS": {"type": "object", "minProperties": 1, "maxProperties": 2, "propertyNames": {"minLength": 1}},
}


def main(corpus, insts, outp):
    schemas = {}
    for line in open(corpus):
        r = json.loads(line)
        if isinstance(r.get("input_parameters"), dict) and "propertyNames" in json.dumps(r["input_parameters"]):
            schemas[r["slug"]] = r["input_parameters"]
    if os.environ.get("PN_SYNTHETIC"):
        schemas = dict(SYNTHETIC)
        with open(outp + ".corpus.jsonl", "w") as f:
            for slug, sch in sorted(schemas.items()):
                f.write(json.dumps({"slug": slug, "input_parameters": sch}) + "\n")
    valid = {s: [] for s in schemas}
    op = gzip.open if insts.endswith(".gz") else open
    for line in op(insts, "rt"):
        r = json.loads(line)
        if r["slug"] in valid and r["json_schema"] and len(valid[r["slug"]]) < 6:
            valid[r["slug"]].append(r["instance"])
    rows, stats = [], {"schemas": len(schemas), "locations": 0, "instances": 0, "json_schema_valid": 0, "json_schema_invalid": 0}
    for slug, raw in sorted(schemas.items()):
        js = relabel.ECMA(raw)
        oa = relabel.ECMA(oracle.back_translate(raw))
        locs = list(locations(raw))
        stats["locations"] += len(locs)
        bases = valid[slug] or [{}]
        rng = random.Random(slug)
        seen = set()
        for path, pn, obj_schema in locs:
            keys = candidate_keys(pn)
            for base in bases[:3] + [{}]:
                for k in keys:
                    inst = copy.deepcopy(base)
                    target = ensure_at(inst, path) if path else (inst if isinstance(inst, dict) else None)
                    if target is None:
                        continue
                    target[k] = value_for(obj_schema)
                    blob = json.dumps(inst, sort_keys=True)
                    if blob in seen:
                        continue
                    seen.add(blob)
                    a, b = js.is_valid(inst), oa.is_valid(inst)
                    rows.append({"slug": slug, "instance": inst, "json_schema": a, "openapi": b, "regex": "ecma_ascii_classes",
                                 "witness": "propertyNames", "key": k[:40], "location": "/".join(map(str, path)) or "<root>"})
                    stats["instances"] += 1
                    stats["json_schema_valid" if a else "json_schema_invalid"] += 1
    with open(outp, "w") as f:
        for r in rows:
            f.write(json.dumps(r) + "\n")
    print(json.dumps(stats))


if __name__ == "__main__":
    main(*sys.argv[1:4])
