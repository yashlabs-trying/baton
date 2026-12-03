# Experimental fairness and resources

- Same runner, system prompt, original tool schemas, tool executor, workspace reset, temperature 0, seed 136, output budget and max turns for all primary arms.
- Order was Direct, LiteLLM, Baton-off, Baton-MASI. Native prefix cache was not cleared between arms; cache totals are reported rather than credited to Baton.
- Fresh execution block: **27/100** definitions (12 coding, 6 data, 3 tool-calling, 3 research, 3 long-context). The remaining 73 definitions, including 15 enterprise/Composio tasks, are frozen but not executed.
- Historical validation: the supplied 16-task Phase 10.7 manifest, identical to the earlier causal partition.
- Model: one runtime/revision, Qwen2.5-7B-Instruct-AWQ. Hosted: Gemini 3.1 Flash Lite and Ministral 3B; Qwen 3.5 9B timed out and was excluded.
- LiteLLM: **1.111.1**, one worker, local OpenAI-compatible proxy. The brief named 1.112.0; it was not available and no attempt is made to call this an exact version match.
- Resources: AICredits usage moved **7.084197 → 8.401381** (actual delta **INR 1.317184**); credits **INR 191.5986**; authorized cap INR 70. No paid Composio tool executed.
- GPU observed from about **04:38 to 05:33 UTC** (55 minutes); provider rental cost is not exposed. Memory returned to 1 MiB after services stopped; termination is not confirmed.
