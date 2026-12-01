# Failure root cause matrix

| ID | Failure | Cause | Confidence |
|---|---|---|---|
| RC-R2-1 | Gemini union loss | `cleanSchema` drops additionalProperties schema | CONFIRMED |
| RC-R2-2 | Unknown field 400 | strict `DisallowUnknownFields` | CONFIRMED |
| RC-R2-3 | Haiku parallel 502 | model omitted required city; Baton schema reject | CONFIRMED |
| RC-R2-4 | LiteLLM Luna 400 | LiteLLM temperature/reasoning policy | CONFIRMED |
| RC-R2-5 | External GitHub blocked | 0 Composio connections | CONFIRMED |
| RC-R2-6 | Native Gemini tool call absent | model/provider behavior; direct same | PLAUSIBLE/UNRESOLVED |
| RC-R2-7 | Q2 escape advantage | no capture/GPU | UNRESOLVED |
