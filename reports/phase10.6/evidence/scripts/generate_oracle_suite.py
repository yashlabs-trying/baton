import json
from pathlib import Path

out = Path(r"C:\Users\yashs\baton-phase10-6\reports\phase10.6\evidence\oracle_suite.json")
cases = []
n = 0


def add(name, schema, instances):
    global n
    n += 1
    cases.append({"name": name, "schema": schema, "instances": instances})


for i in range(500):
    sibling = i % 4
    base = {
        "type": "object",
        "properties": {"o": {"$ref": "#/$defs/A"}},
        "additionalProperties": False,
        "$defs": {"A": {"type": "object", "properties": {"x": {"type": "string"}}}},
    }
    if sibling == 1:
        base["properties"]["o"]["required"] = ["y"]
        instances = [{"o": {"x": "a", "y": i}}, {"o": {"x": "a"}}]
    elif sibling == 2:
        base["properties"]["o"]["type"] = "object"
        instances = [{"o": {"x": "a"}}, {"o": i}]
    elif sibling == 3:
        base["properties"]["o"]["additionalProperties"] = False
        instances = [{"o": {"x": "a", "extra": i}}, {"o": {}}]
    else:
        instances = [{"o": {"x": str(i)}}, {"o": {"x": i}}]
    add("nested_ref_%03d" % i, base, instances)

for i in range(500):
    schema = {
        "$defs": {"A": {"type": "object", "properties": {"v": {"type": "string"}}, "additionalProperties": False}},
        "type": "object",
        "properties": {
            "one": {"$ref": "#/$defs/A"},
            "two": {"type": "object", "properties": {}, "$defs": {"A": {"type": "integer"}}},
        },
        "additionalProperties": False,
    }
    add("defs_collision_%03d" % i, schema, [{"one": {"v": str(i)}, "two": {}}, {"one": i, "two": {}}])

for i in range(500):
    kind = i % 5
    if kind == 0:
        schema = {"type": "object", "properties": {"a": {"type": "integer"}}, "required": ["a"], "additionalProperties": False}
        instances = [{"a": i}, {"a": "x"}, {}]
    elif kind == 1:
        schema = {"type": "array", "items": {"type": "string"}, "minItems": 1, "maxItems": 3}
        instances = [["x"] * (i % 3 + 1), []]
    elif kind == 2:
        schema = {"type": "object", "properties": {"a": {"type": "string", "minLength": 2, "maxLength": 4}}, "additionalProperties": False}
        instances = [{"a": "ab"}, {"a": "a"}, {"a": "abcde"}]
    elif kind == 3:
        schema = {"type": "object", "properties": {"a": {"enum": ["x", "y", i]}}, "additionalProperties": False}
        instances = [{"a": "x"}, {"a": i}, {"a": "z"}]
    else:
        schema = {"type": "object", "properties": {"a": {"anyOf": [{"type": "string"}, {"type": "integer"}]}}, "additionalProperties": False}
        instances = [{"a": "x"}, {"a": i}, {"a": True}]
    add("basic_%03d" % i, schema, instances)

for i in range(500):
    if i % 2 == 0:
        schema = {
            "$schema": "https://json-schema.org/draft/2020-12/schema",
            "type": "object",
            "properties": {"o": {"$ref": "#/$defs/A", "required": ["y"]}},
            "additionalProperties": False,
            "$defs": {"A": {"type": "object", "properties": {"x": {"type": "string"}}}},
        }
        instances = [{"o": {"x": "a", "y": i}}, {"o": {"x": "a"}}]
    else:
        schema = {
            "$schema": "http://json-schema.org/draft-07/schema#",
            "type": "object",
            "properties": {"o": {"$ref": "#/definitions/A", "type": "string"}},
            "additionalProperties": False,
            "definitions": {"A": {"type": "object", "properties": {"x": {"type": "string"}}}},
        }
        instances = [{"o": {"x": "a"}}, {"o": str(i)}]
    add("dialect_%03d" % i, schema, instances)

out.write_text(json.dumps({"cases": cases}, indent=1), encoding="utf-8")
print(json.dumps({"cases": len(cases), "instances": sum(len(c["instances"]) for c in cases), "path": str(out)}))
