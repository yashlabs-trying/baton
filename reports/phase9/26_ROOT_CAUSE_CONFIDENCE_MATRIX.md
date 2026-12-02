# Root cause confidence

| Issue | Cause | Confidence |
|---|---|---|
| Phase8 allowlist ignored | gateway.go strict decoder not allow variant | CONFIRMED |
| SDK retries 502 | SDK 5xx retry policy overrides body metadata | CONFIRMED |
| Gemini union loss | unsupported keyword strict reject; no silent loss | CONFIRMED |
| Q2 escaping gap | LiteLLM strips `additionalProperties:false`; Qwen2.5-7B-AWQ then emits normal newlines, while strict-schema direct/Baton emit literal `\n` | HIGH (16-task GPU pilot, raw upstream capture) |
| LiteLLM Luna 400 | LiteLLM temperature/reasoning rule | CONFIRMED |
| Invalid Haiku call | model omitted city; Baton correct rejection | CONFIRMED |
| Recovery inert | no natural defect | CONFIRMED on Q2 |

Residual uncertainty for Q2: no direct sanitized-schema arm, 16/36 tasks, and vLLM 0.10.2 rather than historical 0.34.0. The historical 24-task direction and the new raw captures agree.
