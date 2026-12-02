# Final qualification verdict

**Live AICredits/Composio round 1: PASS WITH CONDITIONS.** Spend ?5.52 of ?70. No GPU, no paid Composio execution.

50 answers:
1. Baton communicated correctly with tested OpenAI Chat, Anthropic Messages and Responses client formats; upstream provider adapters were not all live-tested.
2. Baton genuinely translated Anthropic and Responses client requests to OpenAI upstream; native provider Anthropic/Gemini upstream adapters not live-tested.
3. AICredits direct and LiteLLM are proxy-mediated; no claim of direct OpenAI/Anthropic/Gemini provider verification.
4. Premium Sonnet text/tool/multi-turn/structured passed 12/12.
5. Cheap Gemini/Haiku/DeepSeek/Luna chat/tool/structured/stream/parallel passed, except LiteLLM Luna 400.
6. Mistral tool use unsupported at AICredits; Baton's unknown-field/strict differences.
7. 3,000 tool schemas inspected; 2,782 unique.
8. 1,000 schemas preserved across six engines with 0 missing/required/property losses.
9. One Gemini union construct lost; protocol restriction.
10. Gemini union loss is unavoidable protocol limitation; no Baton-origin loss observed.
11. No Baton schema loss in the tested 1,000.
12. Parallel tool calls preserved (Gemini/Luna all arms; Haiku direct/LiteLLM, Baton correctly rejected invalid args).
13. Multi-turn tool history accepted; no corruption.
14. Baton has no native MCP support.
15. MCP-enabled agents not executed; NOT TESTED.
16. Composio owns tool catalog/auth/session; Baton owns inference only.
17. Baton agent success parity (18/20), no measured improvement.
18. Baton did not outperform LiteLLM in this 20-task suite.
19. LiteLLM outperforms on unknown-field tolerance and GPT-6 Luna parameter handling; broader catalog/auth.
20. Causes: permissive request handling, provider auth/catalog breadth, its own validation rule.
21. 1,865.9 tokens/success (Baton) vs 1,859.5 direct / 1,827.2 LiteLLM.
22. 3.39 model calls/success (Baton/direct) vs 3.33 LiteLLM.
23. 2.3 tool calls/success (46/20).
24. ~?0.026 per success (estimated/reported).
25. Failed tasks and model output errors dominate; no gateway-corruption class.
26. Baton can prevent invalid tool calls and schema violations; not model reasoning.
27. Tool discovery via Composio meta tools worked without LLM calls; paid large-catalog discovery not compared.
28. Discovery added API calls but no inference calls; cost/call not fully measured.
29. Schema overhead p50 449 B, p95 3.4 KB, max 127 KB.
30. Schema reduction correctness not tested; no reduction applied.
31. Baton preserves local gateway advantage; live end-to-end differences dominated by provider.
32. Most expensive Baton path: cross-protocol or provider with large schema/body; local 4 MiB ~0.6 ms prepare vs 60 ms full re-encode.
33. Repeated work: provider cost field dropped, per-request tool compile, prompt hashing; no new copies beyond fast path.
34. No measured recovery value; no natural event.
35. Repair remains candidate for simplification if no GPU benefit.
36. Unresolved: Composable external tool execution, MCP, GPU, Q2 escaping.
37. No live security defect observed; unknown-field strictness and AICredits auth mismatch are adoption issues.
38. Observability: request IDs, usage, errors present; per-stage capture not implemented live.
39. Migration to Baton OpenAI Chat is simple; strict unknown fields and model display require work.
40. Unverified: 37 providers, upstream Anthropic/Gemini/Bedrock adapters via AICredits, live MCP, GPU.
41. Enterprise missing: MCP/tool execution, broader live provider verification, usage cost exposure, unknown-field policy.
42. Top agent improvements: unknown-field compatibility; Q2 escaping/history; invalid-argument handling.
43. Top computational: avoid full decode; expose cost; schema caching.
44. Top reliability: raw errors; retry policy clarity; MCP/tool boundary.
45. Simplify: recovery if inert; avoid MCP runtime; drop unused provider aliases? Not justified.
46. Native MCP not worth implementing now; optional adapter only if customers require it.
47. Actual spend ?5.52 INR; wallet 200 -> 194.48.
48. Inconclusive: Q2 advantage, GPU agent results, context, long sessions, live external tools.
49. Next: unknown-field policy, direct provider verification, GPU Q3, Composio connected-account workflow, MCP decision.
50. Industry pilot: **CONDITIONAL** for inference-only OpenAI-compatible use; **not ready** for full agent/MCP platform.

Machine-readable: `evidence/final_verdict.json`, `competitive_scorecard.json`, `industry_readiness.json`.
