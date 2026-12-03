# Phase 13.5 executive verdict

Branch `feature/phase13.5-inference-intelligence-completion` from Phase 13 head `283bcf7` (production candidate
`357b142`); Phase 13.5 head `7207142`.

Verdict: Phase 13.5 delivers concrete, switchable mechanisms in each requested area, verified locally, and preserves
Phase 13 performance. Inference-economics gains on fresh work are not demonstrated: that needs the live campaign in
report 20.

Delivered:
1. Backend-aware cache intelligence: evidence levels, restart epochs, bounded telemetry and expected_completion
   routing (simulation-qualified).
2. Inference-waste prevention: regeneration suppression (4 -> 2 physical calls on deterministic failures) and
   confirmed upstream cancellation.
3. Enterprise memory: memory admission with a bounded FIFO wait; peak RSS bounded without refusals in the mixed
   run, at a measured cost to 1 MiB requests.
4. Schema correctness: an explicit nullable dialect across validation and Gemini, and local pointer references in
   the validator (124 -> 0 false rejections). Two independent oracles agree on every checked instance.
5. Model intelligence: failure modes identified from recorded traces and experiments X1-X6 specified. No new
   profiles or default transformations without live evidence.

All measurements are local: one 2-vCPU, 8 GiB cloud workspace (go1.24.7) with client, gateway and mock upstream co-located on loopback. No GPU, no paid API, no live model inference.


### Cache and backend intelligence

1. **What backend cache information can Baton now actually observe?** Per-request cached prompt tokens reported by the backend; per-replica prefix-cache counters, KV utilisation and queue gauges from an optional bounded /metrics scrape (vLLM, SGLang names); engine restarts, as counters going backwards.
2. **Which information remains estimated?** Block residency itself. Placement-level reuse, backlog from local placements and confidence weights are estimates. Partial reuse after edited history is not estimated at all.
3. **How does the system detect stale cache knowledge?** Confidence decays to zero over the warm horizon (10 m); telemetry older than 3 scrape intervals is ignored; the evidence level falls back accordingly.
4. **How does it handle eviction and backend restarts?** A restart bumps the replica epoch (counter regression, or recovery after transport failure) and voids older evidence. Observed cached tokens below half the expected reuse mark a suspected eviction (confidence 0.25) until reuse is observed again.
5. **How does it balance reusable computation against queue pressure?** expected_completion compares backlog (local, or fresh telemetry including other gateways) plus warm-or-cold work per replica: O(replicas) arithmetic, no solver.
6. **What additional overhead and memory does it introduce?** Fixed-size fields per session entry, two parsed scrapes per replica, one scrape per replica per 2 s when enabled; no per-request network calls.
7. **What measurable benefits were established locally?** Simulation only: parity with Phase 11 cache_load in most scenarios; with external load on a shared fleet, p95 TTFT 2.29s -> 1.57s; correct invalidation on restart. No GPU measurement.
8. **What requires actual multi-replica GPU verification?** Observed cached-token behaviour under real eviction, the value of telemetry and of expected_completion, restart handling, and engine KV events (plan L1).

### Agent intelligence

9. **Which new model-specific weaknesses were discovered?** From recorded traces: over-escaped string content under strict-schema generation dominates failures and is followed by false success claims; mixed OpenAPI/JSON Schema nullable made Gemini generation disagree with validation.
10. **Which are gateway-controllable?** Schema representation (MASI), nullable dialect alignment, schema-reference handling, and the existing opt-in double-escape repair. Model task knowledge is not.
11. **What new mechanisms were implemented?** Explicit nullable dialect (validator and Gemini), local pointer-reference resolution, regeneration suppression, cache evidence levels, telemetry, expected_completion routing, memory admission.
12. **Which are experimental?** expected_completion, telemetry, memory admission and closed_objects (opt-in, simulation or local evidence only); all model-facing transformation candidates (X1-X6), not implemented as defaults.
13. **What evidence supports their applicability?** Oracle results (schema), deterministic tests (regeneration, cancellation), local mixed-workload runs (admission), simulation (routing), recorded Phase 12 traces (failure modes).
14. **Do they introduce additional model calls?** No. Regeneration suppression removes calls; nothing adds a call.
15. **How will we verify real improvement?** Plan L2 with sealed holdouts and controls, counting every attempted task.
16. **Do they preserve original execution constraints?** Yes: the original schema stays authoritative; relaxations are recorded; nullable semantics are explicit; nothing rewrites model content.

### Inference economics

17. **What are the largest confirmed inference-waste sources?** Failed trajectories: 84% of tokens with the original schema in the recorded traces; re-sent prefixes (up to 6137 of 11883 prompt tokens, reuse not recorded).
18. **What waste can Baton now prevent?** Regenerations that repeat an identical failure or an identical deterministic request; continued upstream work after client disconnect (connection torn down about 1 ms later).
19. **What additional context optimization is available?** None enabled. A client-declared discardable-observation mechanism that preserves the cached prefix is specified (report 09).
20. **Which mechanisms could reduce token expenditure?** MASI on matching model/runtime/schema (recorded 6,638 -> 821 tokens per success on the development partition), regeneration suppression, cache-preserving observation masking.
21. **Which improvements have been measured?** Physical calls 4 -> 2 under deterministic failures (local); cancellation propagation (local); schema correctness (oracles). Token savings were measured only in Phase 12's recorded development-partition runs.
22. **Which improvements remain hypotheses?** Every token, call and speed target on fresh or holdout tasks; routing gains on GPUs; Gemini acceptance of the remaining constructs.
23. **What is the smallest decisive live experiment?** Plan L2: one GPU, about 2 h, 48 sealed holdout tasks plus controls, five arms, counting all attempts.

### Enterprise performance

24. **How much memory does each large request actually require?** About 1MiB: 3.65 MB (3.5x), 8MiB: 27.40 MB (3.3x) allocated in-process; about 3-4x the bodies in flight as process RSS under load.
25. **Does the new admission policy improve useful throughput?** In the mixed run, 1373 successes and 0 refusals vs 1393 and 949 with the body budget, at similar peak RSS (1073 vs 1065 MiB). One run each.
26. **Does memory remain bounded under mixed workloads?** Yes with admission: peak 1073 MiB vs 1583 MiB unbounded.
27. **Are smaller requests protected against large-request starvation?** Requests up to 64 KiB are never charged or queued; chat p99 815 ms with admission vs 1311 ms unbounded. 1 MiB requests are charged and suffer FIFO head-of-line waits (report 12).
28. **Have Phase 13 latency improvements been preserved?** Yes: large-request gains vs pre-Phase-13 hold (report 01); gateway-added time C vs B is within run-to-run noise (report 18).
29. **Are there any new significant hot-path costs?** No. In-process handler, Phase 13.5 vs Phase 13: 1 KiB -4.0% (16 paired rounds; a first 8-round run read +5.8%), 100 KiB +0.4%, 1 MiB +4.2%, with identical allocations. These are within this machine's noise; added default-path work is one nil check and a dialect flag in a cache key.

### Schema intelligence

30. **Was the nullable dialect issue resolved?** Yes: an explicit dialect applied to both validation and Gemini translation, verified by two oracles.
31. **How many remaining rejected schemas can now be supported exactly?** None of the 128 refused under closed_objects. Exact handling of the two pointer-reference schemas was added, but both still need non-exact constructs.
32. **How many require authorized generation relaxation?** 177 beyond exact (closed_objects); all 1,000 would translate under relax-all, which is not configurable.
33. **How many remain unsupported?** 128 under closed_objects; 305 under the default.
34. **Were any false acceptances or false rejections discovered?** Yes: 124 false rejections from unresolved local pointer references (now 0). False acceptances: 0 before and after.
35. **Does the complete authoritative validation contract remain intact?** Yes. Validation still uses the client's original schema; the only change is resolving references it previously failed closed on. propertyNames remains unenforced and is reported.

### Overall

36. **What did you concretely improve beyond Phase 13?** Cache evidence and restart invalidation, bounded telemetry, expected_completion routing, memory admission with a bounded queue, nullable dialect alignment, validator pointer references, regeneration suppression, a confirmed-cancellation test, and an original-contract oracle.
37. **What mechanisms did you reject and why?** Confidence-scaled routing credit (lost caches in simulation); a separate argument-invariant feature (duplicated the existing double-escape policy); auxiliary LLM checking (adds inference); context compaction by default (needs authorisation and live evidence); passing anyOf to Gemini on documentation alone.
38. **What unnecessary code was eliminated?** Little was deleted; the confidence-discount routing path was replaced before release. Phase 13.5 mostly adds bounded mechanisms behind switches.
39. **Were any production dependencies added?** No (0 changed lines in go.mod/go.sum).
40. **Are we ready for independent live intelligence qualification?** Yes, given authorisation: plans L1-L4 have resources, task sets, metrics and decision rules.
41. **What still prevents Baton from demonstrating substantial inference economics?** No live runs on fresh or holdout tasks, a single model/runtime in the evidence, no multi-replica GPU data, and no connected tool accounts.
42. **What are the exact remaining prerequisites for the 12-hour championship?** The seven items in report 22.
