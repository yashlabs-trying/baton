# Final launch status

## Verdict: LAUNCHED

Repository: https://github.com/yashlabs-trying/baton
Version/tag: `0.3.0-rc.1` / `v0.3.0-rc.1` (annotated tag).
Release commit: `cd5af0d6bfbc2b99e75041523b040b9e2e740a94`.
Reconciled main/evidence commit: `048933f1bf3ebf7fd8229a29e122cfd6cd1a910b`.
CI: https://github.com/yashlabs-trying/baton/actions/runs/47507057805 (all four mandatory jobs passed).
Release workflow: https://github.com/yashlabs-trying/baton/actions/runs/47508337656 (both jobs passed).
Date: 5 December 2026 (Asia/Kolkata).

The GitHub pre-release was published at 16:05:42 IST on 5 December 2026
(10:35:42 UTC), with draft=false and prerelease=true. The owner explicitly
approved using the verified Linux/WSL installation gate while disclosing the
Windows execution limitation.

All seven public assets downloaded anonymously with HTTP 200. All five
archive checksums passed and match the independently reproduced tagged
archives byte for byte. A clean installation from the public Linux download
passed all 16 quick-start checks, including normal responses, streaming,
tool calling and graceful SIGTERM shutdown. Public Docker pull and Compose
onboarding also passed. The release badge displays v0.3.0-rc.1.

Historical hashes differ; CHECKSUM_RECONCILIATION.md records the confirmed
tag metadata effect and the remaining lack of original archive bytes. The
current release independently passes source-to-artifact reproducibility.

## Product links

- Repository: https://github.com/yashlabs-trying/baton
- Public pre-release: https://github.com/yashlabs-trying/baton/releases/tag/v0.3.0-rc.1
- Linux AMD64: https://github.com/yashlabs-trying/baton/releases/download/v0.3.0-rc.1/baton_0.3.0-rc.1_linux_amd64.tar.gz
- Linux ARM64: https://github.com/yashlabs-trying/baton/releases/download/v0.3.0-rc.1/baton_0.3.0-rc.1_linux_arm64.tar.gz
- macOS AMD64: https://github.com/yashlabs-trying/baton/releases/download/v0.3.0-rc.1/baton_0.3.0-rc.1_darwin_amd64.tar.gz
- macOS ARM64: https://github.com/yashlabs-trying/baton/releases/download/v0.3.0-rc.1/baton_0.3.0-rc.1_darwin_arm64.tar.gz
- Windows AMD64: https://github.com/yashlabs-trying/baton/releases/download/v0.3.0-rc.1/baton_0.3.0-rc.1_windows_amd64.zip
- SHA256SUMS: https://github.com/yashlabs-trying/baton/releases/download/v0.3.0-rc.1/SHA256SUMS
- Build manifest: https://github.com/yashlabs-trying/baton/releases/download/v0.3.0-rc.1/BUILD_MANIFEST.txt
- Public container: `ghcr.io/yashlabs-trying/baton:0.3.0-rc.1`
- Package: https://github.com/users/yashlabs-trying/packages/container/package/baton
- Documentation: https://github.com/yashlabs-trying/baton/tree/main/docs
- Quick start: https://github.com/yashlabs-trying/baton/blob/main/docs/getting-started/quickstart.md
- Benchmarks: https://github.com/yashlabs-trying/baton/tree/main/docs/benchmarks
- Architecture: https://github.com/yashlabs-trying/baton/blob/main/docs/architecture/overview.md

## Remaining manual and platform items

Social preview upload remains manual in repository Settings → General →
Social preview → Edit, using `assets/brand/social-preview.png`. Final Mermaid
rendering was not visually verified because browser automation stopped.

macOS and ARM64 binaries were cross-built and inspected, not natively executed.
Windows execution is blocked by host policy. No live GPU run of this RC is
claimed. The initial toolchain comparison (59/60; 0.94× vs 0.95× threshold)
and ten-repetition confirmation (0.985×) both remain documented.

Prepared announcements: FINAL_LAUNCH_ANNOUNCEMENTS.md. None were posted to
HN, X, LinkedIn or a blog. FINAL_RELEASE_NOTES.md is installed on the published pre-release.
