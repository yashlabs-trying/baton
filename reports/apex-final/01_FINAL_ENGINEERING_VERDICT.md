# 01 — Final engineering verdict

## Verdict: **NO-GO — local executable verification pending**

Every source-level P0 item in Apex II is fixed and tested. Every executable gate is
written as one script, `scripts/apex_final_verify.sh`, but could not run here. This
sandbox still cannot download `gopkg.in/yaml.v3`, and no user computer was attached,
so I can't call this engineering complete. No critical or high-risk defect is known.

**To reach ENGINEERING COMPLETE:** on a network-enabled Linux/WSL2 host with Docker,
check out `baton-apex-final-candidate` and run `SOAK=1 scripts/apex_final_verify.sh`.
If `summary.txt` says `overall=PASS` and the benchmarks show no unexplained
regression, tag the same commit `baton-apex-engineering-final`.

Ledger `APEX_FINAL_COMPLETION.json`: 73 gates. 31 PASS, 39 BLOCKED (every one of
them executable and covered by the script), 1 FAIL (Phase 14 ancestry), 1 EXCLUDED
(normalization), 1 DEFERRED (live qualification, by design). Gates that were
IMPLEMENTED_UNVERIFIED in Apex are now BLOCKED; Apex II doesn't allow that state.

## What changed in Apex II

| Area | Change | Evidence |
|---|---|---|
| **P0 strict enforcement** | Enforce refuses schemas with unenforced mandatory semantics before dispatch (422 `unenforceable_schema`, 0 upstream calls). After dispatch it accepts only `valid`. Observe reports `partially_verified` and `unavailable`. | 8 schemas × stream/non-stream; 5/5 mutations |
| Schema classification | `Schema.Unenforced`: standard keywords outside scope, unsupported or unresolved refs, nested `$id`/`$schema`, and missing, mismatched or ambiguous definitions. Annotations and vendor keys are excluded. | 20 witnesses, property fuzz 2.57M |
| Tool contracts | A repaired call is rejected if its schema has unenforced semantics. Unrepaired calls behave as before. | test + mutation |
| Runtime scoping | `generation.runtime` applies only to the primary backend. | test both ways |
| Gemini identity | Reserved-prefix confusion, parallel calls, result association, Unicode and length bounds tested. End to end, names are authorized against the original catalog. | 4 tests + mutation |
| Large catalogs | `max_tools` up to 8,192 only with `tool_catalog`. 500/1,000/5,000 tools reach the shortlist; n+1 is rejected with 0 inference calls. | test |
| Journal | Size cap (default 256 MiB), stops writing once, works under copy-truncate, tightens existing files to 0600, no replay. | 3 tests |
| Stream buffer | Enforce-mode buffering is bounded by `max_buffer_bytes`, typed error, nothing leaks. | test |

Confirmed defects this phase: 4. The P0 enforcement bypass; a missing or mismatched
definition reference silently dispatched a request that could never validate; repairs
were trusted against partial schemas; the runtime rule leaked to unrelated backends.
All 4 are fixed with regression tests.

## Scorecard (Apex RC1 → final candidate)

| Metric | RC1 | Final | Change |
|---|---|---|---|
| Production LOC | 27,156 | 27,344 | +0.7% |
| Production packages | 19 | 19 | 0 |
| Module dependencies | 1 | 1 | 0 |
| Config fields | 183 | 184 | +1 |
| Selector equivalence | 13,000/0 | 13,000/0 | — |
| Binary size, container size, RSS, CPU/request, latency, throughput, streaming, catalog overhead | UNKNOWN | UNKNOWN | measured by the script |
| Confirmed defects open | — | 0 | 4 found, 4 fixed |

## Executive answers (abbreviated)

1. Build blocker resolved? **No.** It's environmental; the script removes it on your machine.
2. Full suite with real dependencies? Not run. The real-dependency subset passes build, vet, test and race.
3. Enforce rejects unsupported mandatory semantics? **Yes.**
4. Before inference? **Yes**: 0 upstream calls in all 16 cases.
5. Original tool contracts preserved? Yes (tests; gateway-level ones stub-built).
6. Selector research-equivalent? **Yes**: 13,000/0 on final code.
7. Stateless stickiness? Yes, within the documented scope (compaction caveat).
8. Restoration through the real binary? Scripted (arm D), not run.
9. Large catalogs safe? Yes, with explicit configuration (see 03).
10. Provider name mappings correct? Yes for Gemini; others untranslated.
11. Runtime constraints scoped? **Yes**: primary backend only.
12–13. Simplifications and removals: no new dependencies; +0.7% LOC for four
    defect fixes and bounds.
14. Session and journal semantics: advisory counters, restart resets, journal
    capped and documented.
15–21. Executable performance, RSS and soak: UNKNOWN until the script runs.
22–23. Physical attempts and ambiguous replay: P137 tests pass with real dependencies;
    the binary fault matrix is not run.
24. Full race? Real-dependency subset only.
25. Fuzzing: 4 targets, 6.2M executions, 0 failures.
26. Critical or high defects closed? Yes, within the tested scope.
27. Outside the validator: see 03.
28–31. Container, quickstart, reproducible artifacts, Baton harness arms: scripted, not run.
32. Experimental pending live evidence: tool catalog, structured enforcement quality, MASI.
33. Sealed holdout: preserved (never opened).
34. Outstanding: only executing the script.
35. Ready for polish? **Not yet.** Ready once the script passes.
