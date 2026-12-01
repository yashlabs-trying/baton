# Remaining weaknesses

## Blocking a championship claim

1. **No Q3 live or GPU evidence.** Stage E and F were prepared but not
   executed. The candidate is locally qualified only.
2. **Q2 causal question unresolved.** The 24-task double-escape correlation is
   real (Baton 0/24, LiteLLM 23/24), but LiteLLM 1.111.1 did not normalise
   escapes in direct or proxy controlled probes. The cause needs a real-backend
   byte-capture run; it is not safe to attribute yet.
3. **Q2 raw reliability not fixed.** Undeclared-tool rejection and incomplete
   raw envelopes remain in the frozen Q2 evidence and are not addressed by Q3.
4. **No 10% inference-efficiency support.** Q2 calls per success rose 12%.

## Architectural / operational

5. **Linux binary reproducibility.** The offline host lacks the `x/sys v0.22.0`
   archive; Linux builds used a temporary cached v0.47.0 substitution. Windows
   build uses declared dependencies. A clean network build must reproduce the
   Linux hash.
6. **Session scalability not load-tested.** `RecordTurn` is ~0.20 ms; c=64 was
   measured with sessions disabled. SQLite under 64?1000 concurrent sessions is
   unmeasured.
7. **37 registered-only providers.** Local contracts exist, but no LiteLLM
   capture and no live call.
8. **Anthropic/Bedrock structured output rejected.** Explicit, not silently
   dropped; a capability gap.
9. **Experimental options unproven.** Double-escape repair and encoded history
   are local-tested, default-off, and have no GPU outcome.
10. **Host noise.** Stage C ran in WSL on a shared laptop; absolute latencies
    are not portable and large-body medians need repetition on a quiet host.
11. **No external security audit.** The "no known critical defect" statement is
    scoped to local tests and review.
12. **Device-code OAuth/IAM flows absent.** Token-source abstraction exists;
    automated provider-specific acquisition does not.

## Non-weaknesses (measured)

- Compatibility: 0/605 conformance mismatches; 0/798 local contract failures.
- Gateway overhead: no material regression; +1?2 allocations.
- LiteLLM proxy: 25?57? slower and ~10? RSS at small/medium bodies.
- Security controls: tenant isolation, URL fail-fast, duplicate-key and
  secret-leak tests pass; race clean.
