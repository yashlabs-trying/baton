# Unified execution architecture

The existing lifecycle is preserved. Phase 14 adds only a capability check inside `prepare`, after authorization and tool limits, before session/routing. It derives a model-facing tool list and leaves `OriginalTools` untouched. If the selector applies, `RawBody` is cleared so the original full catalog cannot be forwarded accidentally. If it abstains, behavior is transparent.

No second request path, no parallel validation, no hidden model call.
