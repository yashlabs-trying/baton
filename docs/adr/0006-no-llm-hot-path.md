# ADR 0006: No LLM calls in the gateway hot path

Status: accepted (Phase 1)

## Context

Using a model to repair or classify another model's tool call adds latency, cost,
non-determinism, and a new failure domain. It also makes correctness hard to audit.

## Decision

The hot path performs only deterministic operations: parsing, schema validation,
enumerated repairs, and bounded retries. No model, embedding, or external classifier is
called. Heavier analysis belongs in an offline optimization loop with sealed evaluation.

## Consequences

- Predictable latency and cost; auditable repairs.
- Some malformed outputs cannot be recovered; they fail explicitly.
- Future learned policies must operate outside the request path and be gated by
  task-level validation.
