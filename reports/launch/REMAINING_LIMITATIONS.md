# Remaining limitations — public release 0.3.0-rc.1

None of these blocks a public beta; each is either outside default
functionality, a stated evidence gap, or an action for the publisher. The
engineering record for open defects is
`reports/release-candidate/REMAINING_LIMITATIONS.md`; the user-facing list is
`docs/known-limitations.md`.

## Evidence gaps

| Gap | Effect | Mitigation in place |
|---|---|---|
| No live GPU run of the release build | live numbers belong to the qualification build (`0.2.0-ascension-fq`, Go code = `4433b7e`) | every doc says so; RC regression gate 60/60 vs `4433b7e`; invalid-output replays; toolchain change re-verified (below) |
| Release built with go1.26.11; all earlier evidence used go1.24.7 | standard-library behaviour could differ in ways tests do not cover | `go 1.24` language line kept (GODEBUG defaults unchanged); full suite, race detector, 24 fuzz targets, fault matrix 27/27, qualification smoke, gateway-only performance gate against the go1.24.13 build of the same code — see `ARTIFACT_VERIFICATION.md` |
| Unmodified Dockerfile not built in this environment | a TLS-intercepting proxy breaks `apk` in the build stage here | identical Dockerfile plus two CA lines built and passed the container smoke; CI and the release workflow build the unmodified file — **publication step 1 checks it** |
| macOS and Windows binaries never executed | platform-specific failures would be found by users | cross-compiled from the same source; documented as development-grade |
| One model family, one GPU type, ~70 min of live load | other setups unqualified | documented; benchmark-report template invites results |
| SGLang, llama.cpp, Anthropic/Responses front doors, hosted providers | mock, CPU or fixture evidence only | labelled per integration |
| systemd unit, reverse-proxy and Kubernetes guidance not executed | possible errors in those snippets | labelled "starting point" in each page |

## Open defects (unchanged from the release candidate)

| ID | Severity | Status |
|---|---|---|
| ASC-001 | P2 | mitigated: keep-alive race reproduced and prevented by default; the twelve historical 502s stay unattributed |
| R-6 | P2 | experimental tool selection retention 97.4% at 100 tools (k=16); off by default |
| RC-1 | P3 | `X-Request-ID` not forwarded upstream |
| RC-2 | P3 | unauthenticated request with a non-JSON content type gets 415 before 401 |
| RC-3 | P3 | invalid-output headers cannot be added after streamed text; log and metric still record it |
| ASC-024 | P3 | agent-task verifier needs user namespaces; documented, sandbox never disabled |

## Product limits users must know

- `/metrics`, `/healthz`, `/readyz` and `/v1/models` are unauthenticated.
- Limits, sessions and budgets are per process.
- No access log for successful requests.
- Delivered tool calls are shape-valid, not authorized; agents must authorize
  before executing.
- `go install` does not work (module path ≠ repository path).

## Repository and publication items

- A RunPod address and SSH port appear in the branch history (redacted in the
  current tree). Stop or terminate pod `7x4lzbcn9osx60` if it is still running.
- 91 historical scripts and configs under `research/` and `tools/` contain the
  developer's local paths (no secrets).
- The GHCR package is private on first push; make it public.
- The social preview image must be uploaded in repository settings by hand.
- Conduct reports are routed to the repository owner's GitHub profile; add a
  contact address if one exists.
