# Controlled ablation results

**PARTIALLY EXECUTED (natural four-arm comparison; no direct sanitized-schema arm).**

Executed: direct vLLM, LiteLLM shim, Baton c30 native, and Baton Phase 8 native, all on the same 16 tasks and decoding settings. Result: 1/16, 15/16, 1/16, 1/16.

The comparison isolates the transport path rather than a single variable:
- Direct and Baton preserve `additionalProperties:false`; LiteLLM strips it.
- Request bytes: 1,010 vs 990; first-turn prompt tokens: 323 vs 308.
- Raw upstream response arguments confirm the model, not the client, emits the escaping difference.

Therefore schema sanitation is the strongest candidate. A direct-to-vLLM sanitized-schema arm is still required to formally isolate it. History representation, parser replay, generation-setting sweeps, recovery, and context-pressure ablations remain unexecuted.
