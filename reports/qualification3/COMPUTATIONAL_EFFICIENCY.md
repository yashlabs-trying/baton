# Computational efficiency

## Is a 10% inference-efficiency improvement supported?

**No.** No new GPU/token evidence was produced in Q3, and the frozen Q2
efficiency hypothesis failed on calls per success.

| Q2 hypothesis | Result |
|---|---|
| H5 ?10% token/call reduction | Tokens ?17.3% vs direct raw, but calls **+12.0%**; FAIL |
| Tokens per success vs native | ?30.4% |
| Calls per success vs native | ?0.9% |

The token effect is baseline-dependent and the call target is unmet. Q3 does
not claim a 10% inference-efficiency gain.

## Gateway computational efficiency (local, measured)

- Unified small request: 0.72?0.82 ms CPU per request in the Stage C load run;
  minimal Go reference 0.50 ms; LiteLLM 1.111.1 ~20 ms.
- Unified c=64: ~0.48?0.53 CPU ms/request; LiteLLM ~14.7.
- Peak RSS: Baton 34?61 MB; LiteLLM ~600 MB.
- Compatibility prepare at 4 MiB: 0.61?0.64 ms, 768 B/14 allocs, versus full
  decode/re-encode ~60 ms and 20?46 MB.
- Provider lookup: 15?25 ns, zero allocations at 1/78/1000 providers.

These are gateway costs, not model inference costs. They establish a large
gateway efficiency advantage over the LiteLLM proxy, not an inference-efficiency
advantage.

## What would be needed for a 10% inference claim

A paired GPU run on the fresh Q3 partition with identical prompts/tools/sampling,
tokens and calls measured per successful task, paired confidence intervals, and
failed-task resources included. No such run was executed.

## Protocol vs gateway attribution

- Raw-path success differences are protocol/history representation, not gateway
  overhead.
- LiteLLM's latency/RSS disadvantage is gateway-specific Python proxy cost.
- Baton's compatibility fast path is a gateway cost reduction, not a model
  quality improvement.
