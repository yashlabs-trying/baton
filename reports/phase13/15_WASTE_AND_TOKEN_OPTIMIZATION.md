# Waste and token optimization

Measured waste removed in Phase 13 (CPU and memory on the gateway, not tokens):
- Per-request tool-catalog recompilation (report 12).
- Redundant passes over the body: re-parsing content, duplicate argument validation, full prompt-hash copy, and
  read-growth over-allocation (reports 6-8).

Token-side waste: Phase 13 changes no model-visible content. Context changes (catalog trimming, history compaction)
stay opt-in and deferred: they change what the model sees and need live accuracy evidence. Existing signals
(repeated identical tool calls, regeneration accounting, session budgets) are unchanged. Phase 12's waste forensics
(reports/phase12-ultimate5h/24_INFERENCE_WASTE_FORENSICS.md) remains the measured token-waste baseline; Phase 13 did
not rerun live inference.
