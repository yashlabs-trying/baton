# Model-specific tool intelligence

Recorded evidence (Phase 12 traces, report 02): on Qwen under strict-schema generation, the dominant failure is
over-escaped string content (literal backslash-n in file contents). It is gateway-controllable through the schema
representation (MASI, 2/16 -> 15/16 historical; direct inference with the same transformation gave identical aggregate
results with identical effective inputs) and through the existing
opt-in double-escape repair scoped to tool and field.

Candidate mechanisms researched for Phase 13.5 (each needs live evidence; none promoted):
- Schema-characteristic applicability: apply MASI only to tools with free-text string arguments, not numeric or
  enum-only tools. Hypothesis: same gain on text tools, fewer prompt changes elsewhere.
- Property and tool ordering: Gemini and some open models generate in schema key order; required-first ordering may
  reduce omitted required fields. Order is preserved today; changing it changes the prompt prefix.
- Union representation (anyOf vs flattened) and nullable representation: affects grammar-constrained decoding
  (xgrammar/llguidance subsets) and models trained on OpenAPI-style schemas.
- Tool-result serialization and assistant tool-call history encoding: chat-template dependent (Hermes, Llama,
  Mistral formats differ); a mismatch silently degrades later turns.

Implemented in this phase on this pillar: none of the above as defaults. The deterministic infrastructure that
supports them is the per-dialect compiled-schema cache and the original-contract validation; transformations remain
bound to model and runtime identity (MASI). Rejected: an extra LLM pass to check or repair calls (adds inference and
was not shown to pay for itself); a learned classifier for applicability.
