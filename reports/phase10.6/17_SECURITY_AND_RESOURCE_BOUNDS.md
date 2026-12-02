# Security and resource bounds

No remote schema fetch exists; unsupported remote refs warn and fail closed. Definitions are per-request and root-scoped. The existing request body, tool count, tool-schema bytes, buffer bytes, call count and JSON depth limits remain. Validation depth is bounded at 128.

The P0 correctness issue could previously release arguments that a declared original schema would reject; that is closed for supported semantics and explicitly abstained for unsupported ones. Cross-tenant live isolation, SSRF, hostile schema CPU/memory and slow-client tests remain NOT TESTED in this local phase.

No secrets were added or printed.
