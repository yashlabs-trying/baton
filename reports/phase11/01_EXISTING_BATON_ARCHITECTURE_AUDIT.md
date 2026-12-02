# Existing Baton architecture audit

## Repository and environment

- Source: `baton-qual6-masi-live-2026-12-02.zip` (1,688 entries, Windows path separators, **no `.git`**). Historical commits `31b8a5e`, tag `ff891ed` and `phase10.7.1-secure-preflight` are referenced by reports but not present; they are recorded as unavailable. The Windows worktrees (`C:\Users\yashs\...`) were not reachable and were not touched.
- A baseline commit `3c363a7` was made from the snapshot and the branch created from it.
- Module proxy, `gopkg.in`, `golang.org` and `modernc.org` were blocked. A local, never-committed `-modfile` overlay used GitHub clones of `yaml.v3 v3.0.1` and `x/sys v0.22.0` (verified byte-for-byte against `go.sum` `h1:` hashes with a stdlib re-implementation of `dirhash`) and a test-only shim registering `ncruces/go-sqlite3 v0.25.0` as the `sqlite` driver. `go.mod`/`go.sum` are unchanged. Baseline: all 15 test packages pass.

## Execution lifecycle (as found)

`admit` (request id, content type, auth, rate limit, per-tenant concurrency gate, body read with limit) → strict decode (`DecodeOpenAIChatRequestAllow`: event scanner for duplicate keys + typed `encoding/json` decode) → `ToAgentIR` → `prepare` (model resolution, `Registry.ForModel`, tool count/size limits, tool allowlist, session resolution and tenant HMAC scoping, budget admission, context observation, MASI) → streaming or non-streaming attempt loop (native or raw path, transactional buffering, validation against the original contract, bounded repair/regeneration) → `finishTurn` (SQLite turn record, session signals, budgets, telemetry).

## Findings

| # | Finding | Severity | Action |
|---|---|---|---|
| F1 | `ForwardsRawBody` returned false whenever `ModelOverride != ""`; `main.go` always sets it from `profile.BackendModel`, so MASI abstained in production (`not_passthrough_path`). The MASI tests used a mock that hard-coded `ForwardsRawBody → true`, which hid it. | P0 | fixed (report 08) |
| F2 | `nonstreamCommit` passed `finishTurn` an assembly without usage: session token budgets counted 0 tokens for every successful non-streaming native turn. | high | fixed |
| F3 | `tests/providerconformance` rewrote `reports/phase7/*.json` on every `go test`; the regenerated file already differed from the frozen copy. | medium | fixed (opt-in env) |
| F4 | `backend.Registry` maps one model to exactly one backend; no replica selection exists. | gap | replica pool (report 10) |
| F5 | Transport pre-header retries are invisible to `X-Baton-Attempts`; with `max_retries>0` and regeneration on, a transport failure is retried by both layers (6 physical requests for 1 client request). | medium | fixed (report 13) |
| F6 | Only `X-Baton-Session-Id` / `metadata.session_id` identify sessions, although agents already send session headers. | gap | report 12 |
| F7 | Context signal is a 16 B/token lower bound only. | gap | report 12 |
| F8 | Strict Chat decoding rejects `prompt_cache_key`, `cache_salt`, `safety_identifier` unless allowlisted; the IR re-encode path drops allowlisted fields, `user` and `metadata`; Anthropic `cache_control` is dropped on translation. | gap | documented (report 11) |
| F9 | Request decoding dominates CPU: `DecodeOpenAIChatRequest` 36% + `ToAgentIR` 31% of handler CPU on a 46 KB agent request; each message's `RawMessage` content is re-validated. | waste | backlog (report 17) |
| F10 | Budget tracker eviction is FIFO by insertion, not LRU; a flood of new sessions can evict an active session's counters. | low | backlog |
| F11 | `promptHash` JSON-marshals the whole history per persisted turn. | low | backlog |

## What already existed and was sufficient

Cancellation propagation (verified, report 16); repeated-call session signals and `MaxRepeatedCalls` budget; `X-Should-Retry: false` for model-argument errors; bounded transport with shared pool; transactional tool-call delivery; MASI completeness gate and original-contract enforcement.

## Re-encode path and prefix stability

Replaying the 16 live first-turn requests: the pre-fix production path re-encoded every request (outbound bytes matched live Arm D 16/16), but messages, tool order and schema key order were identical to the client's; only top-level key order and whitespace changed. vLLM renders from parsed fields, so this re-encode did not change the model-facing prompt for these requests.
