# MASI completeness gate

The gate still requires: OpenAI Chat, native raw-body forwarding, model match, supported top-level fields, auto/absent tool choice, no strict true, function tools, object root, zero compile warnings, and root `additionalProperties:false`. The correction is semantic: nested refs are now enforced, and unsupported reference forms produce warnings.

New backend binding: the selected backend's `Name()` must equal the profile's `Runtime.Backend`; otherwise MASI abstains. This prevents a transform selected for one backend from being forwarded through a differently named backend.

Request-wide policy remains: if any tool is unsupported or unvalidated, the whole request abstains. No partial optimization.

Corpus effect: 452 of 3,000 records applied (was 454); 455 root candidates; 3 validation-incomplete (was 1). The two lost records use `$ref` to `#/properties/...`, now an explicit unsupported warning. This is an intentional compatibility trade-off.
