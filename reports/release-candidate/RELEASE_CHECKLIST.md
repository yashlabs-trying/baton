# Release checklist — 0.3.0-rc.1

`[x]` done and evidenced in this directory · `[ ]` open · `[!]` must be done
by a person before publishing.

## Release gate (from the brief)

- [x] No known P0 defects (`REMAINING_LIMITATIONS.md`)
- [x] No unresolved P1 affecting default functionality — F-1 fixed (deliver default), F-4 fixed and the feature is opt-in
- [x] Correct protocol behaviour — 422 / 429 / 503 / 504 / 502 semantics, streaming intact (`REGRESSION_RESULTS.md`)
- [x] Mandatory regression tests passing — suite, race, vet, static analysis (0 new), fuzz, replays, fault matrix, smoke, container, performance gate, release build; soak: see `REGRESSION_RESULTS.md`
- [x] Unsafe experimental features disabled — off by default in code and in the user-facing configs (`baton.yaml`, `baton.docker.yaml`, `llamacpp.yaml`, `sglang.yaml`). `configs/` also holds lab configs from earlier phases (`*_lab_*`, `phase*`, `pod*`, `*.example.yaml`) that enable experimental features on purpose; consider moving them out of the image before GA
- [x] Reproducible installation — `scripts/build_release.sh` (4 platforms + SHA256SUMS + manifest, refuses a dirty tree); Docker image builds and passes smoke
- [!] Build the **unmodified** `Dockerfile` once on a host without a TLS-intercepting proxy (this sandbox needed two extra CA lines; not committed)
- [x] Honest documentation — README separates live vs gateway-only performance and states no inference speed-up; `CLAIMS_ALLOWED.md`

## Configuration and docs

- [x] Safe defaults (auth required, token from env, loopback-only backend allowlist, replay off, experimental features off, `invalid_output: deliver` with allowlist enforcement)
- [x] Environment variables documented (`docs/CONFIGURATION.md`)
- [x] Quick start (vLLM, Docker) in README; `batonctl configcheck` passes on both shipped configs
- [x] Benchmark methodology documented (`FINAL_BENCHMARKS.md`, `reports/final-qualification/`)
- [x] Experimental features documented with measured limits
- [x] `CHANGELOG.md` complete, including client-visible status-code changes
- [x] Known limitations updated (`docs/KNOWN_LIMITATIONS.md`, `REMAINING_LIMITATIONS.md`)

## Security

- [x] Repository history scanned: only test canaries match credential patterns
- [x] Release binaries and container image layers scanned: no credentials, no keys, no sandbox CA
- [x] Container log scanned for the run's random client token: absent
- [x] Delivered invalid calls never bypass `security.tool_allowlist` or token `tools` (tests, stream and non-stream)

## Before publishing (requires the owner)

- [!] Review and merge `feature/final-release-candidate` (not pushed)
- [!] Build the unmodified Docker image on a normal host and run `scripts/apex_final_verify.sh` there if possible (`BASE_REF=4433b7e`)
- [!] Optional but recommended: a short live GPU recheck of invalid-call recovery and transparent mode on the RC binary (≈ 30–40 min on one RTX 2000 Ada), scripts in `reports/final-qualification/raw/scripts/`
- [!] Tag `v0.3.0-rc.1`, publish binaries with `SHA256SUMS`, push the image — only after explicit authorization
