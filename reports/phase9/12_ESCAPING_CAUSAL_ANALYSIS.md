# Escaping causal analysis

Historical Q2: 24 tasks double-escaped in Baton native and normal in LiteLLM; Baton 0/24, LiteLLM 23/24.

GPU pilot reproduced the direction: 16 tasks, temperature 0, seed 123, Qwen2.5-7B-Instruct-AWQ, vLLM 0.10.2.

| Arm | Success | Escaping failures |
|---|---:|---:|
| Direct vLLM | 1/16 | 15 |
| LiteLLM shim | 15/16 | 0 |
| Baton c30 native | 1/16 | 15 |
| Baton Phase 8 native | 1/16 | 15 |

Captured requests differ semantically only in tool schemas: direct/Baton preserve `additionalProperties:false`; LiteLLM strips it. Captured **raw upstream responses** differ at generation time: LiteLLM's request produces a real newline; direct/Baton produce a double-escaped newline. This is not LiteLLM post-processing.

Confidence: **HIGH for this model/runtime**. Mechanism: strict tool schema causes Qwen2.5-7B-Instruct-AWQ to emit literal `\n` in string arguments; the extra JSON parse leaves backslash-n in the file, causing `unexpected character after line continuation character`.

Not yet isolated: a direct-to-vLLM sanitized-schema arm, and the historical vLLM 0.34.0 stack. Do not add a global escaping replacement; that would mask a model/schema interaction.
