# Native constrained generation

## Result

| Condition | Tasks | Valid JSON | Semantic correct | Tokens |
|---|---:|---:|---:|---:|
| Ordinary JSON instruction | 8 | 8/8 | 6/8 | 1025 |
| vLLM `guided_json` | 8 | 8/8 | 6/8 | 1025 |

The request used the actual vLLM OpenAI endpoint with `extra_body={"guided_json": <config-object schema>}`; the server accepted it without error. Both conditions produced byte-equivalent answers, including the same two semantic errors (`name` included the word "Service"). This is a **NO MEASURABLE BENEFIT** screening result.

## Interpretation
- Structural validity was already saturated; the screen does not test whether guided decoding prevents malformed outputs on a model that would otherwise fail.
- All tasks were easy, one-turn JSON extraction; this is not evidence against constrained decoding in code/tool argument paths.
- No grammar-preparation overhead or TTFT difference was measured because this was a small direct request probe, not an agent episode.
- Native constrained generation remains a candidate for a targeted adversarial screen with schemas requiring nested arrays, typed fields and strict additional-properties control.
