# Executive verdict

**Phase 8.5: PASS WITH CONDITIONS. Phase 9 causal: REPRODUCED IN GPU PILOT.**

Phase 8.5 spend INR 0.0105; total hosted spend INR 5.67 (unknown separately billed GPU). No paid Composio tools.

Confirmed:
- Phase 8 Responses outbound works live on AICredits for text, streaming and a tool call.
- Gemini strict rejection prevents silent schema weakening; union case rejected before upstream.
- **Frozen Phase 8 allowlist is not wired on the OpenAI Chat path** (`gateway.go` still called strict decoder). A one-line qual4 build fixed it; allowed `foo` then passed Baton, denied `bar` still 400.
- OpenAI SDK retried a Baton model-tool-call 502 **3 times** with max_retries=2; metadata does not stop SDK retry amplification.
- Live GPU pilot reproduced the Q2 escaping gap: direct vLLM **1/16**, LiteLLM **15/16**, Baton c30 native **1/16**, Baton Phase 8 native **1/16**.
- Cause for this checkpoint/runtime: LiteLLM strips `additionalProperties:false` from tool schemas; Qwen2.5-7B-Instruct-AWQ then emits normal `\n`. Baton preserves strict schemas and the model emits literal `\\n`, which the harness writes as backslash-n. Raw upstream captures prove this is generation, not gateway post-processing.

Caveats: 16 of 36 Q2 tasks; vLLM 0.10.2, not historical 0.34.0; no direct sanitized-schema arm. Historical 24-task 0/24 vs 23/24 remains the stronger sample.

Verdict: fix the two Phase 8 defects before any industrial claim. The Q2 gap is real and schema-sensitive; do not add a global escaping replacement without a sanitized-schema ablation.
