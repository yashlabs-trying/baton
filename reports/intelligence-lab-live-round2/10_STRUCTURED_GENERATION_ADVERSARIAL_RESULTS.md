# Structured-generation adversarial results

Eight targeted cases: nested object, array of objects, escaped code, nullable, enum, similar field names, embedded JSON string, long array.

| Condition | Valid JSON | Semantic correct | Tokens |
|---|---:|---:|---:|
| Ordinary generation | 0/8 | 0/8 | 640 |
| vLLM `guided_json` | 7/8 | 7/8 | 551 |

- Ordinary outputs were mostly markdown-fenced JSON; raw JSON validity was 0/8. A counterfactual fence-strip gives 8/8 parseable and 6/8 semantically correct, but this requires an agent/output-envelope normalizer.
- Guided JSON produced 7/8 valid and semantic; one embedded-JSON case hit a transient API connection error. The guided condition is a strong structural-generation signal, not yet a replicated success-rate improvement.
- Two ordinary semantic failures were genuine value/shape errors (wrong key `userId`, embedded object instead of a string), not envelope-only.
- No grammar preparation/TTFT overhead was measured; this was a single-turn probe.
