# Executive verdict

**Campaign status: PARTIAL / BLOCKED on GPU. No championship readiness.**

The supplied GPU endpoint `213.173.110.196:17618` refused SSH connections at 2026-12-02T17:07Z. No GPU inference, real multi-replica routing, backend cache measurement or GPU MASI test was possible. The old GPU services were already stopped; no GPU cost was incurred in this campaign, and no termination action was applicable.

Executed with the supplied non-GPU resources:

- AICredits model catalog: 546 models discovered; five representative tool-capable models tested.
- Direct AICredits vs Baton hosted OpenAI Chat: **15/15 paired exact tool-call matches**, 30/30 HTTP 200; no failures.
- Composio v3: 1,000 tools/schemas retrieved; 82,261 total catalog tools; **0 connected accounts**, so real external workflows remain BLOCKED.
- Local corpus: 1,000/1,000 schemas compiled; MASI applied 221; Gemini strict rejected 317; unsupported `nullable` 142, `propertyNames` 11.
- Local frozen-candidate suite (Phase 11.5): 773 pass, 0 fail, 7 skipped, race pass.
- AICredits actual usage moved from 5.6687 to 5.970266 (delta ?0.301566); remaining credits ?194.03; cap ?70, no further paid calls.

**No evidence supports a Baton-vs-LiteLLM competitive claim from this campaign.** The only new intelligence result is hosted protocol/tool-call equivalence on five models. The five-hour GPU objective is NOT COMPLETE.
