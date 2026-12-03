# Complete architecture audit

Canonical path: ingress ? auth/admission ? bounded body read ? OpenAI/Anthropic/Responses decode ? AgentIR ? `prepare` (model, backend, tool limits, allowlist, optional shortlist) ? backend select ? shared transport ? response/stream processing ? original-contract validation ? usage/attempt accounting ? release.

Inventory: affinity, agentpayload, backend, compat, controlplane, gateway, model, parser, protocol, reliability, schema, schemaintel, security, storage, telemetry, toolselect, version.

Observations:
- One transport (`backend.Transport`) and one attempt counter; gateway retry ownership is explicitly disabled when transport owns retries.
- One authoritative validation path via `reliability.BuildToolSet`; Phase 14 uses `OriginalTools` there when a shortlist is applied.
- MASI remains a separate opt-in schema transformation; it is not in the default path.
- `toolselect` is a pure selector with no execution, no network, no tool invocation.
- No duplicate provider registry or second transport was introduced.
