# ADR 0003: Exactly one prompt renderer per request

Status: accepted (Phase 1)

## Context

Applying a chat template twice, or applying a different template than the backend,
silently changes the prompt and destroys prefix-cache reuse. Template drift is a known
source of tool-calling failures.

## Decision

- Native path: the backend renders; the gateway never renders that request.
- Raw path: the gateway renders with a pinned template whose SHA-256 is verified at
  profile load; the backend receives raw completions.
- The raw renderer is validated byte-for-byte against the reference tokenizer.

## Consequences

- No double rendering.
- Raw-path template changes require a profile digest update and reference tests.
- Multimodal/developer roles are rejected on the raw path rather than approximated.
