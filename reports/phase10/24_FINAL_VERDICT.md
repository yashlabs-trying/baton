# 24: Final verdict

## Implementation verdict: **PASS WITH CONDITIONS**

| Area | Assessment |
|---|---|
| Original-contract correctness | Original IR untouched; gate before transform; every delivered call validated against the original contract (unit, integration, stream, parallel, fuzz) |
| Profile matching | Exact, startup-checked, no family or version-range matching; `auto` rejected |
| Transformation safety | Root-only, byte splice with a re-decode self-check; abstains on 8 conditions; mutation-tested |
| Streaming | Phase 8 buffer-then-validate barrier reused; verified with MASI on |
| Concurrency | No shared mutable state; 40-request isolation test; race-clean |
| Security | No client control, no new network access, bounded labels, no content logged |
| Simplicity | +566 production lines, one package, zero dependencies |
| Performance | Disabled path unchanged (same allocations; latency within noise); applied path +40–45 µs in the sandbox |
| Maintainability | One registry entry, one transform, one predicate; developer guide written |

**Conditions:**

1. Re-run build, tests, race and benchmarks on the development machine. Here,
   yaml.v3 came from a go.sum-verified GitHub source and the SQLite driver was
   omitted.
2. The runtime identity is an operator assertion. Phase 9 did not record the
   weights revision or the served template digest.
3. The pre-existing native-regeneration defect must stay disabled while
   MASI is on (config enforces this).

## Intelligence verdict: **LOCALLY IMPLEMENTED: LIVE VERIFICATION PENDING**

Nothing about model behavior was measured in Phase 10. The Phase 9 effect is
reconciled against raw captures and holds up. Its cause is strongly
supported but not yet established by direct intervention.

## Competitive verdict

| Dimension | Status |
|---|---|
| Agent task success | Unknown for Phase 10. On Phase 9's 16 selected tasks, LiteLLM 15/16 vs Baton 1/16. MASI is designed to close that gap; not yet shown |
| Inference economics | Unknown; no live data |
| End-to-end speed | Unknown live; gateway overhead is negligible next to inference |
| Tool-call reliability | Baton enforces the original contract. The LiteLLM path we reviewed deletes `strict` keys recursively, including a parameter named `strict`, and its general stripping block is dead code. Whether LiteLLM validates arguments was not established here |
| Gateway performance | Qualification 3 measured LiteLLM proxy overhead at 25–57× Baton's (1 KiB–4 MiB); not re-measured in Phase 10 |
| Compatibility | Unchanged. The Gemini opportunity is sized (upper bound 219 of 316) but not implemented |
| Production readiness | Experimental profile, off by default |

**No superiority claim over LiteLLM.** If arm F (direct + the same edit)
matches arm E, the model benefit belongs to the representation, not to Baton.
Baton's distinct value would then be getting that benefit without changing
the contract, plus its existing gateway performance.

## Answers to the 30 questions

1. **Was the Phase 9 explanation reconciled?** Yes, against raw captures
   (report 01). One correction: LiteLLM's transform is broader, but it was a
   no-op beyond the root keys for these schemas.
2. **Does removing the key alone explain the effect?** It's the only
   model-visible difference on turn 1 (16/16), and decoding is deterministic.
   HIGH confidence, but not intervened on (no Condition B run).
3. **Prompt, decoding, or both?** Prompt representation on this runtime, from
   vLLM 0.10.2 source and the launch flags. No factorial was run.
4. **Other request differences?** Only top-level key order and JSON
   whitespace, neither of which reaches the model.
5. **What can the validator fully enforce?** Report 06 and
   `validator_capability_matrix.json`.
6. **Can the original contract stay immutable?** Yes. The IR is never
   written, and the original body buffer is never mutated (tested and fuzzed).
7. **Can generation guidance be separated from validation?** Yes, for this
   transform class (C), with the completeness gate.
8. **What identity does the first profile require?** Model profile
   `qwen2.5-7b-instruct-awq`, template `cd8e9439…`, vLLM 0.10.2, Hermes, OpenAI
   Chat. The weights revision is recorded only.
9. **When does it abstain?** On the 8 reasons in the developer guide, plus
   startup refusal for any mismatch.
10. **Can it run without weakening downstream validation?** Yes, tested
    streaming and non-streaming.
11. **Does streaming preserve the barrier?** Yes. Tool calls are buffered
    until the whole batch validates.
12. **Can parallel calls bypass validation?** No. One invalid call blocks
    the whole batch.
13. **Are literal escape sequences preserved?** Yes, in the request bytes and
    in model output (tests). The live counterpart is partition E.
14. **Are provider strict guarantees preserved?** MASI abstains on `strict`,
    `required`, named tools and `response_format`.
15. **Runtime overhead?** Disabled: none measurable. Applied: about 28 µs
    for the transform, about 40–45 µs per request end to end (sandbox).
16. **Does the disabled path regress?** No. Same allocations; latency
    +1.0% / −3.2%, within noise.
17. **Extra inference calls?** None, and config forbids regeneration and
    repair while MASI is on.
18. **Extra network services?** None.
19. **Code complexity added?** +566 production lines, one package (report 18).
20. **Components reused?** RawBody fast path, BuildToolSet, ValidateCalls,
    the stream call buffer, error contract, metrics and tracing.
21. **Did dependency count increase?** No.
22. **Can the same principle help Gemini?** Yes, for the safety pieces. The
    adaptation itself is a separate problem (report 13).
23. **How many rejected schemas could be supported?** 0 implemented. Upper
    bound 219 of 316 unique schemas with Paths B and C, plus 3 Path A
    candidates; all need provider confirmation.
24. **Which schema limitations remain?** Report 06 gaps; Gemini's 94 complex
    schemas; ECMA regexes.
25. **What's verified locally?** Everything in report 19.
26. **What needs GPU testing?** H1–H7, the runtime identity, and every
    behavior claim.
27. **What needs hosted API testing?** Gemini Path A, hosted cross-model
    runs, and whether the AICredits relay forwards `parametersJsonSchema`.
28. **What's needed before auto-enabling a profile?** Every gate in report 22.
    General non-inferiority needs about 262–873 paired tasks.
29. **Which future transformations deserve study?** Report 21 (runtime
    factorial first), then single-variable schema studies.
30. **Ready for targeted live qualification?** **Yes**, with stop rule 0
    (runtime identity) enforced first.
