# Release candidate verdict — Baton 0.3.0-rc.1

**Verdict: GO for public beta**, subject to one five-minute check that this
sandbox could not run: build the unmodified `Dockerfile` on a normal host
(here a TLS-intercepting proxy breaks `apk` inside the build; the image built
with two extra CA lines passed every container check). Nothing has been
pushed, tagged or published.

Branch `feature/final-release-candidate` (from qualification commit
`4433b7e`). Evidence: this directory.

## Release gate

| Requirement | Status | Evidence |
|---|---|---|
| No known P0 defects | met | none found in final qualification or this sprint |
| No unresolved P1 affecting default functionality | met | F-1 (strict-mode 502 on invalid model output) **fixed** — invalid calls are delivered and flagged by default; F-4 (escape-repair false repairs) **fixed** on a frozen held-out corpus, feature still opt-in |
| Correct protocol behaviour | met | 422 for unusable model output, 429 per credential, 503 gateway overload, 504 deadlines, 502 only upstream; 36/36 replayed events delivered byte-identical with clean streams |
| Mandatory regression tests passing | met | suite + race + vet; static analysis 0 new findings; fuzz; selector differential 18,000/18,000; fault matrix 27/27; smoke 55/55; container 11/11; performance gate 60/60 vs `4433b7e`; reproducible release build (identical SHA256SUMS twice); soaks 40 min in-process + 30 min network (1.55 M requests, 0 failed) + 10 min adversarial — `REGRESSION_RESULTS.md` |
| Unsafe experimental features disabled | met | tool selection, escape repair, MASI, replay, cache isolation all off by default |
| Reproducible installation | met with one check outstanding | release script builds 4 platforms with SHA256SUMS; Docker image verified with a sandbox-only CA addition — rebuild the unmodified Dockerfile once |
| Honest documentation | met | README separates live GPU from gateway-only numbers and states Baton does not accelerate inference; `CLAIMS_ALLOWED.md` |

## Defect status

| Defect | Status |
|---|---|
| R-1 invalid model tool calls → 502 (P1) | **FIXED** — 18/18 recorded events: 0 × 502, delivered unchanged (default), 422 under reject/regenerate |
| R-3 deadlines → 502 (P2) | **FIXED** — 504, upstream cancellation verified |
| R-7 per-tenant limit → 503 (P3) | **FIXED** — 429 + Retry-After; global stays 503 |
| R-5 escape-repair false repairs | **FIXED**, feature stays **opt-in** — 0/2,258 false repairs on the frozen acceptance corpus; all 6 live task wins kept |
| R-6 tool-selection retention < 99% | **UNRESOLVED**, feature stays **experimental and off** — no lexical variant reaches 99% at 100 tools |
| R-4 twelve historical 502s | **MITIGATED** — the keep-alive race reproduced on a real SSH tunnel (2.4% with the old 90 s pool, 0% with the 4 s default); the historical event itself stays unattributed |
| R-8 sandbox needs user namespaces | **MITIGATED** — documented; sandbox never disabled |

## What was not done, and why

- **No live GPU re-run.** A new pod was started, but its Jupyter token never
  reached this session (the token supplied was for a local Jupyter), so the
  targeted live requalification could not run. The RC's changes were
  validated by exact replays of the 18 recorded live failures, the six exact
  live repair inputs, and the unchanged valid-output path (performance gate
  shows no change). `CLAIMS_ALLOWED.md` makes no live claim about the RC binary.
- **No architectural change.** One new file in the gateway
  (`invalidoutput.go`), small edits to the status mapping, the admission
  path and the escape-repair rule. No new dependency.

## Comparison with the qualification verdict

| | Final qualification (4433b7e) | Release candidate |
|---|---|---|
| Verdict | CONDITIONAL GO | GO for public beta (one Docker check) |
| P1 open | 2 (F-1, F-4) | 0 |
| Invalid model tool call | terminal 502 | delivered + flagged (default) / 422 |
| Deadline / tenant limit | 502 / 503 | 504 / 429 |
| Escape repair false repairs | 6/1,326 | 0/2,258 (frozen held-out) |
| Tool selection | experimental, k8 example | experimental, k16 recommended |
| Gateway-only performance | baseline | 60/60 checks within thresholds |
