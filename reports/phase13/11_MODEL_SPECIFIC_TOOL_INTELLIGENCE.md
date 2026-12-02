# Model-specific tool intelligence

Transformation classes (taxonomy used across Phases 10-13):
1. Exact, semantics-preserving rewrites (for example Gemini null unions to nullable): always allowed.
2. Encoding-only changes (key order, whitespace): never altered by Phase 13 code.
3. Generation-only relaxations whose constraint the gateway still enforces (closed_objects): opt-in, recorded.
4. Deterministic post-generation repairs without inference (bounded repair policies): existing, configurable.
5. Model-specific generation hints (MASI): bound to a verified runtime identity, promoted only with live evidence.

Phase 13 adds no hidden inference and no new model profiles. The compiled-schema cache (report 12) removes
per-request recompilation, which is the measurable tool-intelligence cost on the request path. Zero-extra-inference
holds: no code path in Phase 13 issues a model request that the client did not send.
