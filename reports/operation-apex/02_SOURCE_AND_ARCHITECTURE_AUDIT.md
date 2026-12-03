# 02 — Source and architecture audit

## Starting point actually received

| Item | Reported | Observed |
|---|---|---|
| Worktree | `baton-phase14-completion`, HEAD `e94b8e2`, tag `phase14-complete-industrial-candidate` | `baton-phase14-completion-current.zip`, **no `.git`**: commit, tag and bundle hashes cannot be verified |
| Prebuilt `dist/baton_phase14_linux_amd64` | Phase 14 candidate | Built from **`a3c5492…` with uncommitted changes** (`vcs.modified=true`) using **Go 1.27.0**, unstripped (DWARF + symtab, ~6 MB) |
| Toolchain | Docker `golang:1.24` | `go.mod` says `go 1.24`; this sandbox has Go 1.24.7 |
| Size | — | 2,891 files, 229 MB uncompressed (62 MB zip), ~216 MB of it historical reports and two binaries |

Apex baseline commit `09400e7` (tag `apex-baseline`) is the uploaded snapshot exactly
(every file except the two git-ignored binaries, which are verified against the zip).

## Environment blocker (affects every "full suite" gate)

`proxy.golang.org` is blocked by this session's egress policy; direct VCS fetches and
attaching the `go-yaml/yaml` repository were denied. `gopkg.in/yaml.v3` and (before
removal) `modernc.org/sqlite` could not be downloaded. Consequences:

- 13 of 17 internal packages (all except `controlplane`, `model`, `gateway`, `storage`)
  build and test with **real dependencies**; after Apex `storage` also does.
- `controlplane`, `model`, `gateway` and `cmd/*` were type-checked, vetted and tested
  against a **compile-only yaml stub** (`/tmp/stub`, outside the repo, `Decode` always
  errors). Those results are diagnostics, not acceptance evidence. All 10 tests that
  parse YAML fail under the stub, by construction.
- The gateway binary cannot load YAML config/profiles here, so no binary runtime,
  container or harness smoke test was possible.

Unblock: run `go mod vendor` on a networked machine and supply `vendor/`, or run
`scripts/verify.sh` there.

## Call graph (OpenAI chat ingress)

`admit` (auth, rate, admission, body read) → protocol decode → `prepare`
(model/backend resolve → tool limits → session resolve + HMAC scope → budgets →
**tool_catalog** (if enabled) → **structured-output eligibility** → context observe →
MASI) → `handleNonStreaming` / `handleStreaming` (path native|raw → tool set from
`OriginalTools` → attempt loop with physical-attempt accounting → validation →
**response_format validation** → commit) → `finishTurn` (usage, store, budgets).

One lifecycle, one transport (`backend.Transport`), one validator (`internal/schema`),
one tool-set builder (always from `OriginalTools` when a shortlist is active).

## Defects found

| # | Severity | Finding | Status |
|---|---|---|---|
| D1 | High | Tool selector diverged from the frozen research policy: distinct-word doc length, top-k excluded core, score-ordered model-facing tools, raw parameter bytes instead of `json.dumps`, map-order float summation (nondeterministic near ties). Differential: different tool *set* in 1,466/2,387 eligible cases | Fixed |
| D2 | High | Sticky shortlist reuse was dead code (`len(out) >= MinTools` compared a ~10-tool shortlist against the 20-tool catalog gate) | Fixed (state removed; stateless equivalent) |
| D3 | Medium | Without a session id the old selector never restored the full catalog (1,294 missed restorations in the differential) | Fixed |
| D4 | Medium | No gateway-level test of `tool_catalog` existed despite prior claims | Fixed (6 tests) |
| D5 | Medium | `tool_choice` named/required could be made unsatisfiable by pruning | Fixed (abstain unless auto) |
| D6 | Medium | `response_format` silently dropped on backends without structured output | Fixed (422) |
| D7 | Medium | vLLM 0.10: `response_format` + tools silently overridden or makes calls unreachable | Fixed when runtime declared |
| D8 | Low | No validation of structured output against the client's schema | Fixed (observe default, enforce opt-in) |
| D9 | Low | Shipped binary not reproducible (dirty tree, Go 1.27, unstripped); release script did not refuse dirty trees | Fixed in script |
| D10 | Low | `make race`/CI race covered 5–7 packages | Fixed (`./...`) |
| D11 | Low | Two reliability tests silently skipped once `reports/` moved (corpus path) | Fixed (testdata) |
| D12 | Doc | Architecture doc claimed repeat signals never suppress calls; with `max_repeated_calls` they reject the session | Fixed |
| D13 | Medium (own) | Final self-review: Apex's eligibility check rejected schemas the validator cannot compile even in default observe mode (a regression vs pre-Apex forwarding) | Fixed (enforce-only), regression test added |
| D14 | Low (own) | Sessions computed a conversation-wide HMAC (~3 ms/MiB) that only the optional journal uses | Fixed (05) |
| — | Retracted | Initial suspicion of cross-tenant repeat-count collision: session ids are HMAC-scoped by tenant+model before storage | Not a defect |

Not audited in depth this run: admission scheduler, cache-affinity estimator, MASI
internals beyond its mutual exclusion with `tool_catalog`, transport EOF replay.
Those keep their previous evidence and are listed as unverified in 07.
