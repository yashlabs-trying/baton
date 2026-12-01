# Final qualification verdict

**Phase 8.5: PASS WITH CONDITIONS. Phase 9: INCONCLUSIVE / GPU-BLOCKED.**
Spend ?0.0105; total ?5.67; no GPU; no paid Composio.

40 answers:
1-2. Responses outbound works live for text/stream/tool on AICredits; no direct-provider claim.
3. Gemini strict policy prevents silent weakening; 38.2% coverage loss.
4. Allowlist design works only after qual4 fix; frozen Phase8 did not wire it.
5. OpenAI SDK retried 502 three times at max_retries=2.
6-7. Q2 discrepancy not reproduced; no GPU. Earliest known divergence: assistant argument escaping; source unresolved.
8-11. Q2 upstream/prompt/token-ID identity not established; null vs missing prompt identical; generation runtime settings not captured.
12-16. History representation is the strongest candidate; model-specific; escaping source unresolved; parser contribution not testable from Q2.
17-18. No single mechanism reproduced; no residual Baton claim.
19-20. Phase8 did not improve agent outcomes; recovery still no natural benefit.
21. Structured error metadata exists but SDK still retries; 4xx needed.
22-25. Failed tasks dominate tokens; gateway can prevent invalid calls/retry amplification; not reasoning.
26-29. Agent parity; gateway efficiency preserved; GPU unmeasured.
30-34. Schema reduction not tested; context not tested; strongest mechanisms are protocol correctness/retry safety, not intelligence.
35. Phase10: fix allowlist wiring and error status, finalize Gemini policy, validate Responses, then GPU.
36. Avoid native MCP/tool runtime and speculative context machinery.
37. Complexity increase small; two defects are wiring/status, not architecture.
38. Confirmed: Responses basic live, Gemini strict, allowlist wiring defect, SDK retry, Q2 correlation.
39. Unresolved: Q2 cause, history generalization, context, GPU, Composio execution.
40. **Not ready for Phase 10 engineering as a frozen candidate**; ready after P0 wiring/error fixes, or proceed with them explicitly in Phase10.

Artifacts: `reports/phase9/`, `evidence/`.
