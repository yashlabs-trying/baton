# Final go / no-go — Baton 0.3.0-rc.1 public release

## Verdict: **GO for publication as a public beta, conditional on one CI result**

Condition: the CI `docker` job must build the **unmodified** Dockerfile on
GitHub's runners and pass its smoke test (step 2 of the publication commands).
This environment cannot build it (TLS-intercepting proxy breaks `apk`); the
same Dockerfile plus two CA lines builds and passes every container check. If
that job, or any other CI job, fails: **NO-GO** — do not tag.

Nothing has been pushed, tagged, released or posted. Publication requires your
authorization; the exact commands are in the
[release checklist](FINAL_RELEASE_CHECKLIST.md#publication-commands).

## Release identity

| Item | Value |
|---|---|
| Version | `0.3.0-rc.1` (pre-release) |
| Release commit (tag target) | `cd5af0d6bfbc2b99e75041523b040b9e2e740a94` |
| Branch head | evidence commit after it (adds `reports/launch/` verification files only) |
| Toolchain | go1.26.11 (`go 1.24` language line) |
| Artifacts | 5 archives + `SHA256SUMS` + `BUILD_MANIFEST.txt`; reproducible ([artifacts](ARTIFACT_VERIFICATION.md)) |
| Image | `ghcr.io/yashlabs-trying/baton:0.3.0-rc.1`, linux/amd64 + linux/arm64, pushed by the release workflow |

## Why GO

- Every mandatory gate passes at the release commit: tests, race detector,
  vet, formatting, module integrity, fuzzing (24 targets), fault matrix 27/27,
  qualification smoke 55/55, selector differential 18,000/18,000,
  reproducible archives, govulncheck clean.
- One gate **failed and was fixed**: govulncheck found 25 reachable
  standard-library vulnerabilities in the go1.24.13 build (Go 1.24 is out of
  support). The toolchain moved to go1.26.11 with the `go 1.24` language line
  kept, and the build was re-verified. Its first performance run missed one of
  60 pre-registered checks (single-client gateway-only throughput 0.94× vs a
  0.95× threshold); a 10-repetition confirmation measured 0.985×. Both results
  are published.
- The README-only onboarding test passes end to end, and its two
  documentation defects were fixed before the release commit.
- Every public claim is allowed and sourced; live numbers are labelled as the
  qualification build, and results where Bifrost is better are shown.
- Experimental features are off by default and documented with their limits.

## What GO does not mean

- The release build has **not** been run on a GPU; live evidence is from the
  qualification build on one model family and one GPU type.
- macOS, Windows and arm64 binaries were built and checked but not executed.
- See [remaining limitations](REMAINING_LIMITATIONS.md).

## Deliverables (this directory)

[FINAL_RELEASE_CHECKLIST](FINAL_RELEASE_CHECKLIST.md) ·
[REPOSITORY_AUDIT](REPOSITORY_AUDIT.md) ·
[DOCUMENTATION_AUDIT](DOCUMENTATION_AUDIT.md) ·
[INSTALLATION_VERIFICATION](INSTALLATION_VERIFICATION.md) ·
[DOCKER_VERIFICATION](DOCKER_VERIFICATION.md) ·
[CLAIMS_AUDIT](CLAIMS_AUDIT.md) ·
[ARTIFACT_VERIFICATION](ARTIFACT_VERIFICATION.md) ·
[REMAINING_LIMITATIONS](REMAINING_LIMITATIONS.md) ·
[LAUNCH_ANNOUNCEMENTS](LAUNCH_ANNOUNCEMENTS.md) · raw evidence in [`raw/`](raw/)
