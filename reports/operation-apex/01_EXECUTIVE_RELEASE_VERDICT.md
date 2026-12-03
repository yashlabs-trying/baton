# 01 — Executive release verdict

## Verdict: **NO-GO — ENGINEERING INCOMPLETE (environment-blocked)**

No unresolved critical defect is known. The engineering that could be executed here
is done and verified. But this sandbox could not download `gopkg.in/yaml.v3`
(`proxy.golang.org` blocked; direct fetches and repository attach denied), so the full
real-dependency suite, `go mod verify`, release binaries, the container, the
quickstart and the binary-driven qualification smoke did not run. Gates must not pass
without evidence. Ledger: `APEX_COMPLETION.json` (64 gates: 27 PASS, 17 IMPLEMENTED_UNVERIFIED,
18 BLOCKED, 1 EXCLUDED_WITH_JUSTIFICATION, 1 FAIL, which is A1: the starting
identity can't be verified because the upload has no git history).

**Fastest path to the strongest supported verdict:** on any networked machine run
`scripts/verify.sh`, `make release`, `docker build .`,
`qualsmoke.py --baton dist/baton-linux-amd64` and the soak (08 lists the commands).
If they pass, the defensible verdict is **CONDITIONAL GO**: transparent core and
Gemini tool names qualified; `tool_catalog` and structured-output enforcement stay
experimental until live qualification.

## Scorecard

| Metric | Start | Final | Change |
|---|---|---|---|
| Source archive | 62.0 MB zip / 229 MB | 2.7 MB zip / 10.6 MB | −96% |
| Production LOC | 26,108 | 27,153 | +4.0% |
| Production packages | 19 | 19 | 0 |
| Direct / transitive deps | 2 / 13 | 1 / 0 | −14 |
| Binary size | 19.66 MB (unstripped, go1.27) | 8.69 MB stripped (yaml stub, go1.24.7) | ≈ −54% |
| Container size | UNKNOWN | UNKNOWN (not built) | — |
| Idle / peak RSS | UNKNOWN | UNKNOWN (binary not run) | — |
| Session turn record | ~200 µs, 61 allocs (historical) | 0.74–0.83 µs, 7 allocs | not matched |
| Sessions, 1 MiB request (in-process) | 9.09 ms | 5.66 ms | −38% |
| Small-request p50 / p99 | UNKNOWN | UNKNOWN | — |
| Streaming throughput | UNKNOWN | UNKNOWN | — |
| Catalog index cost (1,000 tools) | 11.6 ms every request | 13.1 ms cold, then 0.30 ms warm | 38× warm |
| Catalog cache-hit allocations (1,000 tools) | 13,045 | 35 | −99.7% |
| Disabled-intelligence overhead | UNKNOWN | no index allocated (test); not benchmarked | — |
| Confirmed defects | — | 14 found, 14 fixed (2 introduced and caught within Apex; +1 retracted; 2 fuzz-harness) | — |

## Executive answers

1. **Integrated:** a research-equivalent tool-catalog policy (13,000/13,000
   differential), enforceable `response_format` contracts on the native path, and
   reversible Gemini tool names.
2. **Does Go reproduce Python?** Yes, on the declared scope: 0 mismatches in 13,000
   cases, 4/4 mutations detected. The previous Go selector differed in 1,466 of 2,387
   tool sets.
3. **Restoration:** from the next client turn, the full catalog is sent whenever the
   history shows a call to an authorized but hidden tool. No re-issue, no extra
   inference (identical to the research runner).
4. **Agent cooperation:** none beyond normal history. Compacting away the first user
   message changes the shortlist.
5. **Native guided generation:** integrated as forwarding of the client's
   `response_format`, which v0.10.2 maps to `guided_json`, the same native constraint
   the research used. Baton adds refusals and authoritative validation. It never
   invents a constraint.
6. **Runtimes and schemas:** vLLM 0.10.x when declared (`generation.runtime`);
   JSON object and the validator's JSON Schema scope. Unenforced keywords report
   `unverified`.
7. **Original contracts preserved?** Yes: validation always uses the original
   catalog and schema (tests plus mutation checks; gateway tests are stub-built).
8. **Gemini name translation correct?** Yes for Gemini (fuzzed for validity,
   determinism, injectivity and reversibility; round trip in both stream modes).
   Other providers are not translated.
9. **Excluded:** M14a normalization (agent-artifact semantics), adaptive or k2
   shortlists, auxiliary-model mechanisms.
10. **Defects found:** see 02 (D1–D14). Most significant: selector divergence, dead
    sticky reuse, missed restoration without a session, silent `response_format`
    drop, the vLLM tool interaction, and a non-reproducible shipped binary.
11. **Fixed:** all of D1–D14, including one regression introduced and caught
    within Apex (D13).
12. **Code removed:** the dead sticky state, the SQLite store, and 216 MB of history
    and binaries out of source.
13. **Dependencies removed:** `modernc.org/sqlite` and its 13 indirect modules
    (14 modules; `yaml.v3` is the only one left).
14. **How much simpler:** one dependency, no per-session selector state, no
    database file by default. Production LOC is +4% (justified in 05).
15. **Runtime work eliminated:** per-request catalog tokenization (cached index), the
    SHA-256 digest (maphash), per-turn SQLite writes, and the conversation HMAC
    without a journal.
16. **CPU:** selector 26–38× less on warm catalogs. Session turn record ~250× less
    (unmatched hardware). Large requests with sessions −38%.
17. **Allocations:** selector −98.5% to −99.7% bytes on warm catalogs; turn record
    61 → 7 allocations.
18. **Memory:** the bounded catalog cache (≤64 MiB) is new; the session table is
    capped at 65,536 keys. Soak live heap returned to 9.5 MB. RSS is UNKNOWN.
19. **Small-request latency:** UNKNOWN at binary level. In-process 1 KiB handler is
    about 50 µs.
20. **Large-request latency:** with sessions, −38% at 1 and 8 MiB (in-process).
21. **Streaming:** UNKNOWN.
22. **Transparent vs direct:** UNKNOWN (no binary run).
23. **Intelligence overhead:** catalog warm +31 µs at 60 tools (+7.7%); cold +0.3 to
    +0.5 ms per new catalog.
24. **Disabled fast path:** no index allocated when off (test). Structured checks
    are nil-guarded. Not benchmarked at binary level.
25. **Ambiguous upstream execution:** existing P137 tests re-run green with real
    dependencies. Apex adds no retries.
26. **Physical attempts:** Apex adds no calls; violations never regenerate (exactly 1
    call, tested).
27. **Complete regression:** no. All real-dependency packages pass; the rest pass
    only with the stub.
28. **Complete race:** same split: all green except the 10 YAML tests under the stub.
29. **Fuzzing:** 33.6M executions, 20 targets, two harness defects, zero production
    defects.
30. **Sustained load:** 40 min, 1.3M successes, goroutines 3 → 3, bounded state at
    its caps, no leak. Stalls traced to fuzz-build CPU contention.
31. **Tenant and authorization boundaries:** the catalog cache is tenant-keyed
    (tested); session ids are HMAC-scoped; pruned calls are authorized only via the
    original catalog.
32. **Container runs?** Not verified (blocked).
33. **Quickstart works?** Not verified (blocked).
34. **Can operators inspect decisions?** Yes: `X-Baton-Tool-Catalog(-Selected,
    -Original, -Restored)`, `X-Baton-Response-Validation`, abstain-reason metrics,
    and `X-Baton-Usage-Source`.
35. **Usage sources distinguishable?** Yes (existing provenance headers, unchanged).
36. **Integrated harness executes?** Direct arms yes (15/15). Baton arms not here.
37. **Sealed holdout untouched?** Yes (never opened; moved byte-identical).
38. **Unqualified:** everything live; tool catalog and structured enforcement
    quality; container; binaries; non-Gemini name rules.
39. **Remaining evidence before public release:** the real-dependency suite, release
    binaries with checksums, a container run, the binary smoke, then authorized live
    qualification including the sealed holdout (08).
40. **Ready for independent live qualification?** Not yet. It becomes ready after
    the networked verification step above passes unchanged.
