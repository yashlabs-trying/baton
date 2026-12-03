# Phase 13.7 executive verdict

**Measured verdict.** The Phase 13.6 losses are explained:
- **Transparent Baton matches Direct.** It was byte-identical to Direct on every task without a transport error. Its whole deficit was the upstream keep-alive close race, which Baton surfaced as a 502 because no layer retried.
- **The race is fixed.** Real-stack reproduction: 335/2,000 → 0/2,000 failures, with exactly one upstream execution per request.
- **Always-on MASI was the wrong default.** On the fresh tasks it changed every prompt without the failure it fixes ever appearing.
- **Failure-conditioned recovery replaces it.** It matches or beats always-on MASI in every recorded partition, offline.

Other results:
- Unsafe duplicate retries are removed.
- `patternProperties` is now enforced.
- The full schema oracle passes: 191,054 instances in both dialects, 0 disagreements.
- Race tests pass.
- Size-aware admission raises 1 MiB throughput under mixed load by 70%.

**Limits.** No live GPU run was authorized, so no 13.7 fresh-task improvement is measured. **Not championship-ready.**

## Branch and commits (`feature/phase13.7-adaptive-inference-intelligence`)

| Commit | Change |
|---|---|
| `d2d42d4` | Import of the 13.6 candidate (baseline) |
| `fdf8784` | Transport fix |
| `4334c4d` | MASI recover |
| `24ce8c2` | Regeneration correction |
| `2fdc95e` | Size-aware admission |
| `1d845b2` | patternProperties |
| `abaa5af` | Microbenchmark |
| `7fe994b` | Live harness |
| (then) | Reports and evidence |

## Answers

1. **Cause of each EOF.** The upstream (uvicorn, 5 s keep-alive) closed a reused connection as the request was written; the WAN ssh tunnel delayed the close notification. Locations: c01 and r03 (Baton-MASI); c01, c09, d06 and t01 (Baton-off); q2_create_014, q2_create_013 and q2_create_025 (historical). The mechanism is CONFIRMED by reproduction. Per-event attribution is STRONG EVIDENCE: the error strings and timings match, but tunnel and server logs are missing (report 03).
2. **Baton or infrastructure?** The infrastructure initiated the closes: Direct had 2 of the same in 13.6, and in reproduction its rate equals Baton's. Baton's defect was that it never retried a safe-to-repeat case.
3. **Fresh failures attributable to transport.** 2 successes lost (c09 and t01, Baton-off), established by trajectory identity. The other 4 fresh EOF trajectories did not change outcomes.
4. **Hidden physical retries?** None in Baton or Direct, which both used `max_retries=0`. LiteLLM does retry internally: CONFIRMED in reproduction, PLAUSIBLE for 13.6.
5. **Why transparent mode underperformed Direct.** Only transport. It is identical on 23/23 tasks without EOF, and its transport-corrected score is 10/27.
6. **Why MASI did worse on fresh tasks.** It rewrites every request while the failure it fixes never occurred, so greedy trajectories diverged on fragile decisions. The net is −3, with p = 0.375 (report 07).
7. **Fresh tasks MASI helped.** c08.
8. **Fresh tasks MASI harmed.** c02, c09, c10 and t01.
9. **Unexplained differences.** The model's text at the moment each MASI trajectory stopped (no captures); the warm-latency gap (report 06).
10. **First causal divergence.**
    - Baton-off: transport (stage 4/6).
    - MASI: the transformed tools block (stages 3/7), leading to different generation (stage 9) at turn 1–3.
    - Shared failures: model generation, either stopping before the artifact or writing non-JSON (report 02).
11. **Transport corrections.**
    - Dispatch classification.
    - One bounded stale-connection replay.
    - No retries of dispatched-unknown requests.
    - A shared attempt budget.
    - Configurable idle timeout.
    - `X-Baton-Dispatch`.
    - A replay metric and an opt-in trace.
12. **New model-intelligence mechanisms discovered.**
    - Failure-conditioned MASI recovery, triggered by the double-escape signature.
    - Runtime-qualified regeneration suppression.
13. **Implemented.**
    - Both of the above.
    - Transport fix, size-aware admission, patternProperties.
    - The harness fix in the live runner.
14. **Experimental.** MASI recover mode, which is off by default.
15. **How applicability works.** Deterministic predicates: profile and runtime identity, original-contract validity, and the failure signature in the actual response (report 11).
16. **How it safely abstains.** If any gate fails, or recovery is not clean, the first response is returned unchanged; the request is never changed without the signature.
17. **How Baton prevents unnecessary inference.**
    - Never re-dispatches dispatched-unknown requests by default.
    - Replay happens only for attempts that never ran upstream.
    - Recovery regenerates once, and only on flagged turns.
    - Regeneration suppression applies on attested runtimes.
18. **Available context optimization.** None by default. Measured: tool schemas are about 39% of prompt tokens, unused tools about 18%, and observation masking would remove about 3%. A client-authorized contract is designed, not implemented.
19. **Cache information observed.** vLLM `/metrics` prefix query and hit deltas: 1,184 tokens hit on repeat in every arm.
20. **Cache information still estimated.** Placement-level evidence levels; per-request residency (KV events are not implemented).
21. **How backend-aware execution improves.** Dispatch-aware retries; per-backend idle timeout; recovery re-checks backend and runtime identity.
22. **How memory admission improves.** Bounded bypass with aging and a tenant cap: 1 MiB successes +70%, p50 −40%, RSS unchanged.
23. **Is authoritative validation complete within its declared scope?** Yes, with 0 disagreements over 191,054 instances in both dialects. The remaining unenforced keywords are declared and flagged.
24. **Failures eliminated.**
    - Transport EOF: 0/2,000 on the real stack, 0/1,000 in fixtures.
    - Unsafe duplicate dispatch: 0, against 600 before.
    - patternProperties false accepts: 0, against 2 before.
25. **Additional successful tasks measured.** None live. Offline: +2 on Baton-off (transport), and recover mode recovers MASI's −3 and adds +1 on historical tasks.
26. **Inference calls actually saved.** In fixture D, 600 duplicate executions were avoided; none are measured live.
27. **Token expenditure actually saved.** None measured live.
28. **Gateway CPU work eliminated.** None; this phase did not target CPU.
29. **Memory overhead change.** +353 B and +6 allocations per request; admission peak RSS unchanged within noise.
30. **Latency improvement.** 1 MiB p50 under mixed load: about 1.15 s → about 0.68 s. A replayed request costs +36 ms, against about 980 ms for LiteLLM's retry.
31. **New overhead.** Three `httptrace` hooks per attempt; one extra call per recovered turn; one extra attempt per stale close.
32. **Mechanisms with negative results.**
    - Always-on MASI on fresh tasks.
    - MASI on escape-literal tasks: 0 gain in every mode, so recovery wastes calls there.
    - Direct-path proximity: 10–30% of Direct on a zero-latency mock.
33. **Removed or rejected.**
    - The unconditional `deterministic_repeat` rule.
    - Generic retries of dispatched-unknown requests.
    - Gateway repair of file contents (rejected).
    - Silent tool pruning or masking (rejected without a contract).
34. **Improvements still hypotheses.** Recover-mode benefit, tool subsets, observation masking, KV residency, constrained decoding, and the size of the harness-fix effect.
35. **Does transparent mode now reliably preserve Direct behaviour?** On the recorded data it is identical, and the transport failures that broke this are fixed in reproduction. Live confirmation is pending (L1).
36. **Does intelligent mode show fresh-task improvement?** No. It is not measured. Offline, it restores Direct-level performance.
37. **Fewer tokens per verified success?** Not measured for 13.7. In 13.6, MASI used 11,761 tokens per success against Direct's 8,967.
38. **Fewer physical calls?** Not measured live.
39. **Does Baton outperform LiteLLM on matched real workloads?** Not demonstrated. In 13.6 they were equal on success; Baton is faster as a gateway, and its transport recovery is visible and accounted.
40. **Does Baton outperform unoptimized Direct on useful-work efficiency?** Only on the historical escape failure family (offline and 13.6). Not on general fresh tasks.
41. **Does the same transformed Direct control achieve equivalent benefits?** Yes. Phase 12's E (Direct transformed) and F (Baton) were identical: 15/16 and 12,320 tokens each.
42. **Has the full schema oracle passed?** Yes (report 18).
43. **Has complete race testing passed?** Yes: `go test -race ./...`, 15 packages, 0 races.
44. **Critical reliability defects unresolved?** None known in code. Live confirmation of the transport fix is still pending.
45. **Precise live validation still needed.** Report 25: the A–F sealed holdout with 2 repetitions, the warm-latency protocol, then Composio, multi-replica and high-concurrency runs.
46. **Ready for the 12-hour championship?** No.
