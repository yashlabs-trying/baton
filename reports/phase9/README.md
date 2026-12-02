# Phase 8.5 + Phase 9 causal qualification

31 reports `00`-`30`; evidence in `evidence/`. Frozen production `c30a255`; Phase 8 base `bc8728e`; qual4 includes one diagnostic wiring fix in `internal/gateway/gateway.go` identified as a Phase 8 defect.

Phase 8.5: Responses outbound basic live pass; Gemini strict rejection pass; extension allowlist frozen defect fixed in qual4; OpenAI SDK retries 502 three times. Spend INR 0.0105; no paid Composio tools.

Phase 9: live 16-task GPU pilot reproduced the Q2 escaping gap. Direct vLLM 1/16, LiteLLM 15/16, Baton c30 native 1/16, Baton Phase 8 native 1/16. Raw captures show LiteLLM strips `additionalProperties:false`; Qwen2.5-7B-AWQ then emits normal newlines, while strict-schema direct/Baton emit literal `\n`. Historical direction confirmed; full 36-task/vLLM 0.34 reproduction and direct sanitized-schema isolation remain open. See `evidence/gpu_causal/`.
