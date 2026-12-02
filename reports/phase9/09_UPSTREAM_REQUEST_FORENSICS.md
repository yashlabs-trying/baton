# Upstream request forensics

Q2 lacked raw upstream bytes. The GPU pilot now has them for four arms (`evidence/gpu_causal/`).

For `q2_create_001`, direct and both Baton arms send byte-identical semantic requests carrying `additionalProperties:false` per tool schema. LiteLLM sends the same prompt with those keywords stripped: 990 vs 1,010 request bytes and 308 vs 323 prompt tokens. Raw upstream responses differ accordingly: LiteLLM receives `def q2_create_001():\n    return 155`; direct/Baton receive `def q2_create_001():\\n    return 155`. After the harness JSON parse, the latter becomes literal backslash-n in the file.

The earlier null-vs-missing observation remains byte-identical at prompt level. It is not the cause of this gap. The observed cause is tool-schema strictness changing model generation.
