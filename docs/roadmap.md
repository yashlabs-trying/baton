# Roadmap

No dates. Items are ordered by what the current evidence says matters most.
Each comes from the open engineering record in
[`reports/release-candidate/REMAINING_LIMITATIONS.md`](../reports/release-candidate/REMAINING_LIMITATIONS.md)
or from the [known limitations](known-limitations.md).

## Next

1. **Live re-qualification of the release build** on a GPU: invalid-output
   policies under real agent traffic, transparent-mode correctness, the
   keep-alive fix on real vLLM.
2. **Forward `X-Request-ID` upstream** so Baton's records can be joined with
   inference-server logs (RC-1).
3. **Authenticate before the content-type check**, so unauthenticated
   requests always get 401 (RC-2).
4. **Go toolchain update** to a currently supported Go release.
5. **Fix the module path** so it matches the repository and `go install` works.

## Later

- **Tool-selection recall** above 99% for large catalogs; lexical selection
  cannot get there, so this needs semantic retrieval (R-6). Stays experimental
  until then.
- **More live evidence**: SGLang, a second model family (Llama 3.1),
  multi-replica pools, longer soaks on real hardware.
- **Real-client qualification** of the `/v1/messages` and `/v1/responses`
  front doors.
- **Package-manager and Kubernetes distribution** (Homebrew, deb/rpm, a Helm
  chart) once installs are verified on each platform.
- **Live verification of hosted-provider adapters**, or narrowing that engine
  to the adapters that can be verified.

## Not planned

- Running or optimizing models, KV-cache management.
- Executing tools or sandboxing their execution.
- Semantic "fixes" of tool calls beyond unambiguous, recorded repairs.
- Governance features such as per-key spend budgets.

Suggestions: open a feature request.
