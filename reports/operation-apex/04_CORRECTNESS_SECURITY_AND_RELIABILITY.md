# 04 — Correctness, security and reliability

## Original-contract integrity (re-verified for every Apex change)

| Property | Evidence |
|---|---|
| Validation always against the authorized catalog | `buildToolSet` uses `OriginalTools`; `TestToolCatalogPrunedCallAcceptedThenRestored` (pruned but authorized call accepted), `TestToolCatalogRejectsUnauthorizedName` |
| Abstention leaves the request untouched | `TestToolCatalogAbstentionsKeepRequestTransparent`, `TestToolCatalogOffIsTransparent` (no index allocated) |
| Translated tool names map back; unknown names are not authorized by translation | `TestGeminiPrepareTranslatesEveryToolIdentity`, `TestUniversalGeminiToolNameRoundTrip` (stream and non-stream), `FuzzGeminiToolName` (validity, determinism, injectivity, reversibility) |
| Structured output: the client schema is authoritative | `structured_test.go` (9 tests); `unverified` instead of `valid` when keywords are not enforced |
| No invented constraints | `TestPlainRequestUntouchedByStructuredPath` |

Mutation checks (temporary defects, source restored and diffed after each):
selector 4/4 detected, name unmapping 2/2, structured enforcement 4/4.

## Physical-attempt accounting

Apex adds no inference calls. Tool-catalog restore takes effect on the next client
turn (no re-issue). `response_format_violation` is excluded from regeneration
(`TestResponseFormatEnforceNonStreamNoRegeneration`: exactly 1 upstream call with
regeneration enabled, `max_attempts=2`). Mock-upstream counters in the smoke harness
assert exactly one physical call per request.

## Transport / ambiguous replay (existing evidence, re-run here with real deps)

`internal/backend` passed under `-race`, including
`TestP137LateCloseOnReusedConnNotReplayed`, `TestP137UnknownDispatchNotRetried`,
`TestP137ReplayBudgetBoundedAndShared`, `TestP137StreamingStaleReplayNoConcatenation`,
`TestP137DialFailureIsNotDispatched`, `TestRetryHonorsContextCancellation` and
`TestIncompleteStreamIsRejected`. Together these cover the ambiguous-EOF replay fix
lineage (laboratory commit 9846f62 is not in this snapshot's history, but its
behavior is asserted by these tests). The full section-35 fault matrix (DNS, TLS,
backend crash, config reload under load) was **not** re-run this session.

## Security

- Tenant isolation: the catalog index cache is keyed by (tenant, digest), so tenants
  never share entries (`TestCacheMatchesUncachedAndIsTenantScoped`). Session counters
  key on the HMAC(tenant, model, session) scoped id. The tool shortlist has no
  per-session state.
- Credentials: there are no new log or error paths that include headers; the session
  journal holds hashes only and is created 0600 (`TestJournalAppendsJSONL`).
  `internal/security` tests (`TestRedact`, `TestRedactUpstreamTopology`, `TestBackendURL`)
  re-ran green.
- Resource bounds added: catalog cache 256 entries / 64 MiB; session keys 65,536 LRU;
  `pyDumps` nesting at most 512; enforce-mode stream buffering capped by the existing
  `reliability.max_buffer_bytes`.
- Prompt injection through tool metadata: the selector only ranks, and never executes
  or authorizes anything.
- No vulnerability scanner was run (none available offline). A clean scan would not
  prove security anyway.

## Fuzz-discovered defect

`FuzzScanTopLevel` found that its oracle treated `null` as a valid object
(`json.Unmarshal` accepts `null` into a map). Production `ScanTopLevel` correctly
rejects it. The oracle was fixed and the input kept as a permanent corpus entry
(`internal/compat/testdata/fuzz/FuzzScanTopLevel/5753781e9fb25470`). Full campaign
results are in 06.
