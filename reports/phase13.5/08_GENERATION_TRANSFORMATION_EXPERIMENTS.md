# Generation transformation experiments (prepared, not run)

Each experiment: hypothesis, arms, measures, decision rule. Arms always include direct original, direct transformed,
Baton off, Baton on, and LiteLLM; tasks are split into historical, fresh and sealed holdout, plus escape and general
controls. Measures: first-call correctness, structural validity, semantic argument accuracy, tool-selection accuracy,
verified task success, model calls, tokens, wall time, false rejections.

| id | hypothesis | decision rule |
|---|---|---|
| X1 | MASI gain on a sealed holdout of 48 text-writing tasks is at least +20 points over original | promote per model+runtime only if the sealed holdout shows it |
| X2 | Restricting MASI to tools with free-text string arguments keeps X1's gain and changes no other tool | promote if non-inferior on text tools and no change elsewhere |
| X3 | Required-first property order reduces missing-required errors for Qwen, Llama and Mistral | adopt per model only with fewer errors and no accuracy loss |
| X4 | Gemini with `parametersJsonSchema` accepts the 128 schemas exact translation and closed_objects refuse | enable per model if all of a 100-schema sample are accepted |
| X5 | closed_objects relaxation keeps additional-property violations below 0.5% on 200 Composio tasks | default-on only then |
| X6 | Tool-result serialization per chat template (JSON vs text) changes later-turn accuracy | adopt per template if better on a sealed holdout |
