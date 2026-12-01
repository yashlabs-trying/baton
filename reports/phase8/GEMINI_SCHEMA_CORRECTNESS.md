# Gemini schema correctness

Round 2 defect: `internal/compat/proto_gemini.go:cleanSchema` deleted `additionalProperties` including schema-valued `anyOf`, silently weakening `ABLY_PUBLISH_PUSH_NOTIFICATION`.

Phase 8 chooses **policy C: explicit rejection** for unsupported Gemini JSON-Schema constructs: `oneOf`, `anyOf`, `allOf`, `not`, `$ref`, `$defs`, `definitions`, `additionalProperties`, `patternProperties`, `dependentSchemas`, `if/then/else`. Only non-semantic `$schema` is removed. Fast path avoids decoding when no keyword is present.

Corpus audit (first 1,000 Composio schemas): 618 accepted, **382 rejected** (261 additionalProperties, 120 anyOf, 1 $ref). No silent loss remains. The rejection rate is a compatibility trade-off; an opt-in approximation with Baton enforcement of the original schema is the recommended next policy if Gemini coverage matters.
