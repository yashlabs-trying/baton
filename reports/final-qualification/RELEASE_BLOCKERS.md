# Release blockers

## P0 — blocks any release

None found. No data corruption, lost or duplicated requests, broken streams,
auth bypass, credential exposure, resource leak or failed shutdown in any live
phase.

## P1 — blocks the claims it touches

| ID | Issue | What it blocks | Minimum to unblock |
|---|---|---|---|
| F-1 | Strict mode ends agent loops with HTTP 502 when the model emits an undeclared tool or a schema-invalid argument (18 events in this run; Direct delivers these calls) | Any claim that Baton is a drop-in for agent traffic or "safer than direct"; making strict mode the advertised default for agent frameworks | Either ship R-1 (deliver/reject choice, non-502 status) **or** state the behaviour plainly in the release notes and quick-start, with `reliability.regeneration` named as the current mitigation (not measured live here) |
| F-4 | Escape repair falsely changes single-line content that mentions `\n` (6/1,326) | Enabling `tool_argument_repair` by default; any general "fixes tool-call errors" claim | Keep it off by default (it is) and document its scope and the false-repair risk |

## P2 — fix before calling it GA

| ID | Issue |
|---|---|
| F-2 | Backend timeout returns 502 instead of 504 |
| F-5 | Tool selection retention 91–97% (k16) at 100–1,000 tools, below the 99% target; stays experimental |
| F-8 / ASC-001 | The twelve championship 502s are unattributed; needs a re-run on the SSH-tunnel topology with tracing |

## P3

F-3 (per-tenant limit returns 503, not 429), F-7 (harness keep-alive), F-11
(verifier needs user namespaces on the GPU host).

## Conditions for launch

1. Release notes and README claims limited to `CLAIMS_ALLOWED.md`.
2. F-1 handled as in the P1 table.
3. `tool_argument_repair` and `tool_catalog` shipped off by default, labelled
   opt-in / experimental with their measured limits.
4. Mock-upstream benchmark numbers always labelled "gateway-only, simulated
   upstream"; the live table in `COMPETITIVE_BENCHMARK.md` used for any
   inference comparison.
