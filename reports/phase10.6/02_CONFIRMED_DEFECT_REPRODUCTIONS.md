# Confirmed defect reproductions

| Defect | Before | After |
|---|---|---|
| Nested `$ref` + sibling `required` (2020-12) | Oracle `[valid, invalid]`; Baton `[valid, valid]` | Both `[valid, invalid]` |
| Nested `$ref` + sibling `type` | Oracle invalid; Baton accepted object | Both reject object |
| Nested `$ref` + sibling additionalProperties | Oracle rejected both; Baton accepted both | Both reject both |
| `$defs` same name in nested scope | Decisions inverted | Root definition used; oracle agreement |
| Remote/`#/properties` reference | Unwarned, could activate MASI | Warning; MASI abstains |
| Native regeneration | 2 identical bodies, intended correction absent | 2 different bodies, second has `tool_choice:required` |
| SDK 502 | 3 physical requests | 1 with `X-Should-Retry:false` on openai-python 3.19.2 |

The P0 root causes were code-visible: `validate()` returned immediately after resolving a `$ref`; the compiler wrote every `$defs` entry into one bare-name map; and MASI only checked root shape/warnings. Evidence: `defect_reproductions.jsonl`, `schema_oracle_results.json`, `native_regen_results.json`, `sdk_retry_results.json`.
