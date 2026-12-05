# Artifact verification — 0.3.0-rc.1

**Release commit:** `cd5af0d6bfbc2b99e75041523b040b9e2e740a94`
(branch `feature/final-release-candidate`; the evidence commit that adds this
file comes after it and changes no shipped file).
Builder: `scripts/build_release.sh`, go1.26.11 linux/amd64, Ubuntu 24.04,
GNU tar 1.35, gzip 1.12. Raw output: [`raw/artifacts/`](raw/artifacts/);
script: [`raw/artifact_verify.sh`](raw/artifact_verify.sh).

## Checksums (`SHA256SUMS`)

```
5035b8f5f420e19f70187505b3c07288398eb857df975739c49bc46400e4b2b8  baton_0.3.0-rc.1_darwin_amd64.tar.gz
d451b892463f6915f2c4235450b2f5eadc5c65b71e8f0708672d4811cb65a9c8  baton_0.3.0-rc.1_darwin_arm64.tar.gz
5ac0364780d4d37c820fd85e52b8e26b238044534c8d2b6830b3a19cca3e8c96  baton_0.3.0-rc.1_linux_amd64.tar.gz
f2dc9d17d33ad8a8ae918ce2752de9b0bc27dc931cbc587559a240e815842b72  baton_0.3.0-rc.1_linux_arm64.tar.gz
94f38e6f279bc4ae5597cd6d6ca218d001870fcc5f6d4e2f232412254a28fa8f  baton_0.3.0-rc.1_windows_amd64.zip
```

## Results

| Check | Result |
|---|---|
| Clean tree, version | `git status` empty; `VERSION=0.3.0-rc.1` |
| Two builds from the same commit | identical `SHA256SUMS` (reproducible) |
| `sha256sum -c SHA256SUMS` | 5/5 OK |
| `BUILD_MANIFEST.txt` | version 0.3.0-rc.1, commit `cd5af0d…`, `SOURCE_DATE_EPOCH` = commit time, go1.26.11 |
| Binary formats | linux/amd64 and linux/arm64: static ELF; darwin/amd64 and darwin/arm64: Mach-O; windows/amd64: PE32+ (`baton.exe`, `batonctl.exe`) |
| Version stamping | `baton 0.3.0-rc.1 (cd5af0d…, <build date>, go1.26.11)`; `batonctl` the same |
| Archive contents | every archive: `baton`, `batonctl`, `LICENSE`, `README.md`, `CHANGELOG.md`, 6 configs, all model/backend/agent/policy profiles, `examples/quickstart/` (`contents.txt`) |
| Lab configs, research material, reports in archives | none |
| Embedded build paths, user names, credentials (`strings` scan of all 10 binaries) | none (`-trimpath`) |
| `govulncheck -mode=binary` (linux/amd64, linux/arm64) | No vulnerabilities found |
| `govulncheck` on the source, go1.26.11 | No vulnerabilities found |
| Same, go1.24.13 (the previously pinned toolchain) | 25 reachable standard-library vulnerabilities → reason for the toolchain update (`raw/govulncheck_source_go1.24.13.txt`) |
| Quick start from the extracted linux/amd64 archive | `scripts/smoke_quickstart.sh`: all 16 checks pass |
| Archive size | 5.6–6.4 MB each |

## Not verified here

- The darwin and windows binaries were not executed (no such host).
- Cross-host reproducibility: the `.tar.gz` archives depend only on the Go
  toolchain, GNU tar and gzip, so the release workflow on `ubuntu-latest`
  should reproduce them; the Windows `.zip` is compressed by Python's zlib and
  can differ between zlib builds. The release workflow itself builds twice and
  compares on the same runner.
- No signatures or provenance attestations are produced; integrity rests on
  `SHA256SUMS` served from the GitHub release.
