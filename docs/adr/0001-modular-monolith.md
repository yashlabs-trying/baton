# ADR 0001: Modular monolith in Go

Status: accepted (Phase 1)

## Context

The gateway must run as a single process beside a GPU server, survive backend failures,
and be auditable. Distributed components (Redis, queues, multiple services) would add
failure modes before the delivery contract is proven.

## Decision

Implement a modular monolith in Go with standard-library HTTP, explicit contexts, bounded
buffers, and two small third-party dependencies (YAML, pure-Go SQLite). Modules are
created only when working code exists.

## Consequences

- One deployable binary, one config, one trace stream.
- No cross-service retry ambiguity in Phase 1.
- Horizontal scale-out and cache-aware routing remain future work with explicit ADRs.
