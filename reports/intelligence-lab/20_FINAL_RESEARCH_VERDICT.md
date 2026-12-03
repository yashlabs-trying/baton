# 20 — Final research verdict

**Verdict: STAGE A COMPLETE — NO LIVE INTELLIGENCE CLAIM.**

| Item | Result |
|---|---|
| Live inference | 0 calls, INR 0, GPU 0 h. Not authorized. |
| Foundation | Frozen. One reliability defect, duplicate inference through stale replay, was fixed (`9846f62`). |
| Delivered | 51-source manifest; forensics over 1,567 trajectories; 81 hypotheses (38 original); 12 exact offline experiments; a self-tested lab; 98 validated tasks with a sealed holdout; a priced resource request |
| Next decisive step | Tier 0: about 8 GPU hours on Qwen2.5-7B-AWQ, INR 0 hosted (report 13) |

## Answers to the 30 questions

1. **Why do models fail on our tasks?**
   - On Qwen2.5-7B, about half of the 956 historical failures come from content serialized inside JSON string arguments: doubled escapes in code (422) and Python-literal JSON (≥ 59). The suites probing escapes inflate this share.
   - The rest are wrong values (252), wrong code (139), premature stops (51 + 6) and transport faults (13). See reports 01 and 03.
2. **Which failures are genuinely gateway-controllable?**
   - Transport faults: fixed.
   - Double escapes: Level 1 recover mode.
   - Python-literal JSON: Level 2 normalization.
   - Large-catalog cost and overflow: Level 2 pruning.
   - Premature stops and dead-end tool errors are agent-side (Level 3).
   - Wrong values and wrong code are not controllable through representation.
3. **How much capability is inaccessible because of representation?**
   - Upper bound on 13.6 fresh tasks: 3 of 27 tasks per arm (+11 pp) were correct values lost to Python-literal serialization (OX07).
   - The escape share applies to code-writing suites; its live effect is unmeasured.
4. **Which new generation interventions improve performance?** None demonstrated. M14a, G6b and M14b are top candidates, untested live.
5. **Which tool-catalog interventions reduce actual expenditure?**
   - Exact offline: an oracle subset cuts episode prompt tokens by 40–99.5% for catalogs of 5–250 tools, and schema compaction by 16%.
   - Whether real pruning keeps quality is untested, so no actual saving is verified.
6. **Which context optimizations preserve quality?** Unknown, because quality is untested. Offline, observation masking *raises* uncached prefill on these tasks (O04), so it is not recommended for them.
7. **Which completion contracts improve real execution?** None measured. Upper bound: +4 tasks per arm. Break-even rescue rate: about 13%.
8. **Which recovery strategies justify their extra cost?** Unknown live. Offline, a one-shot completion continuation justifies itself if it rescues at least about 13% of triggers. Intrinsic self-correction is eliminated.
9. **Which interventions unexpectedly harm performance?**
   - Historical: MASI always-on (7/27 vs 10/27), which also produced wrong-shape literals in d04/d05.
   - Offline: masking increases uncached tokens; deferred discovery costs +144% at small catalogs.
10. **Which mechanisms generalize across task families?** Unknown. This needs Stages C and D.
11. **Which generalize across models?** Unknown. This needs Stage X. Hosted evidence so far is 24 trajectories.
12. **Which are runtime-specific?**
    - Exact token accounting is specific to Qwen2.5 and vLLM, as are the 32K feasibility limit and the prefix-block reuse numbers (vLLM block 16).
    - The double-escape behaviour has been observed only with Qwen2.5 plus the Hermes parser.
13. **Which require agent participation?** E1a, G6b, C4a/O08, T6a and O02 (Level 3).
14. **Which can operate transparently?** G7a (MASI recover), G3a, the replay fix and cancellation (Level 1). M14a, pruning and compaction change model-facing content, so they are Level 2 and need authorization.
15. **Which require additional inference?** E1a (≤ 1 call when triggered), T4b (1 call on restore), T6a/T6b (+1 call), E2a and E5b.
16. **Which save physical model calls?** The replay fix: it prevents one duplicate execution per ambiguous EOF, as reproduced. No intelligence intervention has been measured to save calls.
17. **Which improve first-pass correctness?** None measured.
18. **Which reduce total tokens per verified success?** None measured live. Offline candidates: pruning and compaction (cost side), plus M14a and E1a if their rescue rates are high enough.
19. **Which reduce end-to-end latency?** None measured. Pruning would cut prefill tokens; the latency effect is unmeasured.
20. **Which preserve original execution contracts?**
    - G7a: validation is unchanged.
    - G3a: the original schema is validated on return.
    - G4b: removes annotations only.
    - Pruning with restore: never removes a tool the model asks for.
    - M14a rewrites model output and needs authorization.
21. **Which mechanisms should never be promoted?**
    - MASI always-on;
    - observation masking for short-observation workloads under prefix caching;
    - mandatory extra-LLM compression;
    - stale replay by default;
    - any pruning that is not sticky and has no restore.
22. **Which results are screening-only?** None: Stage B was not run.
23. **Which results have been independently replicated?** None in live inference. The exact token model was replicated across 347 captured calls from 4 arms.
24. **Which are supported by sealed holdouts?** None. The holdout is sealed and unopened (`2a3d601c…`).
25. **What intelligence architecture is justified?** Only the reliability fix and measurement plumbing. The intelligence components in report 19 are conditional designs.
26. **What is the smallest production implementation needed?** For now, none beyond `9846f62`. If the top candidates pass: about 120 lines (M14a), about 250 lines (sticky pruning with a bounded LRU) and about 40 lines (compaction), all off by default.
27. **How much gateway overhead would it introduce?**
    - Prototype: 0.07 ms per call for M14a, and 1.3–5.3 ms for pruning at 80 tools, measured in Python including deep copies. Go should be lower; not measured.
    - Transparent Baton today adds about 26–33 µs per request on the transport path (13.7).
28. **Advantages over unoptimized Direct?** Demonstrated: duplicate-safe transport and exact attempt accounting. Intelligence advantages: none demonstrated yet.
29. **Advantages over LiteLLM?**
    - Demonstrated:
      - transport behaviour where an ambiguous dispatch is never silently retried (LiteLLM retries connection errors internally; 13.7);
      - X-Baton dispatch and usage-source headers;
      - exact per-attempt accounting.
    - Quality: parity on fresh tasks (10/27 each). No intelligence advantage demonstrated.
30. **What is the strongest competitive claim the evidence supports?**
    - Baton is a transparent gateway that matches Direct and LiteLLM on task outcomes and never duplicates inference on ambiguous connection failures.
    - Its lab can compute the token cost of any request-representation change exactly, without inference, and has a preregistered, budget-bounded campaign ready to test which changes improve verified success.
    - **It cannot yet claim that it makes models more capable or cheaper per verified success.**
