# Phase 1.5 — Real-Agent Validation

## 1. What was actually run

Phase 1 ran **OpenCode 1.19.0** through Baton on CPU (Qwen2.5-0.5B, llama.cpp raw path,
16k context). It issued 3 streaming requests; Baton validated 1 `write` tool call;
OpenCode created `src/hello.py` (`print("hello")`), which was executed and verified. The
first attempt at 4k context failed before generation because OpenCode's prompt was 8,242
tokens; that is a context-limit limitation, not a protocol failure.

That is **one trivial task**, not a real-agent benchmark.

## 2. The 50-task harness is not OpenCode

`benchmarks/agent/gpu_agent_eval.py` is a custom OpenAI-compatible agent loop with two
tools and file sandboxes. Its 50-task results are **not** OpenCode compatibility results.
They measure the model + protocol + gateway, with an independent verifier.

## 3. Required OpenCode suite (blocked)

A compact suite should cover:

1. Repository inspection.
2. Single-file modification.
3. Multi-file change with import/update.
4. Bug fix verified by running tests.
5. Test execution and reporting.
6. A multi-turn tool interaction with a failed first attempt.

Each task needs an independent verifier and a frozen manifest. Run at least 5 tasks
against A/F/E with the same model and compare task success, tool-call validity, turns,
and GPU seconds. OpenCode's own agent policy and prompts must be identical across
conditions.

## 4. Verdict

**CONDITIONAL GO for basic OpenCode compatibility** (one live verified task), **BLOCKED
for real-agent generalization** (no multi-task OpenCode suite). Do not extrapolate the
custom harness's 50-task results to OpenCode or other agents.
