# Competitive scorecard (local, documented configurations)

- LiteLLM 1.112.0, one local worker, same mock: see report 18 (F column) for p50 by size and concurrency.
- Schema handling: LiteLLM drops non-string enums for Gemini (silent weakening, source-verified in Phase 13); Baton
  refuses or translates exactly, records every relaxation, and now aligns nullable semantics between generation and
  validation.
- Cache awareness: SGLang's router, Dynamo and llm-d use engine KV events for exact residency; Baton does not (no
  event transport) and says so, using observed cached tokens, bounded telemetry and restart epochs instead.
- Not compared: agent-task success against LiteLLM (needs live runs, plan L2).
