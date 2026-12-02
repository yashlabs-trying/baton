# Executive questions (60)

Question wording is reconstructed from the specification's themes (sections 79-84); the verbatim list was not available when these reports were generated.


## Outcome

1. **Did Phase 13 meet its large-request target?** Yes: the target is met for every large size (1-32 MiB; smallest reduction 71.0% at 1MiB); 1MiB 71.0%, 4MiB 71.5%, 8MiB 76.2%, 16MiB 72.3%, 32MiB 76.9%. The 1 MiB margin is small and comes from a single sweep run.
2. **Did small requests regress?** No: interleaved A/B 1 KiB -4.2% (no store), -4.4% (store); limit was +5%.
3. **Is memory bounded?** Yes, by design: growth is bounded by bytes received, there is an optional global body budget, and the schema cache is bounded. See report 10 for measured RSS.
4. **Was anything live measured?** No. All results are local; live work is prepared (report 24).
5. **How many separate mechanism commits?** 15 commits after the baseline snapshot: each mechanism in its own commit, plus bug fixes, one style commit and test/tooling commits (report 01 lists them).
6. **Were dependencies changed?** No (0 changed lines in go.mod/go.sum).
7. **Was money spent?** No. No GPU rental, AICredits or Composio execution.
8. **Is the 12-hour championship done?** Not executed, as instructed.
9. **What is the single largest win?** The single strict pass plus skeleton decode (ablation step 69f1b0d), followed by IR unquoting and the sized body read.
10. **What is the biggest remaining cost at 1 MiB?** Materializing message content as Go strings for the IR (about 1.2 MB per 1 MiB request); deferred as OPP-11.

## Performance

11. **Gateway-added latency at 32 MiB, c=1?** 693 ms -> 160 ms.
12. **In-process 1 MiB handler time?** 20.952 -> 5.994 ms (median, ablation).
13. **Allocation per 1 MiB request?** 13.72 -> 3.65 MB.
14. **Throughput under concurrency?** Phase 13 had higher throughput in 19/19 cells of 100 KiB and above in the final sweep; errors 20 (previous) vs 0 (Phase 13). 2-vCPU numbers are CPU-bound and comparative.
15. **Strict scan speed?** Stage profile: 1MiB 36% faster, 8MiB 40% faster (report 5).
16. **Tool-schema compile cost per request?** 24 tools 194 us -> 11 us on a cache hit.
17. **Is the measurement noise characterised?** Yes: unchanged stages move up to about 18% run to run on this machine; small-request claims rely on interleaved A/B rounds.
18. **How does Baton compare with LiteLLM locally?** Phase 13 had lower p50 in 29/29 measured cells of the main sweep; see report 19 for ratios and RSS.
19. **Were sizes 1 KiB to 32 MiB covered?** Yes; cells above 512 MiB in flight were skipped and recorded as skipped.
20. **Was concurrency up to 1000 covered?** Yes, for sizes where size x 1000 fits the in-flight limit (up to 100 KiB).

## Correctness and safety

21. **Do accept/reject decisions match the former decoder?** Yes: differential fuzzing with random and structured inputs (at least 9,193,035 recorded executions).
22. **Any bug found?** One pre-existing: chunked strict scanning accepted a split UTF-8 sequence before a closing quote (fixed in 516a4b5). Phase 13's own defects caught before delivery: a body-growth schedule that re-allocated just past powers of two (f42ecd5); Gemini local pointer refs refused and inlining unbounded against exponential schemas (357b142); an oracle blind spot for dropped maxLength (fixed in the oracle; negative control re-run).
23. **Do stored prompt hashes change?** No; byte-identity fuzz.
24. **Can the decoder be tricked by case-folded keys?** No: any fold alias of a spliced path name forces the former full decode; tested, including a Unicode long-s spelling.
25. **Is the schema translation exact?** Yes for the default policy: 100 translated schemas agree with an independent oracle on every instance.
26. **Does the oracle catch errors?** Negative control: 11/12 corruptions caught (the miss was a no-op).
27. **Any silent schema weakening?** No: relaxation is opt-in, recorded, counted, and enforced post-generation.
28. **Are remote $refs fetched?** Never.
29. **Cross-tenant leakage via new caches?** No: the schema cache is partitioned by tenant.
30. **Race-clean?** Yes: full suite under -race passes (report 21).

## Intelligence pillars

31. **Model-specific tool intelligence: what is new?** The compiled-schema cache; no new model profiles; no extra inference.
32. **Cache intelligence: what is new?** No new code; observed-vs-estimated already exists. KV-event residency is prepared (needs ZMQ and GPUs).
33. **Backend awareness: what is new?** Memory admission (body budget) and early 413; identity binding verified by inspection.
34. **Waste: what is new?** Removed per-request schema recompilation and redundant body passes; no model-visible context changes.
35. **Schema compatibility: what is new?** Keyword-aware exact translator, opt-in closed_objects, oracle and corpus tooling.
36. **Why were only 13 of 317 recovered by default?** 267 rejected schemas use additionalProperties:false, which has no exact equivalent in the conservative dialect.
37. **How many does closed_objects recover?** 190 of 317.
38. **What blocks the rest?** Non-null anyOf/oneOf, map additionalProperties and type unions; native parametersJsonSchema is the prepared path.
39. **Is the routing result new?** No; the Phase 11 simulator was re-run on the candidate and is labeled simulated.
40. **Was a separate agent framework or LLM added?** No.

## Competitive and cost

41. **Where does LiteLLM do something Baton refuses?** It drops non-string enums for Gemini (silent weakening).
42. **Where is LiteLLM ahead?** It routes root-union schemas to Gemini's parametersJsonSchema today; Baton has this prepared but unverified.
43. **Memory vs LiteLLM?** Baton's peak RSS was lower in 27/29 compared cells (report 19).
44. **Do Bifrost/Envoy AI Gateway parse faster?** They use bytedance/sonic; Baton kept encoding/json and removed passes instead (ADR-13-01). No head-to-head was run.
45. **Cost of Phase 13 changes in production?** Small: up to about 2 MiB of schema bytes held per gateway (bounded), no new processes.
46. **Does Phase 13 reduce token spend?** Not directly; it changes no model-visible content.
47. **Does it reduce GPU work?** Not measured; no live backend.
48. **Is LiteLLM's comparison fair?** It is a local one-worker run of the default CLI on 2 vCPUs, as stated in report 19.
49. **Any new operational dependency?** None.
50. **What would raise the verdict most?** Live verification of H-13-01 and H-13-02 (schema coverage) and H-13-05 (real backend).

## Readiness and next steps

51. **Is the candidate safe to deploy?** Yes for the default configuration: behaviour matches the former decoder, and new options are off or bounded by default.
52. **Which defaults changed?** Schema cache on (bounded); exact Gemini translation on; body budget off; closed_objects off.
53. **How to roll back a mechanism?** Each mechanism is a separate commit; the schema cache also has a config switch.
54. **What should run next with budget?** H-13-01 (parametersJsonSchema acceptance), then H-13-02, then H-13-05.
55. **What needs an owner decision?** Authoritative dialect for OpenAPI nullable (H-13-03) and response flush ordering (H-13-06).
56. **What is deferred technically?** Lazy IR content, scanner key interning, overlapping read and scan, GOMEMLIMIT guidance.
57. **Is OpenCode integration packaged?** Yes: bundle and patches apply onto the baseline snapshot; see report 28.
58. **Are reports reproducible?** Yes: tools/phase13/build_reports.py regenerates every report from evidence files.
59. **Are measurements reproducible?** Yes: the harness, benchmarks, ablation script and oracle are in the repository.
60. **Biggest risk?** Results are from loopback on 2 vCPUs; production latency and network behaviour are unverified.
