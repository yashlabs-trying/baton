# Final verdict ? live round 2

**PASS WITH CONDITIONS.** Additional spend ?0.14 of ?15; no GPU; no paid Composio tools.

30 answers:
1. OpenAI Chat outbound live works.
2. Anthropic outbound works live through an auth bridge; native direct provider not tested.
3. Gemini outbound text/stream works live; native tool calls unverified.
4. Responses outbound is **MISSING**.
5. Gemini `additionalProperties` containing `anyOf` loses the union constraint.
6. Baton cannot yet claim full real Composio agent support: 0 connections.
7. Actual external tool executions: **0**.
8. MCP initialize/tools-list/search executed successfully in the independent harness.
9. Baton does not need native MCP now; keep MCP external.
10. Composio/MCP client/tool executor should remain external.
11. Dynamic tool discovery was not run under a model; token savings not established.
12. Task success preservation for discovery not tested.
13. Discovery adds API calls, not model calls in the tested meta path.
14. No Baton-specific discovery benefit attributed.
15. Invalid model tool calls should be rejected or repaired only with structured, safe recovery; never invent args.
16. Generic 502 is detectable but not ideal; recommendation: structured 4xx/typed error with details.
17. Structured errors can enable recovery; one Haiku corrective attempt still failed.
18. Harmless unknown SDK fields should be allowlisted/configured; dangerous/semantic fields stay rejected.
19. Migration from LiteLLM OpenAI Chat is simple; strict fields and model display need work.
20. GPT Luna advantage was fairly reproduced: LiteLLM rejects temp=0, direct/Baton accept; not a Baton model advantage.
21. LiteLLM is better at permissive compatibility/catalog; Baton at gateway cost/strict validation.
22. No measured agent-level efficiency improvement.
23. Adoption blockers: unknown fields, no Responses outbound, no real tool execution/MCP, native adapter auth gaps, cost field.
24. Top five: unknown-field policy; structured tool errors; Responses/outbound decision; Gemini schema policy; live provider auth/Composio connection.
25. Simplify: keep MCP/tools external; do not add runtime; consider dropping inert recovery.
26. Inconclusive: Q2 escaping, native Gemini tools, discovery efficiency, long context, GPU.
27. Total two-round spend: **?5.66**; Round 2 **?0.14**.
28. Limited industry pilot: **CONDITIONAL** for inference-only OpenAI/Anthropic/Gemini client use with strict inputs; not for full MCP/tool platform.
29. Phase 8: implement P0 backlog above; do not build native MCP yet.
30. GPU still required only for Q2 escaping/agent causal and context experiments; not for this round.

Artifacts: `reports/live-qualification-round2/`, `evidence/`.
