# Inference waste elimination

Implemented:
1. Ineffective-regeneration suppression (commit 81ae1ac). When regeneration is enabled, the gateway stops it if the
   model reproduced an identical invalid output (names and argument bytes) of an earlier attempt, or if the
   regenerated request would equal one already sent under deterministic sampling (temperature 0, top_k 1, or a
   seed). Per-request state: a few 32-byte fingerprints, computed only when a regeneration is about to happen.
   Measured with a real OpenAIBackend against a deterministic upstream, streaming and non-streaming, max_attempts 3:
   4 physical calls become 2 for both rules; stochastic varying failures and the disabled switch keep all 4.
   Reported in `X-Baton-Regeneration-Suppressed` and `baton_regeneration_suppressed_total{reason}`.
2. Confirmed cancellation (commit f378a8e): after a client disconnect the upstream observed its own request ending
   about 1 ms later, streaming and non-streaming, with no retry or regeneration afterwards. Whether the engine stops
   generating on disconnect is a live check (vLLM aborts on disconnect by design; to be confirmed with metrics).
3. Every physical attempt remains counted (`X-Baton-Physical-Attempts`, Phase 11); missing usage stays "unknown",
   never zero.

Not implemented: automatic termination of repetitive agents (polling and re-reads are often legitimate; existing
session signals and opt-in budgets stay diagnostic and explicit).
