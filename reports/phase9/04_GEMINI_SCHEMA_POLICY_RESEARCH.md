# Gemini schema policy research

Strict policy: rejects `oneOf`, `anyOf`, `allOf`, `not`, `$ref`, `$defs`, `definitions`, `additionalProperties`, pattern/dependent/conditional keywords; preserves simple schemas and removes `$schema` only. Audit: 618/1,000 accepted, 382 rejected (261 additionalProperties, 120 anyOf, 1 $ref).

This prevents silent weakening but costs 38.2% coverage. Equivalent translation for arbitrary unions/`additionalProperties` is not established. Future policy C (opt-in approximation + Baton validation against original schema) is the only plausible coverage recovery, but it may weaken model guidance and must be live-evaluated. Do not implement now.
