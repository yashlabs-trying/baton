# Reference resolution regression

Fixtures R01–R20 are recorded in `evidence/reference_resolution_results.jsonl`. Covered and passing locally: root and nested local refs, sibling required/type/additionalProperties, draft-07 sibling-ignore, nested-definition collision, remote-ref abstention, unresolved-ref fail-closed, and multiple-tool request isolation.

Not independently executed in this phase: refs under arrays/unions/chained schemas, recursive refs, pointer escapes, `$id` and failover. Those are marked NOT TESTED or UNSUPPORTED rather than inferred. The 2,000-case oracle suite covers nested refs, sibling constraints, draft-07/2020 dialect behavior, basic arrays, unions and collisions.

No definition name is global across schema resources. Each tool's compiled contract lives in the request's own `ToolSet`.
