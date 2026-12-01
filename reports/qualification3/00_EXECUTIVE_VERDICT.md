# Executive verdict

**Local qualification: PASS. Championship readiness: NOT READY.**
No paid API calls and no GPU were authorized or executed.

## What is established

- Frozen source `c30a255`; artifacts `3796f68`; Phase 7 `b8bf927`; foundation
  `81d38f4`. Bundle SHA-256 `a7fdd8c6...`; registry SHA-256 `4a5a2389...`;
  Q3 manifest SHA-256 `282234B9...`.
- Build, vet, full tests, race (5 packages) pass; 127 targeted tests pass;
  1,184,626 fuzz executions pass.
- Compatibility: 114 definitions, **105 unique**, 605 conformance cases with
  **0 mismatches**, 798 local provider cases with **796 pass / 2 explicit
  unsupported / 0 fail**. **0 live-verified.**
- Gateway: no material regression; +1–2 allocations. LiteLLM 1.111.1 proxy is
  25–57× slower and ~10× larger in RSS than Baton in matched local tests.
- 4 MiB compatibility preparation is 0.6 ms versus ~60 ms full re-encode.

## What is not established

- No Q3 live-provider correctness and no Q3 GPU agent success.
- The Q2 LiteLLM advantage is **unresolved**. The 24-task escaping correlation
  is real (Baton 0/24, LiteLLM 23/24), but LiteLLM 1.111.1 did not normalize
  escapes in direct or proxy probes; the only request difference (`content:null`)
  renders identically.
- No 10% inference-efficiency improvement. Q2 failed the calls target.
- Q2 raw reliability defects remain: two undeclared-tool rejections and two
  incomplete envelopes.

## Strongest mechanisms

1. Selective request transformation that preserves bytes and avoids full
   decode/re-encode on provider routes.
2. Shared transport and one execution lifecycle; no duplicate recovery.
3. Strict tool validation with typed, capability-aware rejection.
4. Small Go process footprint versus a Python proxy.

## Largest unknowns

Q2 generation divergence, real context pressure, session scalability, live
provider correctness, and whether an allowlisted escape repair or encoded
history improves verified success.

Evidence index: `README.md`, `QUALIFICATION3_MANIFEST.json`, `SCORECARD.json`,
`evidence/`.
