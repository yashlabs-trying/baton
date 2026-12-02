# Final qualification verdict

**Phase 8.5: PASS WITH CONDITIONS. Phase 9: ESCAPING GAP REPRODUCED IN GPU PILOT.**
Spend INR 0.0105 this round; total hosted INR 5.67; GPU billed separately by provider; no paid Composio.

40 answers:
1-2. Responses outbound works live for text/stream/tool on AICredits; no direct-provider claim.
3. Gemini strict policy prevents silent weakening; 38.2% coverage loss.
4. Allowlist design works only after qual4 fix; frozen Phase8 did not wire it.
5. OpenAI SDK retried 502 three times at max_retries=2.
6-7. Q2 discrepancy reproduced on GPU: direct/Baton 1/16 vs LiteLLM 15/16.
8-11. Raw upstream capture shows the model emits different escaping for strict vs stripped tool schemas; null-vs-missing prompt is irrelevant.
12-16. LiteLLM strips `additionalProperties:false`; Qwen2.5-7B-AWQ then emits normal newlines. Strict direct/Baton emit literal `\n`. Confidence HIGH for this checkpoint/runtime.
17-18. No Baton runtime advantage; direct, c30 and Phase8 are outcome-identical.
19-20. Phase8 did not improve agent outcomes; recovery still has no natural benefit.
21. Structured error metadata exists but SDK still retries; 4xx needed.
22-25. Failed tasks dominate tokens; gateway can prevent invalid calls/retry amplification; not reasoning.
26-29. Agent parity; gateway efficiency preserved; GPU measured migration on 16 tasks.
30-34. Schema strictness changed model behavior; context and broader schema reduction remain untested; strongest confirmed mechanisms are protocol correctness/retry safety, not intelligence.
35. Phase10: fix allowlist wiring and error status, add a schema-sanitized direct arm, finalize Gemini policy, validate Responses breadth.
36. Avoid native MCP/tool runtime and speculative context machinery.
37. Complexity increase small; two defects are wiring/status, not architecture.
38. Confirmed: Responses basic live, Gemini strict, allowlist wiring defect, SDK retry, Q2 escaping direction and tool-schema cause.
39. Unresolved: full historical 36-task/vLLM 0.34 reproduction, direct sanitized-schema isolation, history generalization, context, Composio execution.
40. **Not ready for Phase 10 engineering as a frozen candidate**; ready after P0 wiring/error fixes, or proceed with them explicitly in Phase10.

Artifacts: `reports/phase9/`, `evidence/`, `evidence/gpu_causal/`.
