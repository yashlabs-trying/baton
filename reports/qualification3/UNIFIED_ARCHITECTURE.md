# Unified architecture

Frozen candidate: `c30a255` on `qualification/round3-unified`.
Phase 7 source: `b8bf927`. Foundation: `81d38f4`. Qualification 2 artifacts
remain untouched.

## One execution lifecycle

```
HTTP ingress
  -> admission (body limit, auth, tenant rate limit, concurrency gate)
  -> strict JSON parse / duplicate rejection -> AgentIR
  -> backend.Registry.ForModel(model)              provider or default resolution
  -> capability policy                             known rejections fail before I/O
  -> compat.Prepare OR protocol.BuildOpenAIChatBody
  -> backend.Transport.Post                        one pool, bounded pre-header retry
  -> provider response / stream decode
  -> existing reliability.Transaction + R1/R2 + schema validation
  -> existing stream commit, usage accounting, session store, budgets, telemetry
```

The compatibility engine is a byte/IR adapter. It does not own admission,
retries, recovery, sessions, accounting or delivery. A provider route therefore
cannot bypass Baton's security, reliability or accounting controls.

## Consolidation performed in Q3

| Duplication | Resolution |
|---|---|
| OpenAI tool-slot/id mapping in direct and universal stream backends | one `toolSlotTracker` |
| Gateway held both `backend` and `backends` | removed unused `backend` field |
| Transport/body builder duplication (Phase 7) | already consolidated; retained |
| Provider response/stream decode | six shared engines; no per-provider parser fork |

One deliberate new option pair addresses Q2 findings, both disabled by default:

- `reliability.tool_argument_repair` — tool/field allowlisted correction for
  literal backslash-n (double-escaped) string content.
- profile `history_tool_arguments: object|encoded` — raw-path history
  representation.

Neither option is enabled by inference or globally.

## Provider resolution and credentials

- Exact model route wins; otherwise the Phase 6 default backend is used.
- Credentials are resolved per provider and, when configured, per authenticated
  tenant. An unlisted tenant is rejected, never aliased.
- A provider without a base URL fails before any socket; there is no OpenAI
  fallback.
- Request bodies cannot select an endpoint.

## Shared controls retained

Admission, authentication, tenant scoping, rate limits, concurrency gates,
request timeouts, body limits, strict duplicate-key parsing, retry budgets,
failure taxonomy, session budgets, token accounting, SSE delivery and telemetry
all remain in their Phase 6 locations. Q3 adds no second controller.

## Feature boundary

Provider routing is opt-in. With no `providers`/`routes`, the unified candidate
is the same single-backend gateway as Phase 6.6, plus the Q3 consolidation and
the two disabled experimental options.
