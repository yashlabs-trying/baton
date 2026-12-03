#!/usr/bin/env python3
"""Original-contract oracle, data side (Phase 13.5).

For every tool schema in the corpus, generate instances (hypothesis-jsonschema
from the schema under both nullable interpretations, structural and boundary
mutations, generic values) and record the verdict of python-jsonschema
(Draft 2020-12, Baton's default dialect when $schema is absent):

  dialect json_schema: the schema as written ("nullable" is an annotation)
  dialect openapi:     "nullable": true admits null (OpenAPI 3.0.3 semantics,
                       independent back-translation)

internal/schema TestP135ContractOracle then checks Baton's authoritative
validator against every verdict. No network access, no model calls.

usage: gen.py corpus.jsonl out.jsonl [per_schema]
"""
import json
import os
import random
import sys
import warnings

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "phase13", "schema_oracle"))
import oracle  # noqa: E402  (shared generators and back-translation)
import jsonschema  # noqa: E402

warnings.filterwarnings("ignore")


def main(inp, outp, per_schema=24):
    n_rows = 0
    with open(outp, "w") as out:
        for line in open(inp):
            rec = json.loads(line)
            raw = rec["input_parameters"]
            if not isinstance(raw, dict):
                continue
            openapi = oracle.back_translate(raw)
            rng = random.Random(rec["slug"])
            insts, _ = oracle.collect(raw, per_schema, 1)
            more, _ = oracle.collect(openapi, per_schema // 2, 2)
            insts += more
            base = list(insts)
            for i in base[:6]:
                insts += oracle.mutate(i, rng)
            for i in base[:3]:
                insts += oracle.boundary_mutations(i, 120)
            insts += oracle.GENERIC
            seen = set()
            v_js = jsonschema.Draft202012Validator(raw)
            v_oa = jsonschema.Draft202012Validator(openapi)
            for x in insts:
                key = json.dumps(x, sort_keys=True)
                if key in seen:
                    continue
                seen.add(key)
                out.write(json.dumps({"slug": rec["slug"], "instance": x,
                                      "json_schema": v_js.is_valid(x), "openapi": v_oa.is_valid(x)}) + "\n")
                n_rows += 1
    print(json.dumps({"rows": n_rows, "oracle": "python-jsonschema " + jsonschema.__version__ if hasattr(jsonschema, "__version__") else "python-jsonschema"}))


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2], int(sys.argv[3]) if len(sys.argv) > 3 else 24)
