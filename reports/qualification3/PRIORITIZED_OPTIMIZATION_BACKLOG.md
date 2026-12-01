# Prioritized optimization and qualification backlog

No production code should change during a qualification run. Items below are
post-freeze work.

## P0 ? required before any championship claim

1. **Run Q3 GPU on the fresh 160-task manifest.**
   Primary arms: direct native, LiteLLM 1.111.1, unified Baton native, direct raw,
   unified Baton raw. Secondary: encoded history and allowlisted double-escape
   repair. Capture exact upstream request/response bytes.
   Exit: paired success CI, tokens/calls, errors, CPU/RSS, no unexplained gap.

2. **Resolve the Q2 escaping mechanism.**
   Replay the 24-task set on real vLLM with byte capture for all five arms.
   Test whether the difference is model nondeterminism, request state, or a
   LiteLLM path not reproduced by the 1.111.1 proxy probe.
   Exit: a causal statement or an explicit "unresolved" with evidence.

3. **Fix Q2 raw reliability defects.**
   Undeclared-tool rejection and incomplete raw envelopes. Add targeted
   regressions on `q2_fix_052/060/063` and `q2_context_154`.
   Exit: 0 raw gateway errors on the replay corpus.

4. **Approved LIVE ProviderBench.**
   Credentials + confirmed cheap models; hard $5; 100 paired cases.
   Exit: actual cost, correctness, latency and usage; missing keys = NOT TESTED.

## P1 ? efficiency and robustness

5. Reproduce Linux builds from declared modules (vendor or restore x/sys v0.22).
   Exit: clean-network build hash matches bundle.
6. Session load test with budgets/SQLite at c=64..1000 and 20?60 sessions.
7. Test experimental repair/history arms only as frozen secondary arms; do not
   enable by default without paired evidence.
8. Add byte-level capture and request-equivalence hashes to the GPU runner for
   every arm and turn.

## P2 ? coverage

9. Live-verify a representative provider subset (OpenAI, Anthropic, Gemini,
   Bedrock, Cohere, Ollama) with cost ceiling.
10. Audit the 37 registered-only providers for URL/model accuracy.
11. Consider structured-output support for Anthropic/Bedrock (forced tool or
    documented rejection remains acceptable).
12. External security review / fuzz campaign extension.

## Do not do

- Do not adopt encoded-string or object history globally.
- Do not add a second transport, recovery controller or provider abstraction.
- Do not change protocol validation to improve success metrics.
- Do not claim live verification from a gateway proxy.
