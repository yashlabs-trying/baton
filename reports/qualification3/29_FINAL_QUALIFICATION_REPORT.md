# Final qualification report

## 40 required answers

1. **How does unified Baton work?** It admits and strictly parses an agent request, resolves a provider/model, selectively transforms or cross-translates it, sends it through one shared transport, validates tool calls transactionally, commits only validated calls, then accounts usage and sessions (02/03).
2. **Strongest measured advantages?** Selective byte-preserving transformation (0.6 ms vs 60 ms at 4 MiB), one small Go transport/process (34?61 MB vs ~600 MB), strict typed rejection, and no Python runtime (07/08).
3. **Most resource-consuming components?** Ingress JSON parsing at large sizes; full decode/re-encode when the fast path is ineligible; SQLite turns when sessions are enabled (08).
4. **How much faster at gateway processing?** Locally 0.81 ms vs 20.2 ms at 1 KiB; 52?64 ms vs 15?30 ms at 4 MiB for full gateway vs minimal reference. The stable claim is a large advantage over the LiteLLM proxy, not a fixed multiplier (07).
5. **CPU/memory advantage?** 0.5?0.75 CPU ms/request and 34?61 MB RSS vs ~14.7?20 ms and ~600 MB for LiteLLM (07/08).
6. **Providers genuinely implemented?** 114 definitions over six shared engines; 105 canonical unique; 9 aliases/deployments (04).
7. **Locally contract-verified?** All 114 definitions passed at least one local case; 77 have equivalent LiteLLM captures; 798 cases, 0 failures (04).
8. **Live-verified?** **0.** No paid call, no credentials (05).
9. **Unsupported capabilities?** Anthropic/Bedrock structured output, device-code OAuth/IAM, bespoke protocols, embeddings/images/audio/files/batches (06).
10. **Which transformations change correctness?** Same-protocol splices preserve semantics; cross-protocol role/tool mapping is verified locally. The outstanding correctness difference is Q2 native escaping, not a Baton transform (11/14).
11. **Does Baton improve real agent task success?** Q2 native was exactly direct-native (52/52); raw improved over native in that design, but fresh Q3 evidence is absent (09/10).
12. **Does Baton beat LiteLLM in agent success?** Q2: no, 52 vs 82. Q3: NOT TESTED.
13. **Why did LiteLLM perform better in Q2?** Not established. 24 tasks differ by assistant-argument escaping; LiteLLM 23/24 vs Baton 0/24, but 1.111.1 does not normalize escapes and null/missing content renders identically (11/14).
14. **Was the advantage reproduced?** No. Only the transcript correlation is frozen; the mechanism is unresolved (11).
15. **Earliest causal divergence?** For 26/36 discordant tasks, assistant arguments escaping class; for 10, model generation/verifier with unknown cause. No upstream Q2 capture exists (14).
16. **Raw advantage attributable to what?** History serialization is a strong contributor (+17.5 pp/80); a +16.25 pp residual over encoded direct raw remains but prompt parity was not proven. Transport causation is unresolved (12/13).
17. **Reduce tokens per success?** Q2 Baton raw 2,965 vs native 4,213 and direct raw 3,584, but total tokens rose because it solved more tasks. No Q3 claim (16).
18. **Reduce model calls per success?** Definitions conflict: frozen Q2 H5 failed on calls (+12% vs direct raw); turns/success in our analysis were 5.85 vs 7.71. The target is not met; treat as uncertain (16).
19. **Reduce time per success?** NOT TESTED Q3; Q2 wall time exists but is not a clean paired speed metric (09).
20. **Reduce inference cost?** NOT TESTED; no live/GPU billing or tokenizer-priced run (05/16).
21. **Most expensive failure class?** Failed tasks consume 43?67% of tokens; dominant verifier class is execution/import failure, then invalid JSON (15/17).
22. **Which failures can Baton safely prevent?** Invalid tool calls/envelopes and protocol corruption; not arbitrary model reasoning or wrong code (15/18).
23. **Does precision recovery create useful work?** No measured natural-task benefit: 0 fixes, 0 regressions in Q2; safety controls remain useful (18).
24. **Is recovery unnecessary complexity?** It is justified only as an opt-in safeguard. Without GPU evidence of natural benefit, its maintenance cost is not justified as an agent-success feature (18/27).
25. **Streaming integrity?** Locally strong across six protocol fixtures and adversarial tests; live/GPU streaming NOT TESTED (19).
26. **Real context pressure handled?** NOT TESTED. Prior context tasks used ~323 tokens, far below the real limit (20).
27. **Increasing concurrency?** Local mock: 6?8k RPS at c=64, clean; isolated. Overload degrades to typed 503 (07/21).
28. **Backend capacity exceeded?** Baton rejects with 503 at admission rather than unbounded queueing; 10k rps test showed 29,985?34,002 503s (07).
29. **Remaining security/trust defects?** None known in tested scope; no external audit, device/auth gaps, 37 uncaptured providers, build caveat (22).
30. **Architecture too complex?** Moderate; six protocols and capability data are essential. Remaining duplication is type-level; two experimental options add branches (23).
31. **Top three agent-level opportunities?** Resolve Q2 generation divergence with byte capture; test encoded history per profile; fix four raw gateway errors (26/27).
32. **Top three computational opportunities?** Avoid full re-encode when fast path is ineligible; cache compiled tool schemas; avoid per-turn prompt re-marshal (26).
33. **Top three reliability improvements?** Raw undeclared-tool/incomplete-envelope handling; retry-amplification matrix; session/soak load (27).
34. **Simplify or remove?** Inert repair if no natural benefit; duplicate OpenAI chunk types; unused historical options (23/27).
35. **Where LiteLLM remains superior?** Broader live catalog/auth flows and the observed but unexplained Q2 native success advantage (24).
36. **Where Baton is demonstrably superior?** Gateway latency/CPU/RSS, large-body selective transform, explicit capability rejection, typed errors, no Python runtime (24).
37. **What cannot be concluded?** Q3 agent success, live provider correctness, Q2 cause, real context behavior, 10% efficiency, long-session scalability (28).
38. **Next engineering phase should implement?** Q3 GPU + live qualification first; then raw reliability fixes, capture instrumentation, session/context tests, and only then evidence-backed optimizations (27).
39. **Next experiments?** Parser/upstream replay, null-vs-omitted with token IDs, history encoding, repeated identical generation, context ladder, session load, approved $5 live matrix (14/20/27).
40. **Ready for championship?** **No.** Local qualification passes; championship gates fail on live/GPU evidence, Q2 causality, raw reliability and efficiency (28).

## Verdict

**LOCAL QUALIFICATION: PASS. CHAMPIONSHIP: NOT READY.**
Stop at paid-API and GPU authorization. No paid call or GPU was executed.

Machine-readable: `evidence/final_verdict.json`, `SCORECARD.json`,
`QUALIFICATION3_MANIFEST.json`.
